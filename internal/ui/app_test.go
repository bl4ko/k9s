// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui_test

import (
	"testing"

	"github.com/bl4ko/k9s/internal/config/mock"
	"github.com/bl4ko/k9s/internal/ui"
	"github.com/stretchr/testify/assert"
)

func TestAppCmdAndViews(t *testing.T) {
	a := ui.NewApp(mock.NewMockConfig(t), "")
	a.Init()

	a.ActivateCmd(true)
	assert.False(t, a.HasCmd())

	a.CmdBuff().SetText("blee", "", true)
	assert.Equal(t, "blee", a.GetCmd())
	assert.True(t, a.InCmdMode())

	a.CmdBuff().SetActive(false)
	assert.False(t, a.InCmdMode())

	a.ResetCmd()
	assert.Empty(t, a.CmdBuff().GetText())

	a.GetActions().Add(ui.KeyZ, ui.KeyAction{Description: "zorg"})
	act, ok := a.GetActions().Get(ui.KeyZ)
	assert.True(t, ok)
	assert.Equal(t, "zorg", act.Description)

	for _, name := range []string{"crumbs", "logo", "prompt", "menu"} {
		assert.NotNil(t, a.Views()[name], name)
	}
	assert.NotNil(t, a.Crumbs())
	assert.NotNil(t, a.Logo())
	assert.NotNil(t, a.Prompt())
	assert.NotNil(t, a.Menu())
}
