// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view_test

import (
	"strings"
	"testing"

	"github.com/bl4ko/k9s/internal/client"
	"github.com/bl4ko/k9s/internal/dao"
	"github.com/bl4ko/k9s/internal/ui"
	"github.com/bl4ko/k9s/internal/view"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLog(t *testing.T) {
	opts := dao.LogOptions{
		Path:      "fred/p1",
		Container: "blee",
	}
	v := view.NewLog(client.PodGVR, &opts)
	require.NoError(t, v.Init(makeContext(t)))

	ii := dao.NewLogItems()
	ii.Add(dao.NewLogItemFromString("blee\n"), dao.NewLogItemFromString("bozo\n"))
	ll := make([][]byte, ii.Len())
	ii.Lines(0, false, ll)
	v.Flush(ll)

	assert.Equal(t, "Waiting for logs...\nblee\nbozo\n", v.Logs().GetText(true))
}

func TestLogFlush(t *testing.T) {
	opts := dao.LogOptions{
		Path:      "fred/p1",
		Container: "blee",
	}
	v := view.NewLog(client.PodGVR, &opts)
	require.NoError(t, v.Init(makeContext(t)))

	items := dao.NewLogItems()
	items.Add(
		dao.NewLogItemFromString("\033[0;30mblee\n"),
		dao.NewLogItemFromString("\033[0;32mBozo\n"),
	)
	ll := make([][]byte, items.Len())
	items.Lines(0, false, ll)
	v.Flush(ll)

	assert.Equal(t, "[orange::d]Waiting for logs...\n[black:-:-]blee\n[green:-:-]Bozo\n", v.Logs().GetText(false))
}

func BenchmarkLogFlush(b *testing.B) {
	opts := dao.LogOptions{
		Path:      "fred/p1",
		Container: "blee",
	}
	v := view.NewLog(client.PodGVR, &opts)
	_ = v.Init(makeContext(b))

	items := dao.NewLogItems()
	items.Add(
		dao.NewLogItemFromString("\033[0;30mblee\n"),
		dao.NewLogItemFromString("\033[0;101mBozo\n"),
		dao.NewLogItemFromString("\033[0;101mBozo\n"),
	)
	ll := make([][]byte, items.Len())
	items.Lines(0, false, ll)

	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		v.Flush(ll)
	}
}

func TestAllContainerKeyBinding(t *testing.T) {
	uu := map[string]struct {
		opts *dao.LogOptions
		e    bool
	}{
		"action-present": {
			opts: &dao.LogOptions{Path: "", DefaultContainer: "container"},
			e:    true,
		},
		"action-missing": {
			opts: &dao.LogOptions{},
		},
	}
	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			v := view.NewLog(client.PodGVR, u.opts)
			require.NoError(t, v.Init(makeContext(t)))
			_, got := v.Logs().Actions().Get(ui.KeyA)
			assert.Equal(t, u.e, got)
		})
	}
}

func screenRow(sc tcell.SimulationScreen, y, width int) string {
	var b strings.Builder
	for x := range width {
		r, _, _, _ := sc.GetContent(x, y)
		b.WriteRune(r)
	}
	return b.String()
}

func assertNoVerticalBorders(t *testing.T, sc tcell.SimulationScreen, startY, endY, width int) {
	t.Helper()
	for y := startY; y < endY; y++ {
		left, _, _, _ := sc.GetContent(0, y)
		right, _, _, _ := sc.GetContent(width-1, y)
		assert.NotContains(t, []rune{'│', '║'}, left, "row %d col 0 has vertical border", y)
		assert.NotContains(t, []rune{'│', '║'}, right, "row %d col %d has vertical border", y, width-1)
	}
}

func TestLogRenderHasNoSideBorders(t *testing.T) {
	const (
		width  = 80
		height = 10
		topY   = 2
		viewH  = 8
	)

	opts := dao.LogOptions{
		Path:      "fred/p1",
		Container: "blee",
	}
	v := view.NewLog(client.PodGVR, &opts)
	require.NoError(t, v.Init(makeContext(t)))

	line1 := "2026/12/24 00:04:06| Adding domain svc.cluster.local from /etc/resolv.conf"
	line2 := "2026/12/24 00:04:06| Adding domain cluster.local from /etc/resolv.conf"
	v.Logs().Clear()
	ii := dao.NewLogItems()
	ii.Add(
		dao.NewLogItemFromString("2026-12-24T00:04:06Z "+line1+"\n"),
		dao.NewLogItemFromString("2026-12-24T00:04:06Z "+line2+"\n"),
	)
	ll := make([][]byte, ii.Len())
	ii.Lines(0, false, ll)
	v.Flush(ll)
	v.Focus(func(p tview.Primitive) { p.Focus(nil) })

	sc := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, sc.Init())
	defer sc.Fini()
	sc.SetSize(width, height)

	v.SetRect(0, topY, width, viewH)
	v.Draw(sc)

	titleRow := screenRow(sc, topY, width)
	assert.Contains(t, titleRow, "Logs(fred/p1:blee)[tail]")
	assert.Contains(t, screenRow(sc, topY+1, width), "Autoscroll:On")
	assertNoVerticalBorders(t, sc, topY, topY+viewH, width)
	assert.Equal(t, line1, strings.TrimRight(screenRow(sc, topY+2, width), " "))
	assert.Equal(t, line2, strings.TrimRight(screenRow(sc, topY+3, width), " "))
	assert.Equal(t, strings.Repeat(string(tview.Borders.HorizontalFocus), width), screenRow(sc, topY+viewH-1, width))

	v.SendKeys(ui.KeyF)
	sc.Clear()
	v.SetRect(0, topY, width, viewH)
	v.Draw(sc)

	assert.Contains(t, screenRow(sc, 0, width), "FullScreen:On")
	assertNoVerticalBorders(t, sc, 0, height, width)
	assert.Equal(t, line1, strings.TrimRight(screenRow(sc, 1, width), " "))
	assert.Equal(t, line2, strings.TrimRight(screenRow(sc, 2, width), " "))

	v.SendKeys(ui.KeyF)
	sc.Clear()
	v.SetRect(0, topY, width, viewH)
	v.Draw(sc)

	assert.Contains(t, screenRow(sc, topY, width), "Logs(fred/p1:blee)[tail]")
	assert.Contains(t, screenRow(sc, topY+1, width), "FullScreen:Off")
	assertNoVerticalBorders(t, sc, topY, topY+viewH, width)
	assert.Equal(t, line1, strings.TrimRight(screenRow(sc, topY+2, width), " "))
	assert.Equal(t, line2, strings.TrimRight(screenRow(sc, topY+3, width), " "))
}

func TestLogMarkFitsInnerWidth(t *testing.T) {
	const (
		width  = 40
		height = 8
	)

	opts := dao.LogOptions{
		Path:      "fred/p1",
		Container: "blee",
	}
	v := view.NewLog(client.PodGVR, &opts)
	require.NoError(t, v.Init(makeContext(t)))
	v.Logs().Clear()

	sc := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, sc.Init())
	defer sc.Fini()
	sc.SetSize(width, height)

	v.SetRect(0, 0, width, height)
	v.Draw(sc)

	v.SendKeys(ui.KeyM)
	v.Draw(sc)

	assert.Equal(t, strings.Repeat("-", width), screenRow(sc, 2, width))
}
