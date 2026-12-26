// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui_test

import (
	"fmt"
	"testing"

	"github.com/bl4ko/k9s/internal/config"
	"github.com/bl4ko/k9s/internal/model"
	"github.com/bl4ko/k9s/internal/ui"
	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
)

func TestPrompt_FiltersControlCharacters(t *testing.T) {
	m := model.NewFishBuff(':', model.CommandBuffer)
	p := ui.NewPrompt(nil, true, config.NewStyles())
	p.SetModel(m)
	m.AddListener(p)
	m.SetActive(true)

	for _, c := range []rune{0x00, 0x01, 0x1B, 0x7F} {
		t.Run(fmt.Sprintf("0x%02X", c), func(t *testing.T) {
			p.SendKey(tcell.NewEventKey(tcell.KeyRune, c, tcell.ModNone))
			assert.Empty(t, m.GetText())
		})
	}
}

func TestPrompt_AcceptsPrintableCharacters(t *testing.T) {
	m := model.NewFishBuff(':', model.CommandBuffer)
	p := ui.NewPrompt(nil, true, config.NewStyles())
	p.SetModel(m)
	m.AddListener(p)
	m.SetActive(true)

	for _, c := range []rune{'a', 'Z', '0', '9', '!', '@', '#', '$', ' ', '[', ']', ';', 'R'} {
		t.Run(fmt.Sprintf("0x%02X", c), func(t *testing.T) {
			p.SendKey(tcell.NewEventKey(tcell.KeyRune, c, tcell.ModNone))
			assert.Contains(t, m.GetText(), string(c))
			m.ClearText(true)
		})
	}
}
