// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/util/sets"
)

func TestClearMark(t *testing.T) {
	uu := map[string]struct {
		marks []string
	}{
		"empty":    {},
		"single":   {marks: []string{"id1"}},
		"multiple": {marks: []string{"id1", "id2", "id3"}},
	}

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			s := SelectTable{
				Table: tview.NewTable(),
				marks: sets.New(u.marks...),
			}
			s.ClearMarks()
			assert.Empty(t, s.marks)
		})
	}
}

func TestSelectionChangedUsesCellStyleColor(t *testing.T) {
	s := SelectTable{
		Table:      tview.NewTable(),
		marks:      sets.New[string](),
		selFgColor: tcell.ColorBlack.TrueColor(),
	}
	s.SetSelectable(true, false)
	s.SetSelectionChangedFunc(s.selectionChanged)

	rowColor := tcell.ColorLightSkyBlue.TrueColor()
	cell := tview.NewTableCell("vault-1").SetTextColor(rowColor)
	s.SetCell(1, 0, cell)
	s.Select(1, 0)

	sc := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, sc.Init())
	defer sc.Fini()
	sc.SetSize(20, 4)
	s.SetRect(0, 0, 20, 4)
	s.Draw(sc)

	_, _, st, _ := sc.GetContent(0, 1)
	fg, bg, attr := st.Decompose()
	assert.Equal(t, tcell.ColorBlack.TrueColor(), fg.TrueColor())
	assert.Equal(t, rowColor, bg.TrueColor())
	assert.Equal(t, tcell.AttrBold, attr)
}

func TestEmptyTableNavigationDoesNotHang(t *testing.T) {
	s := SelectTable{
		Table: tview.NewTable(),
		marks: sets.New[string](),
	}
	s.SetFixed(1, 0)
	s.SetSelectable(true, false)
	s.SetCell(0, 0, tview.NewTableCell("NAME").SetSelectable(false))
	s.Select(5, 0)
	s.SelectRow(5, 0, false)
	r, _ := s.GetSelection()
	assert.Equal(t, 0, r)

	handler := s.InputHandler()
	for _, ev := range []*tcell.EventKey{
		tcell.NewEventKey(tcell.KeyUp, 0, 0),
		tcell.NewEventKey(tcell.KeyDown, 0, 0),
		tcell.NewEventKey(tcell.KeyHome, 0, 0),
		tcell.NewEventKey(tcell.KeyEnd, 0, 0),
		tcell.NewEventKey(tcell.KeyPgUp, 0, 0),
		tcell.NewEventKey(tcell.KeyPgDn, 0, 0),
		tcell.NewEventKey(tcell.KeyRune, 'j', 0),
		tcell.NewEventKey(tcell.KeyRune, 'k', 0),
		tcell.NewEventKey(tcell.KeyRune, 'g', 0),
		tcell.NewEventKey(tcell.KeyRune, 'G', 0),
	} {
		handler(ev, func(tview.Primitive) {})
	}
}
