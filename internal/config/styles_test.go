// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package config_test

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/bl4ko/k9s/internal/config"
	"github.com/bl4ko/k9s/skins"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewStyle(t *testing.T) {
	s := config.NewStyles()

	assert.Equal(t, config.DefaultColor, s.K9s.Body.BgColor)
	assert.Equal(t, config.Color("cadetblue"), s.K9s.Body.FgColor)
	assert.Equal(t, config.Color("lightskyblue"), s.K9s.Frame.Status.NewColor)
}

func TestColor(t *testing.T) {
	uu := map[string]tcell.Color{
		"blah":    tcell.ColorDefault,
		"blue":    tcell.ColorBlue.TrueColor(),
		"#ffffff": tcell.NewHexColor(16777215),
		"#ff0000": tcell.NewHexColor(16711680),
	}

	for k := range uu {
		c, u := k, uu[k]
		t.Run(k, func(t *testing.T) {
			assert.Equal(t, u, config.NewColor(c).Color())
		})
	}
}

func TestSkinHappy(t *testing.T) {
	s := config.NewStyles()
	require.NoError(t, s.Load("../../skins/stock.yaml", false))
	s.Update()

	assert.Equal(t, "#1e90ff", s.Body().FgColor.String())
	assert.Equal(t, "-", s.Body().BgColor.String())
	assert.Equal(t, "-", s.Table().BgColor.String())
	assert.Equal(t, tcell.ColorDodgerBlue.TrueColor(), s.FgColor())
	assert.Equal(t, tcell.ColorDefault, s.BgColor())
	assert.Equal(t, tcell.ColorDefault, tview.Styles.PrimitiveBackgroundColor)
}

func TestBuiltinSkins(t *testing.T) {
	entries, err := fs.ReadDir(skins.FS, ".")
	require.NoError(t, err)
	require.NotEmpty(t, entries)

	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ".yaml")
		t.Run(name, func(t *testing.T) {
			assert.True(t, config.HasBuiltinSkin(name))
			raw, ok := config.BuiltinSkin(name)
			require.True(t, ok)
			s := config.NewStyles()
			require.NoError(t, s.LoadBytes(raw, false))
		})
	}
	assert.False(t, config.HasBuiltinSkin("../stock"))
	assert.False(t, config.HasBuiltinSkin("does-not-exist"))
}

func TestSkinColors(t *testing.T) {
	statusHighlight := func(s *config.Styles) config.Color { return s.Frame().Status.HighlightColor }
	yamlColon := func(s *config.Styles) config.Color { return s.Views().Yaml.ColonColor }
	bodyBg := func(s *config.Styles) config.Color { return s.Body().BgColor }

	uu := map[string]struct {
		f   string
		get func(*config.Styles) config.Color
		e   config.Color
	}{
		"everforest-dark":  {f: "../../skins/everforest-dark.yaml", get: statusHighlight, e: "#dbbc7f"},
		"dracula":          {f: "../../skins/dracula.yaml", get: statusHighlight, e: "#ffb86c"},
		"nord":             {f: "../../skins/nord.yaml", get: bodyBg, e: "#2E3440"},
		"tokyonight-storm": {f: "../../skins/tokyonight-storm.yaml", get: bodyBg, e: "#24283b"},
		"stock":            {f: "../../skins/stock.yaml", get: yamlColon, e: "white"},
		"transparent":      {f: "../../skins/transparent.yaml", get: bodyBg, e: "default"},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			s := config.NewStyles()
			require.NoError(t, s.Load(u.f, false))

			assert.Equal(t, u.e, u.get(s))
		})
	}
}

func TestSkinLoad(t *testing.T) {
	uu := map[string]struct {
		f   string
		err string
	}{
		"not-exist": {
			f:   "testdata/skins/blee.yaml",
			err: "open testdata/skins/blee.yaml: no such file or directory",
		},
		"toast": {
			f: "testdata/skins/boarked.yaml",
			err: `at '/k9s': additional properties 'bgColor', 'fgColor', 'logoColor' not allowed
at '/k9s/info': got array, want object`,
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			s := config.NewStyles()
			err := s.Load(u.f, false)
			require.Error(t, err)
			assert.Equal(t, u.err, err.Error())
			assert.Equal(t, "#5f9ea0", s.Body().FgColor.String())
			assert.Equal(t, "-", s.Body().BgColor.String())
			assert.Equal(t, "-", s.Table().BgColor.String())
			assert.Equal(t, tcell.ColorCadetBlue.TrueColor(), s.FgColor())
			assert.Equal(t, tcell.ColorDefault, s.BgColor())
			assert.Equal(t, tcell.ColorDefault, tview.Styles.PrimitiveBackgroundColor)
		})
	}
}
