// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bl4ko/k9s/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInitLogLoc(t *testing.T) {
	prevLogFile := config.AppLogFile
	t.Cleanup(func() { config.AppLogFile = prevLogFile })

	tmp, err := config.UserTmpDir()
	require.NoError(t, err)

	base := t.TempDir()
	uu := map[string]struct {
		env string
		dir string
		e   string
	}{
		"log-env": {
			env: config.K9sEnvLogsDir,
			dir: filepath.Join(base, "logs"),
			e:   filepath.Join(base, "logs", "k9s.log"),
		},
		"xdg-env": {
			env: "XDG_STATE_HOME",
			dir: filepath.Join(base, "xdg-state"),
			e:   filepath.Join(base, "xdg-state", "k9s", "k9s.log"),
		},
		"cfg-env": {
			env: config.K9sEnvConfigDir,
			dir: filepath.Join(base, "k9s-cfg"),
			e:   filepath.Join(tmp, "k9s.log"),
		},
	}

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			t.Setenv(config.K9sEnvLogsDir, "")
			t.Setenv("XDG_STATE_HOME", "")
			t.Setenv(config.K9sEnvConfigDir, "")
			t.Setenv(u.env, u.dir)

			require.NoError(t, config.InitLogLoc())
			assert.Equal(t, u.e, config.AppLogFile)
			if k == "cfg-env" {
				t.Cleanup(func() { _ = os.RemoveAll(config.AppLogFile) })
			}
		})
	}
}

func TestSkinFileFromName(t *testing.T) {
	prevSkinsDir := config.AppSkinsDir
	t.Cleanup(func() { config.AppSkinsDir = prevSkinsDir })

	skinsDir := filepath.Join(t.TempDir(), "skins")
	config.AppSkinsDir = skinsDir

	uu := map[string]struct {
		n string
		e string
	}{
		"empty": {
			e: filepath.Join(skinsDir, "stock.yaml"),
		},
		"happy": {
			n: "fred-blee",
			e: filepath.Join(skinsDir, "fred-blee.yaml"),
		},
	}

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			assert.Equal(t, u.e, config.SkinFileFromName(u.n))
		})
	}
}
