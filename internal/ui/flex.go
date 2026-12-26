// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui

import (
	"slices"

	"github.com/rivo/tview"
)

type flexEntry struct {
	item       tview.Primitive
	fixedSize  int
	proportion int
	focus      bool
}

type Flex struct {
	*tview.Flex

	entries []flexEntry
}

func NewFlex() *Flex {
	return &Flex{Flex: tview.NewFlex()}
}

func (f *Flex) SetDirection(direction int) *Flex {
	f.Flex.SetDirection(direction)
	return f
}

func (f *Flex) AddItem(item tview.Primitive, fixedSize, proportion int, focus bool) *Flex {
	f.entries = append(f.entries, flexEntry{item: item, fixedSize: fixedSize, proportion: proportion, focus: focus})
	f.Flex.AddItem(item, fixedSize, proportion, focus)
	return f
}

func (f *Flex) AddItemAtIndex(index int, item tview.Primitive, fixedSize, proportion int, focus bool) *Flex {
	e := flexEntry{item: item, fixedSize: fixedSize, proportion: proportion, focus: focus}
	if index < 0 {
		index = 0
	}
	if index >= len(f.entries) {
		f.entries = append(f.entries, e)
		f.Flex.AddItem(item, fixedSize, proportion, focus)
		return f
	}
	f.entries = slices.Insert(f.entries, index, e)
	f.rebuild()
	return f
}

func (f *Flex) RemoveItemAtIndex(index int) *Flex {
	if index < 0 || index >= len(f.entries) {
		return f
	}
	f.entries = slices.Delete(f.entries, index, index+1)
	f.rebuild()
	return f
}

func (f *Flex) ItemAt(index int) tview.Primitive {
	if index < 0 || index >= len(f.entries) {
		return nil
	}
	return f.entries[index].item
}

func (f *Flex) rebuild() {
	f.Flex.Clear()
	for _, e := range f.entries {
		f.Flex.AddItem(e.item, e.fixedSize, e.proportion, e.focus)
	}
}
