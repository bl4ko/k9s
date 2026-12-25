// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui_test

import (
	"testing"

	"github.com/bl4ko/k9s/internal/config/mock"
	"github.com/bl4ko/k9s/internal/model"
	"github.com/bl4ko/k9s/internal/ui"
	"github.com/stretchr/testify/assert"
)

func TestFlash(t *testing.T) {
	uu := map[string]struct {
		l    model.FlashLevel
		i, e string
	}{
		"info": {l: model.FlashInfo, i: "hello", e: "😎 hello\n"},
		"warn": {l: model.FlashWarn, i: "hello", e: "😗 hello\n"},
		"err":  {l: model.FlashErr, i: "hello", e: "😡 hello\n"},
	}

	a := ui.NewApp(mock.NewMockConfig(t), "test")
	f := ui.NewFlash(a)
	f.SetTestMode(true)

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			f.SetMessage(model.LevelMessage{Level: u.l, Text: u.i})
			assert.Equal(t, u.e, f.GetText(false))
		})
	}
}
