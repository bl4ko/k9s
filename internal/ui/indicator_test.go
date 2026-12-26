// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui_test

import (
	"testing"

	"github.com/bl4ko/k9s/internal/config"
	"github.com/bl4ko/k9s/internal/config/mock"
	"github.com/bl4ko/k9s/internal/ui"
	"github.com/stretchr/testify/assert"
)

func TestStatusIndicator(t *testing.T) {
	i := ui.NewStatusIndicator(ui.NewApp(mock.NewMockConfig(t), ""), config.NewStyles())

	uu := map[string]struct {
		fn func()
		e  string
	}{
		"info": {
			fn: func() { i.Info("Blee") },
			e:  "[lawngreen::b] <Blee> ",
		},
		"warn": {
			fn: func() { i.Warn("Blee") },
			e:  "[mediumvioletred::b] <Blee> ",
		},
		"err": {
			fn: func() { i.Err("Blee") },
			e:  "[orangered::b] <Blee> ",
		},
		"reset": {
			fn: func() {
				i.SetPermanent("Blee")
				i.Info("duh")
				i.Reset()
			},
			e: "Blee",
		},
	}

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			u.fn()
			assert.Equal(t, u.e, i.GetText(false))
		})
	}
}
