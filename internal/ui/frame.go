// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// NewBoxedFlex returns a Flex whose Box clears its background on every draw.
// rivo/tview's NewFlex leaves Box.dontClear=true, which leaves padding columns unpainted.
func NewBoxedFlex() *tview.Flex {
	f := tview.NewFlex()
	f.Box = tview.NewBox()
	return f
}

// TopRuleDrawFunc returns a tview Box draw func that renders a single horizontal
// top rule (with optional centered title) instead of a 4-sided box border.
func TopRuleDrawFunc(box *tview.Box, padX int, show func() bool) func(tcell.Screen, int, int, int, int) (int, int, int, int) {
	return func(screen tcell.Screen, x, y, width, height int) (int, int, int, int) {
		if width <= 0 || height <= 0 {
			return x, y, width, height
		}
		if show != nil && !show() {
			return x, y, width, height
		}

		borderStyle := tcell.StyleDefault.
			Foreground(box.GetBorderColor()).
			Background(box.GetBackgroundColor()).
			Attributes(box.GetBorderAttributes())
		horizontal := tview.Borders.Horizontal
		if box.HasFocus() {
			horizontal = tview.Borders.HorizontalFocus
		}
		for col := x; col < x+width; col++ {
			screen.SetContent(col, y, horizontal, nil, borderStyle)
		}

		if title := box.GetTitle(); title != "" && width >= 4 {
			printed, _ := tview.Print(screen, title, x+1, y, width-2, tview.AlignCenter, tview.Styles.TitleColor)
			if len(title)-printed > 0 && printed > 0 {
				xEllipsis := x + width - 2
				_, _, style, _ := screen.GetContent(xEllipsis, y)
				fg, _, _ := style.Decompose()
				tview.Print(screen, string(tview.SemigraphicsHorizontalEllipsis), xEllipsis, y, 1, tview.AlignLeft, fg)
			}
		}

		innerX := x + padX
		innerW := width - 2*padX
		if innerW < 0 {
			innerX, innerW = x, width
		}
		if height <= 1 {
			return innerX, y, innerW, 0
		}
		return innerX, y + 1, innerW, height - 1
	}
}
