// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"bytes"
	"regexp"
	"strings"
	"sync"

	"github.com/bl4ko/k9s/internal"
	"github.com/sahilm/fuzzy"
)

type podColors map[string]string

var podPalette = []string{
	"teal",
	"green",
	"purple",
	"lime",
	"blue",
	"yellow",
	"fushia",
	"aqua",
}

// LogItems is a ring-buffered collection of log items.
type LogItems struct {
	items     []*LogItem
	head      int
	count     int
	podColors podColors
	rxPattern string
	rxCache   *regexp.Regexp
	mx        sync.RWMutex
}

func NewLogItems() *LogItems {
	return &LogItems{
		podColors: make(map[string]string),
	}
}

func (l *LogItems) at(i int) *LogItem {
	return l.items[(l.head+i)%len(l.items)]
}

func (l *LogItems) Items() []*LogItem {
	l.mx.RLock()
	defer l.mx.RUnlock()

	out := make([]*LogItem, l.count)
	for i := range l.count {
		out[i] = l.at(i)
	}
	return out
}

func (l *LogItems) Len() int {
	l.mx.RLock()
	defer l.mx.RUnlock()

	return l.count
}

func (l *LogItems) Clear() {
	l.mx.Lock()
	defer l.mx.Unlock()

	clear(l.items)
	l.items = l.items[:0]
	l.head = 0
	l.count = 0
	clear(l.podColors)
}

// Shift overwrites the oldest entry in O(1) without leaking evicted pointers or reallocating.
func (l *LogItems) Shift(i *LogItem) {
	l.mx.Lock()
	defer l.mx.Unlock()

	if l.count == 0 {
		l.items = append(l.items[:0], i)
		l.head = 0
		l.count = 1
		return
	}
	l.items[l.head] = i
	l.head++
	if l.head == l.count {
		l.head = 0
	}
}

func (l *LogItems) Subset(index int) *LogItems {
	l.mx.RLock()
	defer l.mx.RUnlock()

	if index >= l.count {
		return NewLogItems()
	}
	n := l.count - index
	out := make([]*LogItem, n)
	for i := range n {
		out[i] = l.at(index + i)
	}
	return &LogItems{
		items:     out,
		count:     n,
		podColors: l.podColors,
	}
}

func (l *LogItems) Merge(n *LogItems) {
	n.mx.RLock()
	incoming := make([]*LogItem, n.count)
	for i := range n.count {
		incoming[i] = n.at(i)
	}
	colors := make(map[string]string, len(n.podColors))
	for k, v := range n.podColors {
		colors[k] = v
	}
	n.mx.RUnlock()

	l.mx.Lock()
	defer l.mx.Unlock()

	l.linearize()
	l.items = append(l.items, incoming...)
	l.count = len(l.items)
	for k, v := range colors {
		l.podColors[k] = v
	}
}

func (l *LogItems) Add(ii ...*LogItem) {
	l.mx.Lock()
	defer l.mx.Unlock()

	if l.head != 0 {
		l.linearize()
	}
	l.items = append(l.items, ii...)
	l.count = len(l.items)
}

func (l *LogItems) linearize() {
	if l.head == 0 || l.count == 0 {
		return
	}
	ordered := make([]*LogItem, l.count)
	n := copy(ordered, l.items[l.head:l.count])
	copy(ordered[n:], l.items[:l.head])
	l.items = ordered
	l.head = 0
}

func (l *LogItems) podColorFor(id string) string {
	color, ok := l.podColors[id]
	if ok {
		return color
	}
	var idx int
	for i, r := range id {
		idx += i * int(r)
	}
	c := podPalette[idx%len(podPalette)]
	l.podColors[id] = c
	return c
}

func (l *LogItems) renderUnlocked(index int, showTime bool, ll [][]byte) {
	if index >= l.count {
		return
	}
	n := l.count - index
	if n > len(ll) {
		n = len(ll)
	}
	var bb bytes.Buffer
	for i := range n {
		item := l.at(index + i)
		bb.Reset()
		if bb.Cap() < item.Size() {
			bb.Grow(item.Size())
		}
		item.Render(l.podColorFor(item.ID()), showTime, &bb)
		line := make([]byte, bb.Len())
		copy(line, bb.Bytes())
		ll[i] = line
	}
}

func (l *LogItems) Lines(index int, showTime bool, ll [][]byte) {
	l.mx.Lock()
	defer l.mx.Unlock()

	l.renderUnlocked(index, showTime, ll)
}

func (l *LogItems) StrLines(index int, showTime bool) []string {
	l.mx.Lock()
	defer l.mx.Unlock()

	if index >= l.count {
		return nil
	}
	n := l.count - index
	ll := make([]string, n)
	var bb bytes.Buffer
	for i := range n {
		item := l.at(index + i)
		bb.Reset()
		item.Render(l.podColorFor(item.ID()), showTime, &bb)
		ll[i] = bb.String()
	}
	return ll
}

func (l *LogItems) Render(index int, showTime bool, ll [][]byte) {
	l.mx.Lock()
	defer l.mx.Unlock()

	l.renderUnlocked(index, showTime, ll)
}

func (l *LogItems) compiledRX(pattern string) (*regexp.Regexp, error) {
	if l.rxCache != nil && l.rxPattern == pattern {
		return l.rxCache, nil
	}
	rx, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}
	l.rxPattern = pattern
	l.rxCache = rx
	return rx, nil
}

func (l *LogItems) Filter(index int, q string, showTime bool) (matches []int, indices [][]int, err error) {
	if q == "" {
		return
	}
	if f, ok := internal.IsFuzzySelector(q); ok {
		matches, indices = l.fuzzyFilter(index, f, showTime)
		return
	}
	return l.filterLogs(index, q, showTime)
}

func (l *LogItems) FilterLines(index int, q string, showTime bool) (lines [][]byte, indices [][]int, matched bool, err error) {
	if q == "" {
		return nil, nil, false, nil
	}
	if f, ok := internal.IsFuzzySelector(q); ok {
		strLines := l.StrLines(index, showTime)
		mm := fuzzy.Find(strings.TrimSpace(f), strLines)
		out := make([][]byte, 0, len(mm))
		idx := make([][]int, 0, len(mm))
		for _, m := range mm {
			out = append(out, []byte(strLines[m.Index]))
			idx = append(idx, m.MatchedIndexes)
		}
		return out, idx, true, nil
	}
	return l.filterLogLines(index, q, showTime)
}

func (l *LogItems) fuzzyFilter(index int, q string, showTime bool) (matches []int, indices [][]int) {
	q = strings.TrimSpace(q)
	mm := fuzzy.Find(q, l.StrLines(index, showTime))
	matches, indices = make([]int, 0, len(mm)), make([][]int, 0, len(mm))
	for _, m := range mm {
		matches = append(matches, m.Index)
		indices = append(indices, m.MatchedIndexes)
	}
	return matches, indices
}

func isASCIILiteral(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := range len(s) {
		c := s[i]
		if c >= 0x80 {
			return false
		}
		switch c {
		case '\\', '.', '+', '*', '?', '(', ')', '|', '[', ']', '{', '}', '^', '$':
			return false
		}
	}
	return true
}

func isASCIIBytes(bb []byte) bool {
	for _, b := range bb {
		if b >= 0x80 {
			return false
		}
	}
	return true
}

func asciiFoldIndex(haystack []byte, needleLower string) int {
	n := len(needleLower)
	if n == 0 || len(haystack) < n {
		return -1
	}
	first := needleLower[0]
	limit := len(haystack) - n
	for i := 0; i <= limit; i++ {
		c := haystack[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != first {
			continue
		}
		matched := true
		for j := 1; j < n; j++ {
			hc := haystack[i+j]
			if hc >= 'A' && hc <= 'Z' {
				hc += 'a' - 'A'
			}
			if hc != needleLower[j] {
				matched = false
				break
			}
		}
		if matched {
			return i
		}
	}
	return -1
}

func appendASCIIMatches(haystack []byte, needleLower string) (matched bool, ii []int) {
	n := len(needleLower)
	pos := 0
	for {
		idx := asciiFoldIndex(haystack[pos:], needleLower)
		if idx < 0 {
			break
		}
		matched = true
		start := pos + idx
		for j := start; j < start+n; j++ {
			ii = append(ii, j)
		}
		pos = start + n
	}
	return matched, ii
}

func matchLogLine(raw []byte, rx *regexp.Regexp, needleLower string, invert bool) (keep bool, ii []int) {
	if needleLower != "" && isASCIIBytes(raw) {
		if invert {
			return asciiFoldIndex(raw, needleLower) < 0, nil
		}
		return appendASCIIMatches(raw, needleLower)
	}
	if invert {
		return !rx.Match(raw), nil
	}
	locs := rx.FindAllIndex(raw, -1)
	if locs == nil {
		return false, nil
	}
	if len(locs) > 0 {
		ii = make([]int, 0, locs[len(locs)-1][1]-locs[0][0])
		for _, loc := range locs {
			for j := loc[0]; j < loc[1]; j++ {
				ii = append(ii, j)
			}
		}
	}
	return true, ii
}

func (l *LogItems) filterLogs(index int, q string, showTime bool) (matches []int, indices [][]int, err error) {
	var invert bool
	if internal.IsInverseSelector(q) {
		invert = true
		q = q[1:]
	}

	l.mx.Lock()
	defer l.mx.Unlock()

	var (
		rx          *regexp.Regexp
		needleLower string
	)
	if isASCIILiteral(q) {
		needleLower = strings.ToLower(q)
	}
	rx, err = l.compiledRX(`(?i)` + q)
	if err != nil {
		return nil, nil, err
	}
	if index >= l.count {
		return nil, nil, nil
	}
	n := l.count - index
	matches = make([]int, 0, n/4+1)
	indices = make([][]int, 0, n/4+1)
	var bb bytes.Buffer
	for i := range n {
		item := l.at(index + i)
		bb.Reset()
		item.Render(l.podColorFor(item.ID()), showTime, &bb)
		keep, ii := matchLogLine(bb.Bytes(), rx, needleLower, invert)
		if !keep {
			continue
		}
		matches = append(matches, i)
		indices = append(indices, ii)
	}
	return matches, indices, nil
}

func (l *LogItems) filterLogLines(index int, q string, showTime bool) (lines [][]byte, indices [][]int, matched bool, err error) {
	var invert bool
	if internal.IsInverseSelector(q) {
		invert = true
		q = q[1:]
	}

	l.mx.Lock()
	defer l.mx.Unlock()

	var (
		rx          *regexp.Regexp
		needleLower string
	)
	if isASCIILiteral(q) {
		needleLower = strings.ToLower(q)
	}
	rx, err = l.compiledRX(`(?i)` + q)
	if err != nil {
		return nil, nil, false, err
	}
	if index >= l.count {
		return nil, nil, true, nil
	}
	n := l.count - index
	lines = make([][]byte, 0, n/4+1)
	indices = make([][]int, 0, n/4+1)
	var bb bytes.Buffer
	for i := range n {
		item := l.at(index + i)
		bb.Reset()
		item.Render(l.podColorFor(item.ID()), showTime, &bb)
		raw := bb.Bytes()
		keep, ii := matchLogLine(raw, rx, needleLower, invert)
		if !keep {
			continue
		}
		cp := make([]byte, len(raw))
		copy(cp, raw)
		lines = append(lines, cp)
		indices = append(indices, ii)
	}
	return lines, indices, true, nil
}
