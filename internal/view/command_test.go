// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"testing"

	"github.com/bl4ko/k9s/internal/config"
	"github.com/bl4ko/k9s/internal/config/mock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newActiveContextApp(t *testing.T) *App {
	t.Helper()
	t.Setenv(config.K9sEnvConfigDir, t.TempDir())
	require.NoError(t, config.InitLocs())
	app := NewApp(mock.NewMockConfig(t))
	_, err := app.Config.K9s.ActivateContext("ct-1-1")
	require.NoError(t, err)
	return app
}

func TestStartupCommandSkipsContextsByDefault(t *testing.T) {
	t.Run("saved-contexts-falls-back-to-pods", func(t *testing.T) {
		app := newActiveContextApp(t)
		app.Config.SetActiveView("contexts")
		p := NewCommand(app).startupCommand()
		assert.Equal(t, podCmd, p.Cmd())
	})

	t.Run("blank-view-falls-back-to-pods", func(t *testing.T) {
		app := newActiveContextApp(t)
		app.Config.SetActiveView("")
		p := NewCommand(app).startupCommand()
		assert.Equal(t, podCmd, p.Cmd())
	})

	t.Run("saved-resource-view-is-preserved", func(t *testing.T) {
		app := newActiveContextApp(t)
		app.Config.SetActiveView("v1/nodes")
		p := NewCommand(app).startupCommand()
		assert.Equal(t, "v1/nodes", p.Cmd())
	})

	t.Run("explicit-cli-ctx-is-honored", func(t *testing.T) {
		app := newActiveContextApp(t)
		app.Config.SetActiveView("v1/pods")
		c := "ctx"
		app.Config.K9s.Override(&config.Flags{Command: &c})
		p := NewCommand(app).startupCommand()
		assert.Equal(t, "ctx", p.Cmd())
	})
}
