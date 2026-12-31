// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"github.com/bl4ko/k9s/internal/ui"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const sortModalKey = "sort-column-modal"

func showSortColumnModal(t *Table) {
	app := t.App()
	if app.Content.Pages.HasPage(sortModalKey) {
		app.Content.Pages.RemovePage(sortModalKey)
		return
	}

	cols := t.Table.VisibleColumns()
	if len(cols) == 0 {
		return
	}
	cur := t.Table.CurrentSort()
	styles := app.Styles.Dialog()

	list := tview.NewList().ShowSecondaryText(false)
	list.SetMainTextColor(styles.FgColor.Color()).
		SetSelectedTextColor(styles.ButtonFocusFgColor.Color()).
		SetSelectedBackgroundColor(styles.ButtonFocusBgColor.Color()).
		SetShortcutColor(styles.LabelFgColor.Color())

	activeIdx := 0
	for i, col := range cols {
		label := col
		if col == cur.Name {
			activeIdx = i
			if cur.ASC {
				label += "  ↑"
			} else {
				label += "  ↓"
			}
		}
		var shortcut rune
		if i < 9 {
			shortcut = rune('1' + i)
		}
		list.AddItem(label, "", shortcut, nil)
	}
	list.SetCurrentItem(activeIdx)

	dismiss := func() {
		app.Content.Pages.RemovePage(sortModalKey)
	}

	modal := ui.NewModalList("<Sort By Column>", list)
	modal.SetDoneFunc(func(idx int, _ string) {
		dismiss()
		if idx < 0 || idx >= len(cols) {
			return
		}
		col, asc := t.Table.SortByColumn(cols[idx])
		arrow := "↑"
		if !asc {
			arrow = "↓"
		}
		app.Flash().Infof("Sorted by %s %s", col, arrow)
	})

	// Allow Esc or Shift-O to dismiss immediately.
	prevCapture := list.GetInputCapture()
	list.SetInputCapture(func(evt *tcell.EventKey) *tcell.EventKey {
		if ui.AsKey(evt) == ui.KeyShiftO {
			dismiss()
			return nil
		}
		if prevCapture != nil {
			return prevCapture(evt)
		}
		return evt
	})

	app.Content.Pages.AddPage(sortModalKey, modal, false, false)
	app.Content.Pages.ShowPage(sortModalKey)
}
