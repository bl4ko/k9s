// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/bl4ko/k9s/internal/config"
	"github.com/bl4ko/k9s/internal/config/data"
	"github.com/bl4ko/k9s/internal/config/mock"
	"github.com/bl4ko/k9s/internal/model"
	"github.com/bl4ko/k9s/internal/model1"
	"github.com/bl4ko/k9s/internal/ui"
	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/cli-runtime/pkg/genericclioptions"
)

func TestSkinnedContext(t *testing.T) {
	t.Setenv(config.K9sEnvConfigDir, t.TempDir())
	require.NoError(t, config.InitLocs())

	sf := filepath.Join("..", "config", "testdata", "skins", "black-and-wtf.yaml")
	raw, err := os.ReadFile(sf)
	require.NoError(t, err)
	tf := filepath.Join(config.AppSkinsDir, "black-and-wtf.yaml")
	require.NoError(t, os.WriteFile(tf, raw, data.DefaultFileMod))

	var cfg ui.Configurator
	cfg.Config = mock.NewMockConfig(t)
	cl, ct := "cl-1", "ct-1"
	flags := genericclioptions.ConfigFlags{
		ClusterName: &cl,
		Context:     &ct,
	}

	cfg.Config.K9s = config.NewK9s(
		mock.NewMockConnection(),
		mock.NewMockKubeSettings(&flags))
	_, err = cfg.Config.K9s.ActivateContext("ct-1-1")
	require.NoError(t, err)
	cfg.Config.K9s.UI = config.UI{Skin: "black-and-wtf", Logo: "CUSTOM"}
	cfg.Styles = config.NewStyles()
	s := newMockSynchronizer(cfg.Styles)
	cfg.RefreshStyles(s)
	assert.True(t, cfg.HasSkin())
	assert.Equal(t, tcell.ColorGhostWhite.TrueColor(), model1.StdColor)
	assert.Equal(t, tcell.ColorWhiteSmoke.TrueColor(), model1.ErrColor)
	screen := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, screen.Init())
	defer screen.Fini()
	s.logo.SetRect(0, 0, ui.LogoWidth, ui.LogoArtHeight+1)
	s.logo.Draw(screen)
	r, _, style, _ := screen.GetContent(0, 0)
	assert.Equal(t, 'C', r)
	fg, _, _ := style.Decompose()
	assert.Equal(t, tcell.ColorWhite.TrueColor(), fg)
}

// Helpers...

type synchronizer struct{ logo *ui.Logo }

func newMockSynchronizer(styles *config.Styles) synchronizer {
	return synchronizer{logo: ui.NewLogo(styles)}
}

func (synchronizer) Flash() *model.Flash {
	return model.NewFlash(100 * time.Millisecond)
}
func (s synchronizer) Logo() *ui.Logo       { return s.logo }
func (synchronizer) UpdateClusterInfo()     {}
func (synchronizer) QueueUpdateDraw(func()) {}
func (synchronizer) QueueUpdate(func())     {}

func TestRefreshStylesLogo(t *testing.T) {
	cfg := ui.Configurator{Config: mock.NewMockConfig(t), Styles: config.NewStyles()}
	s := newMockSynchronizer(cfg.Styles)
	cfg.Config.K9s.UI.Logo = "GLOBAL"
	cfg.RefreshStyles(s)
	assert.Contains(t, s.Logo().Logo().GetText(false), "GLOBAL")
	ct, err := cfg.Config.K9s.ActivateContext("ct-1-1")
	require.NoError(t, err)
	ct.Logo = "CONTEXT"
	cfg.RefreshStyles(s)
	assert.Contains(t, s.Logo().Logo().GetText(false), "CONTEXT")
	cfg.RefreshStyles(s)
	assert.Contains(t, s.Logo().Logo().GetText(false), "CONTEXT")
	ct.Logo = " \n\t"
	cfg.RefreshStyles(s)
	assert.Contains(t, s.Logo().Logo().GetText(false), "GLOBAL")
}

func TestBuiltinSkinFallbackAndOverride(t *testing.T) {
	t.Setenv(config.K9sEnvConfigDir, t.TempDir())
	require.NoError(t, config.InitLocs())

	var cfg ui.Configurator
	cfg.Config = mock.NewMockConfig(t)
	cfg.Config.K9s.UI.Skin = "tokyonight-storm"
	cfg.Styles = config.NewStyles()
	s := newMockSynchronizer(cfg.Styles)

	cfg.RefreshStyles(s)
	assert.True(t, cfg.HasSkin())
	assert.Equal(t, "#24283b", cfg.Styles.Body().BgColor.String())
	assert.Equal(t, "#24283b", cfg.Styles.Table().BgColor.String())

	override := []byte("k9s:\n  body:\n    bgColor: \"#112233\"\n")
	require.NoError(t, os.WriteFile(config.SkinFileFromName("tokyonight-storm"), override, data.DefaultFileMod))
	cfg.RefreshStyles(s)
	assert.Equal(t, "#112233", cfg.Styles.Body().BgColor.String())
}
