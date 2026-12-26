// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package config

import (
	"path/filepath"
	"testing"

	"github.com/bl4ko/k9s/internal/config/data"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_initXDGLocs(t *testing.T) {
	prevConfigDir, prevConfigFile, prevContextsDir := AppConfigDir, AppConfigFile, AppContextsDir
	prevSkinsDir, prevViewsFile, prevJumpsFile := AppSkinsDir, AppViewsFile, AppJumpsFile
	prevAliasesFile, prevHotKeysFile := AppAliasesFile, AppHotKeysFile
	t.Cleanup(func() {
		AppConfigDir, AppConfigFile, AppContextsDir = prevConfigDir, prevConfigFile, prevContextsDir
		AppSkinsDir, AppViewsFile, AppJumpsFile = prevSkinsDir, prevViewsFile, prevJumpsFile
		AppAliasesFile, AppHotKeysFile = prevAliasesFile, prevHotKeysFile
	})

	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, "k9s-xdg", "config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(tmp, "k9s-xdg", "cache"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(tmp, "k9s-xdg", "state"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(tmp, "k9s-xdg", "data"))

	require.NoError(t, initXDGLocs())
	assert.Equal(t, filepath.Join(tmp, "k9s-xdg", "config", "k9s"), AppConfigDir)
	assert.Equal(t, filepath.Join(tmp, "k9s-xdg", "config", "k9s", data.MainConfigFile), AppConfigFile)
	assert.Equal(t, filepath.Join(tmp, "k9s-xdg", "data", "k9s", "clusters"), AppContextsDir)
	assert.Equal(t, filepath.Join(tmp, "k9s-xdg", "data", "k9s", "clusters", "cl-1", "ct-1-1", "hotkeys.yaml"), AppContextHotkeysFile("cl-1", "ct-1-1"))
	assert.Equal(t, filepath.Join(tmp, "k9s-xdg", "data", "k9s", "clusters", "cl-1", "ct-1-1", data.MainConfigFile), AppContextConfig("cl-1", "ct-1-1"))
	hk, err := EnsureHotkeysCfgFile()
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(tmp, "k9s-xdg", "config", "k9s", "hotkeys.yaml"), hk)
}
