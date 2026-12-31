// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type ModalList struct {
	*tview.Box

	// The list embedded in the modal's frame.
	list *tview.List

	// The frame embedded in the modal.
	frame *tview.Frame

	// The optional callback for when the user clicked one of the items. It
	// receives the index of the clicked item and the item's text.
	done func(int, string)
}

func NewModalList(title string, list *tview.List) *ModalList {
	m := &ModalList{Box: tview.NewBox()}

	m.list = list
	m.list.SetBackgroundColor(tview.Styles.ContrastBackgroundColor).SetBorderPadding(0, 0, 0, 0)
	m.list.SetSelectedFunc(func(i int, main string, _ string, _ rune) {
		if m.done != nil {
			m.done(i, main)
		}
	})
	m.list.SetDoneFunc(func() {
		if m.done != nil {
			m.done(-1, "")
		}
	})

	m.list.SetInputCapture(func(evt *tcell.EventKey) *tcell.EventKey {
		if evt.Key() == tcell.KeyRune {
			switch evt.Rune() {
			case 'j':
				return tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone)
			case 'k':
				return tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModNone)
			case 'q':
				if m.done != nil {
					m.done(-1, "")
				}
				return nil
			}
		}
		return evt
	})

	m.frame = tview.NewFrame(m.list).SetBorders(0, 0, 1, 0, 0, 0)
	m.frame.SetBorder(true).
		SetBackgroundColor(tview.Styles.ContrastBackgroundColor).
		SetBorderPadding(1, 1, 1, 1)
	m.frame.SetTitle(title)
	m.frame.SetTitleColor(tcell.ColorAqua)

	return m
}

func (m *ModalList) Draw(screen tcell.Screen) {
	width := max(tview.TaggedStringWidth(m.frame.GetTitle())+4, 24)
	for i := range m.list.GetItemCount() {
		main, secondary := m.list.GetItemText(i)
		w := tview.TaggedStringWidth(main) + tview.TaggedStringWidth(secondary) + 6
		if w > width {
			width = w
		}
	}

	screenWidth, screenHeight := screen.Size()
	if maxW := screenWidth - 6; maxW > 20 && width > maxW {
		width = maxW
	}

	height := m.list.GetItemCount() + 5
	if maxH := screenHeight - 4; maxH > 8 && height > maxH {
		height = maxH
	}
	width += 2
	x := max((screenWidth-width)/2, 0)
	y := max((screenHeight-height)/2, 0)
	m.SetRect(x, y, width, height)

	m.frame.SetRect(x, y, width, height)
	m.frame.Draw(screen)
}

func (m *ModalList) SetDoneFunc(handler func(int, string)) *ModalList {
	m.done = handler
	return m
}

// Focus is called when this primitive receives focus.
func (m *ModalList) Focus(delegate func(p tview.Primitive)) {
	delegate(m.list)
}

// HasFocus returns whether this primitive has focus.
func (m *ModalList) HasFocus() bool {
	return m.list.HasFocus()
}

// MouseHandler returns the mouse handler for this primitive.
func (m *ModalList) MouseHandler() func(action tview.MouseAction, event *tcell.EventMouse, setFocus func(p tview.Primitive)) (consumed bool, capture tview.Primitive) {
	return m.WrapMouseHandler(func(action tview.MouseAction, event *tcell.EventMouse, setFocus func(p tview.Primitive)) (consumed bool, capture tview.Primitive) {
		// Pass mouse events on to the form.
		consumed, capture = m.list.MouseHandler()(action, event, setFocus)
		if !consumed && action == tview.MouseLeftClick && m.InRect(event.Position()) {
			setFocus(m)
			consumed = true
		}
		return
	})
}

// InputHandler returns the handler for this primitive.
func (m *ModalList) InputHandler() func(event *tcell.EventKey, setFocus func(p tview.Primitive)) {
	return m.WrapInputHandler(func(event *tcell.EventKey, setFocus func(p tview.Primitive)) {
		if m.frame.HasFocus() {
			if handler := m.frame.InputHandler(); handler != nil {
				handler(event, setFocus)
				return
			}
		}
	})
}
