// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package model1

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"sync"

	"github.com/bl4ko/k9s/internal"
	"github.com/bl4ko/k9s/internal/client"
	"github.com/bl4ko/k9s/internal/config"
	"github.com/bl4ko/k9s/internal/slogs"
	"github.com/sahilm/fuzzy"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/sets"
)

// SortFn represent a function that can sort columnar data.
type SortFn func(rows Rows, sortCol SortColumn)

// SortColumn represents a sortable column.
type SortColumn struct {
	Name string
	ASC  bool
}

// IsSet checks if the sort column is set.
func (s SortColumn) IsSet() bool {
	return s.Name != ""
}

const spacer = " "

type FilterOpts struct {
	Toast  bool
	Filter string
	Invert bool
}

// TableData tracks a K8s resource for tabular display.
type TableData struct {
	header    Header
	rowEvents *RowEvents
	namespace string
	gvr       *client.GVR
	mx        sync.RWMutex
}

// NewTableData returns a new table.
func NewTableData(gvr *client.GVR) *TableData {
	return &TableData{
		gvr:       gvr,
		rowEvents: NewRowEvents(10),
	}
}

func NewTableDataFull(gvr *client.GVR, ns string, h Header, re *RowEvents) *TableData {
	t := NewTableDataWithRows(gvr, h, re)
	t.namespace = ns

	return t
}

func NewTableDataWithRows(gvr *client.GVR, h Header, re *RowEvents) *TableData {
	t := NewTableData(gvr)
	t.header, t.rowEvents = h, re

	return t
}

func NewTableDataFromTable(td *TableData) *TableData {
	t := NewTableData(td.gvr)
	t.header = td.header
	t.rowEvents = td.rowEvents
	t.namespace = td.namespace

	return t
}

func (t *TableData) AddRow(re *RowEvent) {
	t.rowEvents.Add(re)
}

func (t *TableData) SetRow(idx int, re *RowEvent) {
	t.rowEvents.Set(idx, re)
}

func (t *TableData) FindRow(id string) (RowEvent, bool) {
	return t.rowEvents.Get(id)
}

func (t *TableData) RowAt(idx int) (RowEvent, bool) {
	return t.rowEvents.At(idx)
}

func (t *TableData) RowsRange(f ReRangeFn) {
	t.rowEvents.Range(f)
}

func (t *TableData) Sort(sc SortColumn) {
	col, idx := t.HeadCol(sc.Name, true)
	if idx < 0 {
		return
	}
	t.rowEvents.Sort(
		t.GetNamespace(),
		idx,
		col.Time,
		col.MX,
		col.Capacity,
		sc.Name == ageCol,
		sc.ASC,
	)
}

func (t *TableData) Header() Header {
	return t.header
}

// HeaderCount returns the number of header cols.
func (t *TableData) HeaderCount() int {
	t.mx.RLock()
	defer t.mx.RUnlock()

	return len(t.header)
}

func (t *TableData) HeadCol(n string, w bool) (header HeaderColumn, idx int) {
	idx, ok := t.header.IndexOf(n, w)
	if !ok {
		return HeaderColumn{}, -1
	}

	return t.header[idx], idx
}

func (t *TableData) Filter(f FilterOpts) *TableData {
	td := NewTableDataFromTable(t)

	if f.Toast {
		td.rowEvents = t.filterToast()
	}
	if f.Filter == "" || (internal.IsLabelSelector(f.Filter) && !t.IsColumnFilter(f.Filter)) {
		return td
	}
	if f, ok := internal.IsFuzzySelector(f.Filter); ok {
		td.rowEvents = td.fuzzyFilter(f)
		return td
	}
	rr, err := td.rxFilter(f.Filter, internal.IsInverseSelector(f.Filter))
	if err == nil {
		td.rowEvents = rr
	} else {
		slog.Error("RX filter failed", slogs.Error, err)
	}

	return td
}

var (
	rxFilterMu    sync.RWMutex
	rxFilterKey   string
	rxFilterCache *regexp.Regexp
)

func compileFilterRX(q string) (*regexp.Regexp, error) {
	rxFilterMu.RLock()
	if rxFilterCache != nil && rxFilterKey == q {
		rx := rxFilterCache
		rxFilterMu.RUnlock()
		return rx, nil
	}
	rxFilterMu.RUnlock()

	rx, err := regexp.Compile(`(?i)(` + q + `)`)
	if err != nil {
		return nil, fmt.Errorf("invalid rx filter %q: %w", q, err)
	}
	rxFilterMu.Lock()
	rxFilterKey = q
	rxFilterCache = rx
	rxFilterMu.Unlock()
	return rx, nil
}

type filterClause struct {
	colIdx  int
	negate  bool
	pattern *regexp.Regexp
}

func (t *TableData) rxFilter(q string, inverse bool) (*RowEvents, error) {
	tokens := strings.Fields(q)
	if len(tokens) == 0 {
		return t.rowEvents, nil
	}

	// Preserve single-token full-row regex behavior (and `!rx` inverse) while also
	// supporting `col=val`, `col!=val`, `col:val`, `col!:val`, and multi-clause AND.
	clauses := make([]filterClause, 0, len(tokens))
	for i, tok := range tokens {
		c, ok, err := t.parseFilterClause(tok, i == 0 && len(tokens) == 1 && inverse)
		if err != nil {
			return nil, err
		}
		if ok {
			clauses = append(clauses, c)
		}
	}
	if len(clauses) == 0 {
		return t.rowEvents, nil
	}

	nsed := client.IsNamespaced(t.namespace)
	allCols := make([]int, 0, len(t.header))
	for i, c := range t.header {
		if c.Name == "AGE" || c.Hide || (nsed && c.Name == "NAMESPACE") {
			continue
		}
		allCols = append(allCols, i)
	}

	rr := NewRowEvents(t.RowCount() / 2)
	buf := make([]byte, 0, 256)
	t.rowEvents.Range(func(_ int, re RowEvent) bool {
		rowBuilt := false
		for _, cl := range clauses {
			var matched bool
			if cl.colIdx >= 0 {
				if cl.colIdx < len(re.Row.Fields) {
					matched = cl.pattern.MatchString(re.Row.Fields[cl.colIdx])
				}
			} else {
				if !rowBuilt {
					buf = buf[:0]
					for j, idx := range allCols {
						if idx >= len(re.Row.Fields) {
							break
						}
						if j > 0 {
							buf = append(buf, ' ')
						}
						buf = append(buf, re.Row.Fields[idx]...)
					}
					rowBuilt = true
				}
				matched = cl.pattern.Match(buf)
			}
			if cl.negate {
				matched = !matched
			}
			if !matched {
				return true
			}
		}
		rr.Add(&re)
		return true
	})

	return rr, nil
}

func (t *TableData) parseFilterClause(tok string, topInverse bool) (filterClause, bool, error) {
	if colName, val, negate, isCol := splitColumnFilter(tok); isCol {
		if idx, ok := t.resolveFilterColumn(colName); ok {
			if val == "" {
				return filterClause{}, false, nil
			}
			rx, err := compileFilterRX(val)
			if err != nil {
				rx, err = compileFilterRX(regexp.QuoteMeta(val))
				if err != nil {
					return filterClause{}, false, err
				}
			}
			return filterClause{colIdx: idx, negate: negate, pattern: rx}, true, nil
		}
	}

	neg := topInverse
	raw := tok
	if strings.HasPrefix(raw, "!") {
		neg = true
		raw = raw[1:]
	}
	if raw == "" {
		return filterClause{}, false, nil
	}
	rx, err := compileFilterRX(raw)
	if err != nil {
		return filterClause{}, false, err
	}
	return filterClause{colIdx: -1, negate: neg, pattern: rx}, true, nil
}

func (t *TableData) IsColumnFilter(q string) bool {
	q = strings.TrimSpace(q)
	if q == "" || strings.HasPrefix(q, "-l ") || strings.HasPrefix(q, "-f ") {
		return false
	}
	for _, tok := range strings.Fields(q) {
		if colName, _, _, isCol := splitColumnFilter(tok); isCol {
			if _, ok := t.resolveFilterColumn(colName); ok {
				return true
			}
		}
	}
	return false
}

func splitColumnFilter(tok string) (col, val string, negate, ok bool) {
	for _, sep := range []struct {
		s   string
		neg bool
	}{
		{"!=", true},
		{"!:", true},
		{"=", false},
		{":", false},
	} {
		if k, v, found := strings.Cut(tok, sep.s); found && k != "" {
			return k, v, sep.neg, true
		}
	}
	return "", "", false, false
}

func (t *TableData) resolveFilterColumn(query string) (int, bool) {
	q := strings.ToUpper(strings.TrimSpace(query))
	if q == "" {
		return -1, false
	}
	if q == "NS" {
		q = "NAMESPACE"
	}
	prefixIdx := -1
	for i, c := range t.header {
		if c.Hide {
			continue
		}
		name := strings.ToUpper(c.Name)
		if name == q {
			return i, true
		}
		if prefixIdx < 0 && strings.HasPrefix(name, q) {
			prefixIdx = i
		}
	}
	if prefixIdx >= 0 {
		return prefixIdx, true
	}
	return -1, false
}

func (t *TableData) fuzzyFilter(q string) *RowEvents {
	q = strings.TrimSpace(q)
	ss := make([]string, 0, t.RowCount()/2)
	t.rowEvents.Range(func(_ int, re RowEvent) bool {
		ss = append(ss, re.Row.ID)
		return true
	})

	mm := fuzzy.Find(q, ss)
	rr := NewRowEvents(t.RowCount() / 2)
	for _, m := range mm {
		if re, ok := t.rowEvents.At(m.Index); !ok {
			slog.Error("Unable to find event for index in fuzzfilter", slogs.Index, m.Index)
		} else {
			rr.Add(&re)
		}
	}

	return rr
}

func (t *TableData) filterToast() *RowEvents {
	rr := NewRowEvents(10)
	idx, ok := t.header.IndexOf("VALID", true)
	if !ok {
		return rr
	}
	t.rowEvents.Range(func(_ int, re RowEvent) bool {
		if re.Row.Fields[idx] != "" {
			rr.Add(&re)
		}
		return true
	})

	return rr
}

func (t *TableData) GetNamespace() string {
	t.mx.RLock()
	defer t.mx.RUnlock()

	return t.namespace
}

func (t *TableData) Reset(ns string) {
	t.mx.Lock()
	t.namespace = ns
	t.mx.Unlock()

	t.Clear()
}

func (t *TableData) Render(_ context.Context, r Renderer, oo []runtime.Object) error {
	var rows Rows
	if len(oo) > 0 {
		if r.IsGeneric() {
			table, ok := oo[0].(*metav1.Table)
			if !ok {
				return fmt.Errorf("expecting a meta table but got %T", oo[0])
			}
			rows = make(Rows, len(table.Rows))
			if err := GenericHydrate(t.namespace, table, rows, r); err != nil {
				return err
			}
		} else {
			rows = make(Rows, len(oo))
			if err := Hydrate(t.namespace, oo, rows, r); err != nil {
				return err
			}
		}
	}

	t.Update(rows)
	t.SetHeader(t.namespace, r.Header(t.namespace))
	if t.HeaderCount() == 0 {
		return fmt.Errorf("no data found for resource %s", t.gvr)
	}

	return nil
}

// Empty checks if there are no entries.
func (t *TableData) Empty() bool {
	t.mx.RLock()
	defer t.mx.RUnlock()

	return t.rowEvents.Empty()
}

func (t *TableData) SetRowEvents(re *RowEvents) {
	t.rowEvents = re
}

func (t *TableData) GetRowEvents() *RowEvents {
	return t.rowEvents
}

// RowCount returns the number of rows.
func (t *TableData) RowCount() int {
	t.mx.RLock()
	defer t.mx.RUnlock()

	return t.rowEvents.Len()
}

// IndexOfHeader return the index of the header.
func (t *TableData) IndexOfHeader(h string) (int, bool) {
	return t.header.IndexOf(h, false)
}

// Labelize prints out specific label columns.
func (t *TableData) Labelize(labels []string) *TableData {
	idx, ok := t.header.IndexOf("LABELS", true)
	if !ok {
		return t
	}
	cols := []int{0, 1}
	if client.IsNamespaced(t.namespace) {
		cols = cols[1:]
	}
	data := TableData{
		namespace: t.namespace,
		header:    t.header.Labelize(cols, idx, t.rowEvents),
	}
	data.rowEvents = t.rowEvents.Labelize(cols, idx, labels)

	return &data
}

// ComputeSortCol computes the best matched sort column.
func (t *TableData) ComputeSortCol(vs *config.ViewSetting, sc SortColumn, manual bool) SortColumn {
	if vs.IsBlank() {
		if sc.Name != "" {
			return sc
		}
		if psc, err := t.sortCol(vs); err == nil {
			return psc
		}
		return sc
	}
	if manual && sc.IsSet() {
		return sc
	}
	if s, asc, err := vs.SortCol(); err == nil {
		return SortColumn{Name: s, ASC: asc}
	}

	return sc
}

func (t *TableData) sortCol(vs *config.ViewSetting) (SortColumn, error) {
	var psc SortColumn

	if t.HeaderCount() == 0 {
		return psc, errors.New("no header found")
	}
	name, order, _ := vs.SortCol()
	if _, ok := t.header.IndexOf(name, false); ok {
		psc.Name, psc.ASC = name, order
		return psc, nil
	}
	if client.IsAllNamespaces(t.GetNamespace()) {
		if _, ok := t.header.IndexOf("NAMESPACE", false); ok {
			psc.Name = "NAMESPACE"
		} else if _, ok := t.header.IndexOf("NAME", false); ok {
			psc.Name = "NAME"
		}
	} else {
		if _, ok := t.header.IndexOf("NAME", false); ok {
			psc.Name = "NAME"
		} else {
			psc.Name = t.header[0].Name
		}
	}
	psc.ASC = true

	return psc, nil
}

// Clear clears out the entire table.
func (t *TableData) Clear() {
	t.mx.Lock()
	defer t.mx.Unlock()

	t.header = t.header.Clear()
	t.rowEvents.Clear()
}

// Clone returns a copy of the table.
func (t *TableData) Clone() *TableData {
	t.mx.RLock()
	defer t.mx.RUnlock()

	return &TableData{
		header:    t.header.Clone(),
		rowEvents: t.rowEvents.Clone(),
		namespace: t.namespace,
		gvr:       t.gvr,
	}
}

func (t *TableData) ColumnNames(w bool) []string {
	t.mx.RLock()
	defer t.mx.RUnlock()

	return t.header.ColumnNames(w)
}

// GetHeader returns table header.
func (t *TableData) GetHeader() Header {
	t.mx.RLock()
	defer t.mx.RUnlock()

	return t.header
}

// SetHeader sets table header.
func (t *TableData) SetHeader(ns string, h Header) {
	t.mx.Lock()
	defer t.mx.Unlock()

	t.namespace, t.header = ns, h
}

// Update computes row deltas and update the table data.
func (t *TableData) Update(rows Rows) {
	empty := t.Empty()
	var kk sets.Set[string]
	if !empty {
		kk = make(sets.Set[string], len(rows))
	}
	var blankDelta DeltaRow
	t.mx.Lock()
	for _, row := range rows {
		if empty {
			re := NewRowEvent(EventAdd, row)
			t.rowEvents.Add(&re)
			continue
		}
		kk.Insert(row.ID)
		if index, ok := t.rowEvents.FindIndex(row.ID); ok {
			ev, ok := t.rowEvents.At(index)
			if !ok {
				continue
			}
			delta := newDeltaRowIfChanged(ev.Row, row, t.header)
			if delta == nil {
				ev.Kind, ev.Deltas, ev.Row = EventUnchanged, blankDelta, row
				t.rowEvents.Set(index, &ev)
			} else {
				re := NewRowEventWithDeltas(row, delta)
				t.rowEvents.Set(index, &re)
			}
			continue
		}
		re := NewRowEvent(EventAdd, row)
		t.rowEvents.Add(&re)
	}
	t.mx.Unlock()

	if !empty {
		t.Delete(kk)
	}
}

// Delete removes items in cache that are no longer valid.
func (t *TableData) Delete(newKeys sets.Set[string]) {
	t.mx.Lock()
	defer t.mx.Unlock()

	var victims []string
	t.rowEvents.Range(func(_ int, e RowEvent) bool {
		if newKeys.Has(e.Row.ID) {
			delete(newKeys, e.Row.ID)
		} else {
			victims = append(victims, e.Row.ID)
		}
		return true
	})
	if len(victims) == 0 {
		return
	}

	t.rowEvents.DeleteBatch(victims)
}

// Diff checks if two tables are equal.
func (t *TableData) Diff(t2 *TableData) bool {
	if t2 == nil || t.namespace != t2.namespace || t.header.Diff(t2.header) {
		return true
	}
	idx, ok := t.header.IndexOf("AGE", true)
	if !ok {
		idx = -1
	}
	return t.rowEvents.Diff(t2.rowEvents, idx)
}
