// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bl4ko/k9s/internal/client"
	"github.com/bl4ko/k9s/internal/config"
	"github.com/bl4ko/k9s/internal/ext/argocd"
	"github.com/bl4ko/k9s/internal/model"
	"github.com/bl4ko/k9s/internal/ui"
	"github.com/bl4ko/k9s/internal/view/cmd"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/sahilm/fuzzy"
	"k8s.io/apimachinery/pkg/labels"
)

type ArgoDiff struct {
	*tview.Flex

	app            *App
	appFQN         string
	resource       *argocd.ResourceRef
	text           *tview.TextView
	actions        *ui.KeyActions
	cmdBuff        *model.FishBuff
	rawLines       []string
	sections       []string
	currentSection int
	currentRegion  int
	maxRegions     int
	fullScreen     bool
	wrap           bool
	loading        bool
	mu             sync.Mutex
	cancel         context.CancelFunc
}

func NewArgoDiff(app *App, appFQN string, resource *argocd.ResourceRef) *ArgoDiff {
	v := &ArgoDiff{
		Flex:           ui.NewBoxedFlex(),
		app:            app,
		appFQN:         appFQN,
		resource:       resource,
		text:           tview.NewTextView(),
		actions:        ui.NewKeyActions(),
		cmdBuff:        model.NewFishBuff('/', model.FilterBuffer),
		currentSection: -1,
		wrap:           false,
	}
	v.AddItem(v.text, 0, 1, true)
	return v
}

func (*ArgoDiff) SetCommand(*cmd.Interpreter)            {}
func (*ArgoDiff) SetFilter(string, bool)                 {}
func (*ArgoDiff) SetLabelSelector(labels.Selector, bool) {}

func (v *ArgoDiff) Init(_ context.Context) error {
	v.SetBorder(false)
	v.SetDrawFunc(ui.TopRuleDrawFunc(v.Box, 1, func() bool { return !v.fullScreen }))
	v.text.SetScrollable(true).SetWrap(v.wrap).SetRegions(true).SetDynamicColors(true)
	v.SetTitleColor(tcell.ColorAqua)

	v.app.Styles.AddListener(v)
	v.StylesChanged(v.app.Styles)
	v.setFullScreen(v.app.Config.K9s.UI.DefaultsToFullScreen)

	v.app.Prompt().SetModel(v.cmdBuff)
	v.cmdBuff.AddListener(v)

	v.bindKeys()
	v.SetInputCapture(v.keyboard)
	v.updateTitle()

	return nil
}

func (v *ArgoDiff) Name() string                { return "Diff" }
func (v *ArgoDiff) InCmdMode() bool             { return v.cmdBuff.InCmdMode() }
func (v *ArgoDiff) Actions() *ui.KeyActions     { return v.actions }
func (v *ArgoDiff) Hints() model.MenuHints      { return v.actions.Hints() }
func (*ArgoDiff) ExtraHints() map[string]string { return nil }

func (v *ArgoDiff) Start() {
	v.loadDiff(false)
}

func (v *ArgoDiff) Stop() {
	v.mu.Lock()
	if v.cancel != nil {
		v.cancel()
		v.cancel = nil
	}
	v.mu.Unlock()
	v.app.Styles.RemoveListener(v)
}

func (v *ArgoDiff) StylesChanged(s *config.Styles) {
	v.SetBackgroundColor(s.BgColor())
	v.text.SetBackgroundColor(s.BgColor())
	v.text.SetTextColor(s.FgColor())
	v.SetTitleColor(s.FgColor())
	v.SetBorderColor(s.Frame().Border.FocusColor.Color())
	v.renderDiff()
}

func (v *ArgoDiff) bindKeys() {
	v.actions.Bulk(ui.KeyMap{
		tcell.KeyEscape:  ui.NewKeyAction("Back", v.resetCmd, false),
		ui.KeyHelp:       ui.NewKeyAction("Shortcuts", v.app.helpCmd, false),
		ui.KeySlash:      ui.NewSharedKeyAction("Filter Mode", v.activateCmd, false),
		ui.KeyC:          ui.NewKeyAction("Copy", cpCmd(v.app.Flash(), v.text), true),
		ui.KeyF:          ui.NewKeyAction("Toggle FullScreen", v.toggleFullScreenCmd, true),
		ui.KeyW:          ui.NewKeyAction("Toggle Wrap", v.toggleWrapCmd, true),
		ui.KeyR:          ui.NewKeyAction("Refresh Diff", v.refreshCmd(false), true),
		ui.KeyShiftR:     ui.NewKeyAction("Hard Refresh Diff", v.refreshCmd(true), true),
		ui.KeyN:          ui.NewKeyAction("Next Match", v.nextCmd, true),
		ui.KeyShiftN:     ui.NewKeyAction("Prev Match", v.prevCmd, true),
		tcell.KeyTab:     ui.NewKeyAction("Next Resource", v.nextSectionCmd, true),
		tcell.KeyBacktab: ui.NewKeyAction("Prev Resource", v.prevSectionCmd, true),
		tcell.KeyCtrlU:   ui.NewKeyAction("Half Page Up", v.scrollHalfPageCmd(-1), false),
		tcell.KeyCtrlD:   ui.NewKeyAction("Half Page Down", v.scrollHalfPageCmd(1), false),
	})
}

func (v *ArgoDiff) keyboard(evt *tcell.EventKey) *tcell.EventKey {
	if a, ok := v.actions.Get(ui.AsKey(evt)); ok {
		return a.Action(evt)
	}
	return evt
}

func (v *ArgoDiff) loadDiff(hardRefresh bool) {
	v.mu.Lock()
	if v.cancel != nil {
		v.cancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	v.cancel = cancel
	v.loading = true
	v.mu.Unlock()

	ns, name := client.Namespaced(v.appFQN)
	var kubeCfg string
	if v.app.Conn() != nil && v.app.Conn().Config() != nil && v.app.Conn().Config().Flags().KubeConfig != nil {
		kubeCfg = *v.app.Conn().Config().Flags().KubeConfig
	}
	opts := argocd.DiffOpts{
		AppName:       name,
		AppNamespace:  ns,
		KubeContext:   v.app.Config.K9s.ActiveContextName(),
		KubeConfig:    kubeCfg,
		ArgoCDContext: v.app.Config.ArgoCDContext(),
		HardRefresh:   hardRefresh,
		Resource:      v.resource,
	}

	v.app.QueueUpdateDraw(func() {
		v.text.SetTextAlign(tview.AlignCenter)
		v.text.SetText("\n[yellow::b]Computing ArgoCD diff...[-::-]")
		v.updateTitle()
	})

	go func() {
		diffOut, err := argocd.RunDiff(ctx, opts)
		if ctx.Err() != nil {
			return
		}
		v.app.QueueUpdateDraw(func() {
			v.mu.Lock()
			v.loading = false
			v.mu.Unlock()
			if err != nil {
				v.rawLines = nil
				v.text.SetTextAlign(tview.AlignCenter)
				v.text.SetText(fmt.Sprintf("\n[red::b]Diff Error:[-::-] %s", tview.Escape(err.Error())))
				v.updateTitle()
				return
			}
			trimmed := strings.TrimSpace(diffOut)
			if trimmed == "" {
				v.rawLines = nil
				v.text.SetTextAlign(tview.AlignCenter)
				v.text.SetText("\n[green::b]No differences found (Synced).[-::-]")
				v.updateTitle()
				return
			}
			v.rawLines = strings.Split(strings.TrimRight(diffOut, "\n"), "\n")
			v.currentRegion = 0
			v.currentSection = -1
			v.text.ScrollToBeginning()
			v.renderDiff()
			v.updateTitle()
		})
	}()
}

func (v *ArgoDiff) renderDiff() {
	if len(v.rawLines) == 0 {
		return
	}
	v.text.SetTextAlign(tview.AlignLeft)
	matches := diffMatches(v.cmdBuff.GetText(), v.rawLines)
	v.maxRegions = len(matches)
	if v.maxRegions == 0 || v.currentRegion >= v.maxRegions {
		v.currentRegion = 0
	}
	formatted, sections := colorizeUnifiedDiff(v.app.Styles, v.rawLines, matches)
	v.sections = sections
	if v.currentSection >= len(sections) {
		v.currentSection = -1
	}
	v.text.SetText(formatted)
	v.text.Highlight()
	if v.currentRegion < v.maxRegions {
		v.text.Highlight("search_" + strconv.Itoa(v.currentRegion))
		v.text.ScrollToHighlight()
	}
}

func diffMatches(query string, lines []string) fuzzy.Matches {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil
	}
	rx, err := regexp.Compile("(?i)" + q)
	if err != nil {
		rx = regexp.MustCompile("(?i)" + regexp.QuoteMeta(q))
	}
	var out fuzzy.Matches
	for i, line := range lines {
		if rx.MatchString(line) {
			out = append(out, fuzzy.Match{Index: i, Str: line})
		}
	}
	return out
}

var normalDiffHunkRX = regexp.MustCompile(`^\d+(?:,\d+)?[acd]\d+(?:,\d+)?$`)

func colorizeUnifiedDiff(styles *config.Styles, lines []string, matches fuzzy.Matches) (string, []string) {
	if len(lines) == 0 {
		return "", nil
	}
	st := styles.Frame().Status
	addTag := "[" + st.AddColor.String() + "::-]"
	delTag := "[" + st.ErrorColor.String() + "::-]"
	hunkTag := "[" + styles.Frame().Title.FgColor.String() + "::b]"
	headerTag := "[" + styles.Views().Yaml.KeyColor.String() + "::b]"
	mutedTag := "[" + styles.Views().Yaml.ColonColor.String() + "::d]"
	matchTag := "[" + st.HighlightColor.String() + "::b]"
	valTag := "[" + styles.Views().Yaml.ValueColor.String() + "::-]"

	matchSet := make(map[int]int, len(matches))
	for i, m := range matches {
		matchSet[m.Index] = i
	}

	var (
		out      strings.Builder
		sections []string
	)
	for i, raw := range lines {
		if i > 0 {
			out.WriteByte('\n')
		}
		escaped := raw
		if strings.IndexByte(escaped, '[') >= 0 {
			escaped = tview.Escape(escaped)
		}
		regionIdx, hasMatch := matchSet[i]
		isResourceHeader := strings.HasPrefix(raw, "===== ") && strings.HasSuffix(raw, "======")
		if isResourceHeader {
			secID := "sec_" + strconv.Itoa(len(sections))
			sections = append(sections, secID)
			out.WriteString(`["` + secID + `"]`)
		}
		if hasMatch {
			out.WriteString(`["search_` + strconv.Itoa(regionIdx) + `"]`)
			out.WriteString(matchTag)
			out.WriteString(escaped)
			out.WriteString(`[-::-][""]`)
			if isResourceHeader {
				out.WriteString(`[""]`)
			}
			continue
		}

		switch {
		case isResourceHeader:
			out.WriteString(headerTag)
			out.WriteString(escaped)
			out.WriteString(`[-::-][""]`)
		case strings.HasPrefix(raw, "+++") || strings.HasPrefix(raw, "---"):
			out.WriteString(mutedTag)
			out.WriteString(escaped)
			out.WriteString("[-::-]")
		case strings.HasPrefix(raw, "@@") || normalDiffHunkRX.MatchString(raw):
			out.WriteString(hunkTag)
			out.WriteString(escaped)
			out.WriteString("[-::-]")
		case strings.HasPrefix(raw, "+") || strings.HasPrefix(raw, "> ") || raw == ">":
			out.WriteString(addTag)
			out.WriteString(escaped)
			out.WriteString("[-::-]")
		case strings.HasPrefix(raw, "-") || strings.HasPrefix(raw, "< ") || raw == "<":
			out.WriteString(delTag)
			out.WriteString(escaped)
			out.WriteString("[-::-]")
		default:
			out.WriteString(valTag)
			out.WriteString(escaped)
			out.WriteString("[-::-]")
		}
	}
	return out.String(), sections
}

func (v *ArgoDiff) BufferChanged(text, _ string) {
	v.currentRegion = 0
	v.renderDiff()
	v.updateTitle()
}

func (v *ArgoDiff) BufferCompleted(text, _ string) {
	v.currentRegion = 0
	v.renderDiff()
	v.updateTitle()
}

func (v *ArgoDiff) BufferActive(state bool, k model.BufferKind) {
	v.app.BufferActive(state, k)
}

func (v *ArgoDiff) activateCmd(evt *tcell.EventKey) *tcell.EventKey {
	if v.app.InCmdMode() {
		return evt
	}
	v.app.ResetPrompt(v.cmdBuff)
	return nil
}

func (v *ArgoDiff) resetCmd(evt *tcell.EventKey) *tcell.EventKey {
	if !v.cmdBuff.InCmdMode() {
		v.cmdBuff.Reset()
		return v.app.PrevCmd(evt)
	}
	v.cmdBuff.Reset()
	v.renderDiff()
	v.updateTitle()
	return nil
}

func (v *ArgoDiff) refreshCmd(hard bool) func(*tcell.EventKey) *tcell.EventKey {
	return func(evt *tcell.EventKey) *tcell.EventKey {
		if v.app.InCmdMode() {
			return evt
		}
		v.loadDiff(hard)
		return nil
	}
}

func (v *ArgoDiff) toggleFullScreenCmd(evt *tcell.EventKey) *tcell.EventKey {
	if v.app.InCmdMode() {
		return evt
	}
	v.setFullScreen(!v.fullScreen)
	return nil
}

func (v *ArgoDiff) setFullScreen(isFull bool) {
	v.fullScreen = isFull
	v.SetFullScreen(isFull)
}

func (v *ArgoDiff) toggleWrapCmd(evt *tcell.EventKey) *tcell.EventKey {
	if v.app.InCmdMode() {
		return evt
	}
	v.wrap = !v.wrap
	v.text.SetWrap(v.wrap)
	return nil
}

func (v *ArgoDiff) scrollHalfPageCmd(delta int) func(*tcell.EventKey) *tcell.EventKey {
	return func(evt *tcell.EventKey) *tcell.EventKey {
		if v.app.InCmdMode() {
			return evt
		}
		scrollTextHalfPage(v.text, delta)
		return nil
	}
}

func (v *ArgoDiff) nextCmd(evt *tcell.EventKey) *tcell.EventKey {
	if v.cmdBuff.Empty() || v.maxRegions == 0 {
		return evt
	}
	v.currentRegion++
	if v.currentRegion >= v.maxRegions {
		v.currentRegion = 0
	}
	v.text.Highlight("search_" + strconv.Itoa(v.currentRegion))
	v.text.ScrollToHighlight()
	v.updateTitle()
	return nil
}

func (v *ArgoDiff) prevCmd(evt *tcell.EventKey) *tcell.EventKey {
	if v.cmdBuff.Empty() || v.maxRegions == 0 {
		return evt
	}
	v.currentRegion--
	if v.currentRegion < 0 {
		v.currentRegion = v.maxRegions - 1
	}
	v.text.Highlight("search_" + strconv.Itoa(v.currentRegion))
	v.text.ScrollToHighlight()
	v.updateTitle()
	return nil
}

func (v *ArgoDiff) nextSectionCmd(evt *tcell.EventKey) *tcell.EventKey {
	if v.app.InCmdMode() || len(v.sections) == 0 {
		return evt
	}
	v.currentSection = (v.currentSection + 1) % len(v.sections)
	v.text.Highlight(v.sections[v.currentSection])
	v.text.ScrollToHighlight()
	return nil
}

func (v *ArgoDiff) prevSectionCmd(evt *tcell.EventKey) *tcell.EventKey {
	if v.app.InCmdMode() || len(v.sections) == 0 {
		return evt
	}
	v.currentSection--
	if v.currentSection < 0 {
		v.currentSection = len(v.sections) - 1
	}
	v.text.Highlight(v.sections[v.currentSection])
	v.text.ScrollToHighlight()
	return nil
}

func (v *ArgoDiff) updateTitle() {
	fmat := v.appFQN
	if v.resource != nil {
		fmat = fmt.Sprintf("%s :: %s/%s", v.appFQN, v.resource.Kind, v.resource.Name)
	}
	styles := v.app.Styles.Frame()
	title := ui.SkinTitle(fmt.Sprintf(liveViewTitleFmt, "Diff", fmat), &styles)
	if buff := v.cmdBuff.GetText(); buff != "" {
		if v.maxRegions > 0 {
			buff += fmt.Sprintf("[%d:%d]", v.currentRegion+1, v.maxRegions)
		} else {
			buff += "[0:0]"
		}
		title += ui.SkinTitle(fmt.Sprintf(ui.SearchFmt, buff), &styles)
	}
	v.SetTitle(title)
}
