// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"errors"
	"testing"

	"github.com/bl4ko/k9s/internal/client"
	"github.com/bl4ko/k9s/internal/config"
	"github.com/bl4ko/k9s/internal/config/mock"
	"github.com/bl4ko/k9s/internal/dao"
	"github.com/bl4ko/k9s/internal/view/cmd"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_viewMetaFor(t *testing.T) {
	uu := map[string]struct {
		cmd string
		gvr *client.GVR
		p   *cmd.Interpreter
		err error
	}{
		"empty": {
			cmd: "",
			gvr: client.PodGVR,
			err: errors.New("`` command not found"),
		},
		"toast": {
			cmd: "v1/pd",
			gvr: client.PodGVR,
			err: errors.New("`v1/pd` command not found"),
		},
		"gvr": {
			cmd: "v1/pods",
			gvr: client.PodGVR,
			p:   cmd.NewInterpreter("v1/pods"),
			err: errors.New("blah"),
		},
		"short-name": {
			cmd: "po",
			gvr: client.PodGVR,
			p:   cmd.NewInterpreter("v1/pods", "po"),
			err: errors.New("blee"),
		},
		"custom-alias": {
			cmd: "pdl",
			gvr: client.PodGVR,
			p:   cmd.NewInterpreter("v1/pods @fred 'app=blee' default", "pdl"),
			err: errors.New("blee"),
		},
		"inception": {
			cmd: "pdal blee",
			gvr: client.PodGVR,
			p:   cmd.NewInterpreter("v1/pods @fred 'app=blee' blee", "pdal", "pod"),
			err: errors.New("blee"),
		},
	}

	c := &Command{
		alias: &dao.Alias{
			Aliases: config.NewAliases(),
		},
	}
	c.alias.Define(client.PodGVR, "po", "pod", "pods", client.PodGVR.String())
	c.alias.Define(client.NewGVR("pod default"), "pd")
	c.alias.Define(client.NewGVR("pod @fred 'app=blee' default"), "pdl")
	c.alias.Define(client.NewGVR("pdl"), "pdal")

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			p := cmd.NewInterpreter(u.cmd)
			gvr, _, acmd, err := c.viewMetaFor(p)
			if err != nil {
				assert.Equal(t, u.err.Error(), err.Error())
			} else {
				assert.Equal(t, u.gvr, gvr)
				assert.Equal(t, u.p, acmd)
			}
		})
	}
}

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
