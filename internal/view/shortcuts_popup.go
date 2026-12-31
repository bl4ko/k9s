// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"fmt"
	"sort"
	"strings"

	"github.com/bl4ko/k9s/internal/config"
	"github.com/bl4ko/k9s/internal/model"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"k8s.io/apimachinery/pkg/util/sets"
)

const shortcutsModalKey = "shortcuts-popup"

type shortcutEntry struct {
	key  string
	desc string
}

var commonTableKeys = sets.New(
	"?", "esc", "q", "enter", "space", "ctrl-space", "ctrl-\\",
	"/", "ctrl-z", "ctrl-w", "shift-o", "shift-n", "shift-a", "shift-s",
)

type shortcutsModal struct {
	*tview.Box

	view  *tview.TextView
	frame *tview.Frame
	lines int
	width int
	done  func()
}

func newShortcutsModal(title, content string, lineCount, contentWidth int, styles *config.Styles, done func()) *shortcutsModal {
	dlg := styles.Dialog()
	tv := tview.NewTextView().
		SetDynamicColors(true).
		SetScrollable(true).
		SetWrap(false).
		SetText(content)
	tv.SetBackgroundColor(dlg.BgColor.Color())
	tv.SetTextColor(dlg.FgColor.Color())

	frame := tview.NewFrame(tv).SetBorders(0, 0, 1, 0, 0, 0)
	frame.SetBorder(true).
		SetBorderColor(styles.Frame().Border.FocusColor.Color()).
		SetBackgroundColor(dlg.BgColor.Color()).
		SetBorderPadding(0, 1, 2, 2)
	frame.SetTitle(title).
		SetTitleColor(styles.Frame().Title.FgColor.Color())

	m := &shortcutsModal{
		Box:   tview.NewBox(),
		view:  tv,
		frame: frame,
		lines: lineCount,
		width: contentWidth,
		done:  done,
	}
	tv.SetInputCapture(func(evt *tcell.EventKey) *tcell.EventKey {
		switch evt.Key() {
		case tcell.KeyEscape, tcell.KeyEnter:
			m.done()
			return nil
		case tcell.KeyCtrlU:
			scrollTextHalfPage(tv, -1)
			return nil
		case tcell.KeyCtrlD:
			scrollTextHalfPage(tv, 1)
			return nil
		case tcell.KeyRune:
			switch evt.Rune() {
			case '?', 'q':
				m.done()
				return nil
			case 'j':
				r, c := tv.GetScrollOffset()
				tv.ScrollTo(r+1, c)
				return nil
			case 'k':
				r, c := tv.GetScrollOffset()
				if r > 0 {
					tv.ScrollTo(r-1, c)
				}
				return nil
			}
		}
		return evt
	})
	return m
}

func (m *shortcutsModal) Draw(screen tcell.Screen) {
	sw, sh := screen.Size()
	w := min(max(m.width+8, 52), max(sw-6, 24))
	h := min(m.lines+5, max(sh-4, 10))
	x := max((sw-w)/2, 0)
	y := max((sh-h)/2, 0)
	m.SetRect(x, y, w, h)
	m.frame.SetRect(x, y, w, h)
	m.frame.Draw(screen)
}

func (m *shortcutsModal) Focus(delegate func(p tview.Primitive)) { delegate(m.view) }
func (m *shortcutsModal) HasFocus() bool                         { return m.view.HasFocus() }

func (m *shortcutsModal) InputHandler() func(event *tcell.EventKey, setFocus func(p tview.Primitive)) {
	return m.WrapInputHandler(func(event *tcell.EventKey, setFocus func(p tview.Primitive)) {
		if handler := m.frame.InputHandler(); handler != nil {
			handler(event, setFocus)
		}
	})
}

func showShortcutsPopup(app *App) {
	if app.Content.Pages.HasPage(shortcutsModalKey) {
		app.Content.Pages.RemovePage(shortcutsModalKey)
		return
	}

	top := app.Content.Top()
	if top == nil {
		return
	}

	pageName := top.Name()
	if pageName == "" {
		pageName = "View"
	}
	_, isTable := top.(TableViewer)

	pageEntries := collectPageShortcuts(top, isTable)
	content, lines, width := formatShortcutsContent(app.Styles, pageName, pageEntries, isTable)
	title := fmt.Sprintf(" Shortcuts: %s ", pageName)

	dismiss := func() {
		app.Content.Pages.RemovePage(shortcutsModalKey)
	}
	modal := newShortcutsModal(title, content, lines, width, app.Styles, dismiss)
	app.Content.Pages.AddPage(shortcutsModalKey, modal, false, false)
	app.Content.Pages.ShowPage(shortcutsModalKey)
}

func collectPageShortcuts(top model.Component, isTable bool) []shortcutEntry {
	seen := make(map[string]bool)
	var entries []shortcutEntry

	add := func(k, desc string) {
		lk := strings.ToLower(strings.TrimSpace(k))
		if lk == "" || desc == "" || seen[lk] {
			return
		}
		if isTable && commonTableKeys.Has(lk) {
			return
		}
		seen[lk] = true
		entries = append(entries, shortcutEntry{key: k, desc: desc})
	}

	for desc, k := range top.ExtraHints() {
		add(k, desc)
	}
	for _, h := range top.Hints() {
		if strings.EqualFold(h.Mnemonic, "?") || strings.EqualFold(h.Description, "Help") || strings.EqualFold(h.Description, "Shortcuts") {
			continue
		}
		add(h.Mnemonic, h.Description)
	}

	sort.Slice(entries, func(i, j int) bool {
		return strings.ToLower(entries[i].key) < strings.ToLower(entries[j].key)
	})
	return entries
}

func formatShortcutsContent(styles *config.Styles, pageName string, pageEntries []shortcutEntry, isTable bool) (string, int, int) {
	secColor := styles.K9s.Help.SectionColor.String()
	keyColor := styles.K9s.Help.KeyColor.String()
	fgColor := styles.Dialog().FgColor.String()
	mutedColor := styles.Views().Yaml.ColonColor.String()

	var b strings.Builder
	lineCount := 0
	maxWidth := 0

	writeSection := func(heading string, items []shortcutEntry) {
		if len(items) == 0 {
			return
		}
		if lineCount > 0 {
			b.WriteByte('\n')
			lineCount++
		}
		fmt.Fprintf(&b, "[%s::b]%s[-::-]\n", secColor, heading)
		lineCount++
		if len(heading) > maxWidth {
			maxWidth = len(heading)
		}

		// Render in 2 columns when there are enough entries for a compact popup.
		if len(items) >= 6 {
			half := (len(items) + 1) / 2
			colKeyW, colDescW := 0, 0
			for _, it := range items[:half] {
				if len(it.key)+2 > colKeyW {
					colKeyW = len(it.key) + 2
				}
				if len(it.desc) > colDescW {
					colDescW = len(it.desc)
				}
			}
			rKeyW := 0
			for _, it := range items[half:] {
				if len(it.key)+2 > rKeyW {
					rKeyW = len(it.key) + 2
				}
			}
			for i := range half {
				l := items[i]
				lKey := fmt.Sprintf("<%s>", l.key)
				fmt.Fprintf(&b, "  [%s::b]%-*s[-::-] [%s::-]%-*s[-::-]", keyColor, colKeyW, lKey, fgColor, colDescW, l.desc)
				plainW := 2 + colKeyW + 1 + colDescW
				if i+half < len(items) {
					r := items[i+half]
					rKey := fmt.Sprintf("<%s>", r.key)
					fmt.Fprintf(&b, "   [%s::b]%-*s[-::-] [%s::-]%s[-::-]", keyColor, rKeyW, rKey, fgColor, r.desc)
					plainW += 3 + rKeyW + 1 + len(r.desc)
				}
				b.WriteByte('\n')
				lineCount++
				if plainW > maxWidth {
					maxWidth = plainW
				}
			}
			return
		}

		keyW := 0
		for _, it := range items {
			if len(it.key)+2 > keyW {
				keyW = len(it.key) + 2
			}
		}
		for _, it := range items {
			k := fmt.Sprintf("<%s>", it.key)
			fmt.Fprintf(&b, "  [%s::b]%-*s[-::-] [%s::-]%s[-::-]\n", keyColor, keyW, k, fgColor, it.desc)
			lineCount++
			if w := 2 + keyW + 1 + len(it.desc); w > maxWidth {
				maxWidth = w
			}
		}
	}

	writeSection(strings.ToUpper(pageName)+" ACTIONS", pageEntries)

	if isTable {
		writeSection("SORT & FILTER", []shortcutEntry{
			{key: "shift-o", desc: "Sort Column Picker"},
			{key: "shift-←/→", desc: "Select Column"},
			{key: "/", desc: "Filter (col=val, col!=val)"},
			{key: "ctrl-z", desc: "Toggle Faults / Problems"},
			{key: "ctrl-w", desc: "Toggle Wide Columns"},
			{key: "space", desc: "Mark Row (Bulk Actions)"},
		})
	}

	writeSection("GENERAL", []shortcutEntry{
		{key: ":", desc: "Command (:argo, :po, ...)"},
		{key: "[", desc: "Previous View"},
		{key: "esc", desc: "Back / Clear Filter"},
		{key: "ctrl-u/d", desc: "Half Page Up / Down"},
		{key: "?", desc: "Close Shortcuts"},
	})

	footer := "Press ?, Esc, or q to close"
	fmt.Fprintf(&b, "\n[%s::d]%s[-::-]", mutedColor, footer)
	lineCount += 2
	if len(footer) > maxWidth {
		maxWidth = len(footer)
	}

	return b.String(), lineCount, maxWidth
}
