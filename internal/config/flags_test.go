// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package config_test

import (
	"path/filepath"
	"testing"

	"github.com/bl4ko/k9s/internal/config"
	"github.com/stretchr/testify/assert"
)

func TestNewFlags(t *testing.T) {
	prev := config.AppLogFile
	t.Cleanup(func() { config.AppLogFile = prev })
	logFile := filepath.Join(t.TempDir(), "k9s.log")
	config.AppLogFile = logFile

	f := config.NewFlags()
	assert.InDelta(t, 2.0, *f.RefreshRate, 0.001)
	assert.Equal(t, "info", *f.LogLevel)
	assert.Equal(t, logFile, *f.LogFile)
	assert.Empty(t, *f.Command)
	assert.False(t, *f.Headless)
	assert.False(t, *f.Logoless)
	assert.False(t, *f.AllNamespaces)
	assert.False(t, *f.ReadOnly)
	assert.False(t, *f.Write)
	assert.False(t, *f.Crumbsless)
}
