// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package config_test

import (
	"testing"

	"github.com/bl4ko/k9s/internal/config"
	"github.com/stretchr/testify/assert"
)

func TestLoggerValidate(t *testing.T) {
	uu := map[string]config.Logger{
		"default": config.NewLogger(),
		"zero":    {},
	}

	for k, l := range uu {
		t.Run(k, func(t *testing.T) {
			l = l.Validate()
			assert.Equal(t, int64(100), l.TailCount)
			assert.Equal(t, 5000, l.BufferSize)
			assert.Equal(t, 50, l.LogBufferSize)
		})
	}
}
