// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package data_test

import (
	"testing"

	"github.com/bl4ko/k9s/internal/config/data"
	"github.com/stretchr/testify/assert"
)

func TestViewValidate(t *testing.T) {
	uu := map[string]struct {
		v data.View
		e string
	}{
		"default": {v: *data.NewView(), e: "po"},
		"blank":   {v: data.View{}, e: "po"},
		"custom":  {v: data.View{Active: "fred"}, e: "fred"},
	}

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			u.v.Validate()
			assert.Equal(t, u.e, u.v.Active)
		})
	}
}
