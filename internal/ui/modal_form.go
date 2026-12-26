// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type ModalForm struct {
	*tview.Box

	form      *tview.Form
	frame     *tview.Frame
	text      string
	textColor tcell.Color
	done      func(int, string)
}

func NewModalForm(title string, form *tview.Form) *ModalForm {
	m := &ModalForm{
		Box:       tview.NewBox(),
		form:      form,
		textColor: tview.Styles.PrimaryTextColor,
	}
	m.form.SetBackgroundColor(tview.Styles.ContrastBackgroundColor).SetBorderPadding(0, 0, 0, 0)
	m.form.SetCancelFunc(func() {
		if m.done != nil {
			m.done(-1, "")
		}
	})
	m.frame = tview.NewFrame(m.form).SetBorders(0, 0, 1, 0, 0, 0)
	m.frame.SetBorder(true).
		SetBackgroundColor(tview.Styles.ContrastBackgroundColor).
		SetBorderPadding(1, 1, 1, 1)
	m.frame.SetTitle(title)
	m.frame.SetTitleColor(tcell.ColorAqua)

	return m
}

func (m *ModalForm) SetText(text string) *ModalForm {
	m.text = text
	return m
}

func (m *ModalForm) SetTextColor(color tcell.Color) *ModalForm {
	m.textColor = color
	return m
}

func (m *ModalForm) SetDoneFunc(handler func(int, string)) *ModalForm {
	m.done = handler
	return m
}

func (m *ModalForm) Draw(screen tcell.Screen) {
	buttonsWidth := 0
	for i := range m.form.GetButtonCount() {
		buttonsWidth += tview.TaggedStringWidth(m.form.GetButton(i).GetLabel()) + 6
	}
	if buttonsWidth > 0 {
		buttonsWidth -= 2
	}
	screenWidth, screenHeight := screen.Size()
	width := max(screenWidth/3, buttonsWidth)

	m.frame.Clear()
	lines := tview.WordWrap(m.text, width)
	for _, line := range lines {
		m.frame.AddText(line, true, tview.AlignCenter, m.textColor)
	}

	height := len(lines) + m.form.GetFormItemCount() + m.form.GetButtonCount() + 5
	width += 4
	x := (screenWidth - width) / 2
	y := (screenHeight - height) / 2
	m.SetRect(x, y, width, height)

	m.frame.SetRect(x, y, width, height)
	m.frame.Draw(screen)
}

func (m *ModalForm) Focus(delegate func(p tview.Primitive)) {
	delegate(m.form)
}

func (m *ModalForm) HasFocus() bool {
	return m.form.HasFocus()
}

func (m *ModalForm) MouseHandler() func(action tview.MouseAction, event *tcell.EventMouse, setFocus func(p tview.Primitive)) (consumed bool, capture tview.Primitive) {
	return m.WrapMouseHandler(func(action tview.MouseAction, event *tcell.EventMouse, setFocus func(p tview.Primitive)) (consumed bool, capture tview.Primitive) {
		consumed, capture = m.form.MouseHandler()(action, event, setFocus)
		if !consumed && action == tview.MouseLeftClick && m.InRect(event.Position()) {
			setFocus(m)
			consumed = true
		}
		return
	})
}

func (m *ModalForm) InputHandler() func(event *tcell.EventKey, setFocus func(p tview.Primitive)) {
	return m.WrapInputHandler(func(event *tcell.EventKey, setFocus func(p tview.Primitive)) {
		if m.frame.HasFocus() {
			if handler := m.frame.InputHandler(); handler != nil {
				handler(event, setFocus)
			}
		}
	})
}
