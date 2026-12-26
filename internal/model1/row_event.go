// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package model1

import (
	"sort"
	"strings"

	"github.com/bl4ko/k9s/internal/client"
)

type ReRangeFn func(int, RowEvent) bool

// ResEvent represents a resource event.
type ResEvent int

// RowEvent tracks resource instance events.
type RowEvent struct {
	Kind   ResEvent
	Row    Row
	Deltas DeltaRow
}

// NewRowEvent returns a new row event.
func NewRowEvent(kind ResEvent, row Row) RowEvent {
	return RowEvent{
		Kind: kind,
		Row:  row,
	}
}

// NewRowEventWithDeltas returns a new row event with deltas.
func NewRowEventWithDeltas(row Row, delta DeltaRow) RowEvent {
	return RowEvent{
		Kind:   EventUpdate,
		Row:    row,
		Deltas: delta,
	}
}

// Clone returns a row event deep copy.
func (r *RowEvent) Clone() RowEvent {
	return RowEvent{
		Kind:   r.Kind,
		Row:    r.Row.Clone(),
		Deltas: r.Deltas.Clone(),
	}
}

// Customize returns a new subset based on the given column indices.
func (r *RowEvent) Customize(cols []int) RowEvent {
	delta := r.Deltas
	if !r.Deltas.IsBlank() {
		delta = make(DeltaRow, len(cols))
		r.Deltas.Customize(cols, delta)
	}

	return RowEvent{
		Kind:   r.Kind,
		Deltas: delta,
		Row:    r.Row.Customize(cols),
	}
}

// ExtractHeaderLabels extract collection of fields into header.
func (r *RowEvent) ExtractHeaderLabels(labelCol int) []string {
	hh, _ := sortLabels(labelize(r.Row.Fields[labelCol]))
	return hh
}

// Labelize returns a new row event based on labels.
func (r *RowEvent) Labelize(cols []int, labelCol int, labels []string) RowEvent {
	return RowEvent{
		Kind:   r.Kind,
		Deltas: r.Deltas.Labelize(cols, labelCol),
		Row:    r.Row.Labelize(cols, labelCol, labels),
	}
}

// Diff returns true if the row changed.
func (r *RowEvent) Diff(re *RowEvent, ageCol int) bool {
	if r.Kind != re.Kind {
		return true
	}
	if r.Deltas.Diff(re.Deltas, ageCol) {
		return true
	}
	return r.Row.Diff(re.Row, ageCol)
}

// ----------------------------------------------------------------------------

type reIndex map[string]int

// RowEvents a collection of row events.
type RowEvents struct {
	events []RowEvent
	index  reIndex
}

func NewRowEvents(size int) *RowEvents {
	return &RowEvents{
		events: make([]RowEvent, 0, size),
		index:  make(reIndex, size),
	}
}

func NewRowEventsWithEvts(ee ...RowEvent) *RowEvents {
	re := NewRowEvents(len(ee))
	for _, e := range ee {
		re.Add(&e)
	}

	return re
}

func (r *RowEvents) reindex() {
	for i, e := range r.events {
		r.index[e.Row.ID] = i
	}
}

func (r *RowEvents) At(i int) (RowEvent, bool) {
	if i < 0 || i >= len(r.events) {
		return RowEvent{}, false
	}

	return r.events[i], true
}

func (r *RowEvents) Set(i int, re *RowEvent) {
	r.events[i] = *re
	r.index[re.Row.ID] = i
}

func (r *RowEvents) Add(re *RowEvent) {
	r.events = append(r.events, *re)
	r.index[re.Row.ID] = len(r.events) - 1
}

// ExtractHeaderLabels extract header labels.
func (r *RowEvents) ExtractHeaderLabels(labelCol int) []string {
	ll := make([]string, 0, 10)
	for _, re := range r.events {
		ll = append(ll, re.ExtractHeaderLabels(labelCol)...)
	}

	return ll
}

// Labelize converts labels into a row event.
func (r *RowEvents) Labelize(cols []int, labelCol int, labels []string) *RowEvents {
	out := NewRowEvents(len(r.events))
	for i := range r.events {
		ev := r.events[i].Labelize(cols, labelCol, labels)
		out.Add(&ev)
	}

	return out
}

// Customize returns custom row events based on columns layout.
func (r *RowEvents) Customize(cols []int) *RowEvents {
	out := NewRowEvents(len(r.events))
	for i := range r.events {
		ev := r.events[i].Customize(cols)
		out.Add(&ev)
	}

	return out
}

// Diff returns true if the event changed.
func (r *RowEvents) Diff(re *RowEvents, ageCol int) bool {
	if len(r.events) != len(re.events) {
		return true
	}
	for i := range r.events {
		if r.events[i].Diff(&re.events[i], ageCol) {
			return true
		}
	}

	return false
}

// Clone returns a deep copy.
func (r *RowEvents) Clone() *RowEvents {
	n := len(r.events)
	out := &RowEvents{
		events: make([]RowEvent, n),
		index:  make(reIndex, n),
	}
	if n == 0 {
		return out
	}

	var totalFields, totalDeltas int
	for i := range r.events {
		totalFields += len(r.events[i].Row.Fields)
		totalDeltas += len(r.events[i].Deltas)
	}
	var fieldSlab []string
	if totalFields > 0 {
		fieldSlab = make([]string, totalFields)
	}
	var deltaSlab []string
	if totalDeltas > 0 {
		deltaSlab = make([]string, totalDeltas)
	}

	var fOff, dOff int
	for i := range r.events {
		src := &r.events[i]
		var fields Fields
		if nf := len(src.Row.Fields); nf > 0 {
			fields = fieldSlab[fOff : fOff+nf : fOff+nf]
			copy(fields, src.Row.Fields)
			fOff += nf
		}
		var deltas DeltaRow
		if nd := len(src.Deltas); nd > 0 {
			deltas = deltaSlab[dOff : dOff+nd : dOff+nd]
			copy(deltas, src.Deltas)
			dOff += nd
		}
		out.events[i] = RowEvent{
			Kind: src.Kind,
			Row: Row{
				ID:     src.Row.ID,
				Fields: fields,
				Age:    src.Row.Age,
			},
			Deltas: deltas,
		}
		out.index[src.Row.ID] = i
	}

	return out
}

// Upsert add or update a row if it exists.
func (r *RowEvents) Upsert(re *RowEvent) {
	if idx, ok := r.FindIndex(re.Row.ID); ok {
		r.events[idx] = *re
	} else {
		r.Add(re)
	}
}

// DeleteBatch removes multiple elements by id with a single reindex.
func (r *RowEvents) DeleteBatch(fqns []string) {
	if len(fqns) == 0 {
		return
	}
	victims := make(map[int]struct{}, len(fqns))
	for _, fqn := range fqns {
		if idx, ok := r.FindIndex(fqn); ok {
			victims[idx] = struct{}{}
			delete(r.index, fqn)
		}
	}
	if len(victims) == 0 {
		return
	}
	filtered := make([]RowEvent, 0, len(r.events)-len(victims))
	for i, e := range r.events {
		if _, ok := victims[i]; !ok {
			filtered = append(filtered, e)
		}
	}
	r.events = filtered
	r.reindex()
}

func (r *RowEvents) Len() int {
	return len(r.events)
}

func (r *RowEvents) Empty() bool {
	return len(r.events) == 0
}

// Clear delete all row events.
func (r *RowEvents) Clear() {
	r.events = r.events[:0]
	clear(r.index)
}

func (r *RowEvents) Range(f ReRangeFn) {
	for i, e := range r.events {
		if !f(i, e) {
			return
		}
	}
}

func (r *RowEvents) Get(id string) (RowEvent, bool) {
	i, ok := r.index[id]
	if !ok {
		return RowEvent{}, false
	}

	return r.At(i)
}

// FindIndex locates a row index by id. Returns false is not found.
func (r *RowEvents) FindIndex(id string) (int, bool) {
	i, ok := r.index[id]

	return i, ok
}

// Sort rows based on column index and order. When isAge is true and every row
// has a Row.Age timestamp, the AGE column is sorted by those timestamps.
func (r *RowEvents) Sort(ns string, sortCol int, isDuration, numCol, isCapacity, isAge, asc bool) {
	if sortCol == -1 || r == nil || len(r.events) <= 1 {
		return
	}
	if isAge {
		for i := range r.events {
			if r.events[i].Row.Age.IsZero() {
				isAge = false
				break
			}
		}
	}

	n := len(r.events)
	switch {
	case isAge:
		sort.Slice(r.events, func(i, j int) bool {
			r1, r2 := r.events[i].Row, r.events[j].Row
			var less bool
			if r1.Age.Equal(r2.Age) {
				less = client.NaturalLess(r1.ID, r2.ID)
			} else {
				less = r1.Age.After(r2.Age)
			}
			if asc {
				return less
			}
			return !less
		})
	case isDuration, isCapacity:
		keys := make([]int64, n)
		if isDuration {
			for i := range n {
				keys[i] = durationToSeconds(r.events[i].Row.Fields[sortCol])
			}
		} else {
			for i := range n {
				keys[i] = capacityToNumber(r.events[i].Row.Fields[sortCol])
			}
		}
		sort.Sort(&int64KeySorter{events: r.events, keys: keys, asc: asc})
	case numCol:
		keys := make([]string, n)
		for i := range n {
			s := r.events[i].Row.Fields[sortCol]
			if strings.IndexByte(s, ',') >= 0 {
				s = strings.ReplaceAll(s, ",", "")
			}
			keys[i] = s
		}
		sort.Sort(&strKeySorter{events: r.events, keys: keys, asc: asc})
	default:
		sort.Slice(r.events, func(i, j int) bool {
			r1, r2 := r.events[i].Row, r.events[j].Row
			v1, v2 := r1.Fields[sortCol], r2.Fields[sortCol]
			var less bool
			if v1 == v2 {
				less = client.NaturalLess(r1.ID, r2.ID)
			} else {
				less = client.NaturalLess(v1, v2)
			}
			if asc {
				return less
			}
			return !less
		})
	}
	r.reindex()
}

type int64KeySorter struct {
	events []RowEvent
	keys   []int64
	asc    bool
}

func (s *int64KeySorter) Len() int { return len(s.events) }
func (s *int64KeySorter) Swap(i, j int) {
	s.events[i], s.events[j] = s.events[j], s.events[i]
	s.keys[i], s.keys[j] = s.keys[j], s.keys[i]
}
func (s *int64KeySorter) Less(i, j int) bool {
	var less bool
	if s.keys[i] == s.keys[j] {
		less = client.NaturalLess(s.events[i].Row.ID, s.events[j].Row.ID)
	} else {
		less = s.keys[i] < s.keys[j]
	}
	if s.asc {
		return less
	}
	return !less
}

type strKeySorter struct {
	events []RowEvent
	keys   []string
	asc    bool
}

func (s *strKeySorter) Len() int { return len(s.events) }
func (s *strKeySorter) Swap(i, j int) {
	s.events[i], s.events[j] = s.events[j], s.events[i]
	s.keys[i], s.keys[j] = s.keys[j], s.keys[i]
}
func (s *strKeySorter) Less(i, j int) bool {
	var less bool
	if s.keys[i] == s.keys[j] {
		less = client.NaturalLess(s.events[i].Row.ID, s.events[j].Row.ID)
	} else {
		less = client.NaturalLess(s.keys[i], s.keys[j])
	}
	if s.asc {
		return less
	}
	return !less
}

// RowEventSorter sorts row events by a given column.
type RowEventSorter struct {
	Events     *RowEvents
	Index      int
	NS         string
	IsNumber   bool
	IsDuration bool
	IsCapacity bool
	IsAge      bool
	Asc        bool
}

func (r RowEventSorter) Len() int {
	return len(r.Events.events)
}

func (r RowEventSorter) Swap(i, j int) {
	r.Events.events[i], r.Events.events[j] = r.Events.events[j], r.Events.events[i]
}

func (r RowEventSorter) Less(i, j int) bool {
	r1, r2 := r.Events.events[i].Row, r.Events.events[j].Row
	less := lessRow(r.IsAge, r.IsNumber, r.IsDuration, r.IsCapacity, r.Index, r1, r2)
	if r.Asc {
		return less
	}

	return !less
}
