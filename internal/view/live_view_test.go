// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"strings"
	"testing"

	"github.com/bl4ko/k9s/internal/config"
	"github.com/bl4ko/k9s/internal/config/mock"
	"github.com/gdamore/tcell/v2"
	"github.com/sahilm/fuzzy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLiveViewSetText(t *testing.T) {
	s := `
apiVersion: v1
  data:
    the secret name you want to quote to use tls.","title":"secretName","type":"string"}},"required":["http","class","classInSpec"],"type":"object"}
`

	v := NewLiveView(NewApp(mock.NewMockConfig(t)), "fred", nil)
	require.NoError(t, v.Init(context.Background()))
	v.text.SetText(colorizeYAML(config.Yaml{}, s))

	assert.Equal(t, s, sanitizeEsc(v.text.GetText(true)))
}

func TestDescribeRenderBackgroundAndFrame(t *testing.T) {
	app := NewApp(mock.NewMockConfig(t))
	raw, ok := config.BuiltinSkin("tokyonight-storm")
	require.True(t, ok)
	require.NoError(t, app.Styles.LoadBytes(raw, false))
	app.Styles.Update()

	v := NewLiveView(app, describeAction, nil)
	require.NoError(t, v.Init(context.Background()))

	sample := strings.Join([]string{
		"Name:         a0.bezigrad.home",
		"Labels:       beta.kubernetes.io/arch=arm64",
		"              kubernetes.io/os=linux",
		"Annotations:  csi.volume.kubernetes.io/nodeid: {\"id\":\"1\"}",
		"Conditions:",
		"  Type            Status  Reason",
		"  ----            ------  ------",
		"  MemoryPressure  False   KubeletHasSufficientMemory",
		"  Ready           True    KubeletReady",
		"Events:           <none>",
	}, "\n")

	formatted, sections := colorizeDescribe(app.Styles, strings.Split(sample, "\n"), nil)
	assert.Len(t, sections, 4)
	v.text.SetText(formatted)
	assert.Equal(t, sample, sanitizeEsc(v.text.GetText(true)))

	sc := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, sc.Init())
	defer sc.Fini()
	const w, h = 80, 14
	sc.SetSize(w, h)
	v.SetRect(0, 0, w, h)
	v.Draw(sc)

	wantBg := config.NewColor("#24283b").Color()
	for y := 1; y < h; y++ {
		for _, x := range []int{0, 1, w - 1} {
			r, _, st, _ := sc.GetContent(x, y)
			assert.NotEqual(t, '│', r, "unexpected vertical border at (%d,%d)", x, y)
			_, bg, _ := st.Decompose()
			assert.Equal(t, wantBg, bg, "unpainted background at (%d,%d)", x, y)
		}
	}
}

func TestDescribeSearchHighlightsPreservePlainText(t *testing.T) {
	styles := config.NewStyles()
	lines := []string{
		"Labels:       beta.kubernetes.io/arch=arm64",
		"Conditions:",
		"  Ready       True    KubeletReady",
	}
	matches := fuzzy.Matches{
		{Str: "ready", Index: 2, MatchedIndexes: []int{2, 3, 4, 5, 6}},
		{Str: "ready", Index: 2, MatchedIndexes: []int{29, 30, 31, 32, 33}},
	}

	formatted, sections := colorizeDescribe(styles, lines, matches)
	assert.Len(t, sections, 2)
	assert.Contains(t, formatted, `["search_0"]`)
	assert.Contains(t, formatted, `["search_1"]`)

	v := NewLiveView(NewApp(mock.NewMockConfig(t)), describeAction, nil)
	require.NoError(t, v.Init(context.Background()))
	v.text.SetText(formatted)
	assert.Equal(t, strings.Join(lines, "\n"), sanitizeEsc(v.text.GetText(true)))

	sc := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, sc.Init())
	defer sc.Fini()
	sc.SetSize(80, 10)
	v.SetRect(0, 0, 80, 10)
	v.Draw(sc)
	for y := 1; y < 10; y++ {
		for x := range 80 {
			_, _, st, _ := sc.GetContent(x, y)
			_, _, attr := st.Decompose()
			assert.Zero(t, attr&tcell.AttrUnderline, "unexpected underline at (%d,%d)", x, y)
		}
	}
}

func TestLiveViewHalfPageScroll(t *testing.T) {
	v := NewLiveView(NewApp(mock.NewMockConfig(t)), describeAction, nil)
	require.NoError(t, v.Init(context.Background()))

	lines := make([]string, 100)
	for i := range lines {
		lines[i] = "line"
	}
	v.text.SetText(strings.Join(lines, "\n"))

	sc := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, sc.Init())
	defer sc.Fini()
	sc.SetSize(80, 21)
	v.SetRect(0, 0, 80, 21)
	v.Draw(sc)

	assert.Nil(t, v.keyboard(tcell.NewEventKey(tcell.KeyCtrlD, 0, tcell.ModCtrl)))
	v.Draw(sc)
	row, _ := v.text.GetScrollOffset()
	assert.Equal(t, 10, row)

	assert.Nil(t, v.keyboard(tcell.NewEventKey(tcell.KeyCtrlU, 0, tcell.ModCtrl)))
	v.Draw(sc)
	row, _ = v.text.GetScrollOffset()
	assert.Equal(t, 0, row)
}

func TestDescribeColonlessTopSections(t *testing.T) {
	styles := config.NewStyles()
	lines := []string{
		"Name:         arc-delphi-jobs",
		"Status:       Active",
		"",
		"Resource Quotas",
		"  Name:       arc-runners-quota",
		"",
		"Resource Limits",
		"  Type        Resource  Min",
		"  ----        --------  ---",
		"  Container   memory    -",
		"",
		"Data",
		"====",
		"config.yaml:",
		"----",
		"key: val",
	}

	formatted, sections := colorizeDescribe(styles, lines, nil)
	assert.Equal(t, []string{"section_0", "section_1", "section_2", "section_3"}, sections)
	assert.Contains(t, formatted, `["section_0"]`+"["+styles.Frame().Title.FgColor.String()+"::b]Resource Quotas"+`[""]`)
	assert.Contains(t, formatted, `["section_1"]`+"["+styles.Frame().Title.FgColor.String()+"::b]Resource Limits"+`[""]`)
	assert.Contains(t, formatted, `["section_2"]`+"["+styles.Frame().Title.FgColor.String()+"::b]Data"+`[""]`)

	v := NewLiveView(NewApp(mock.NewMockConfig(t)), describeAction, nil)
	require.NoError(t, v.Init(context.Background()))
	v.text.SetText(formatted)
	assert.Equal(t, strings.Join(lines, "\n"), sanitizeEsc(v.text.GetText(true)))
}

func TestDescribeTaintsAndConditionTypeColors(t *testing.T) {
	styles := config.NewStyles()
	pal := newDescribePalette(styles)
	lines := []string{
		"Taints:       arch=arm64:NoSchedule",
		"              node-role.kubernetes.io/control-plane:NoSchedule",
		"Conditions:",
		"  Ready       True   KubeletReady",
	}

	formatted, _ := colorizeDescribe(styles, lines, nil)
	assert.Contains(t, formatted, pal.subKey+"arch"+pal.colon+"="+pal.val+"arm64"+pal.colon+":"+pal.warn+"NoSchedule")
	assert.Contains(t, formatted, pal.subKey+"node-role.kubernetes.io/control-plane"+pal.colon+":"+pal.warn+"NoSchedule")
	assert.Contains(t, formatted, "  "+pal.val+"Ready       "+pal.good+"True")
}
