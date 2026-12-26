// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"k8s.io/apimachinery/pkg/labels"
)

func TestExtractLabelSelector(t *testing.T) {
	sel, _ := labels.Parse("app=fred,env=blee")
	uu := map[string]struct {
		sel string
		err error
		e   labels.Selector
	}{
		"cool": {
			sel: "-l app=fred,env=blee",
			e:   sel,
		},
		"no-space": {
			sel: "-lapp=fred,env=blee",
			e:   sel,
		},
	}

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			sel, err := ExtractLabelSelector(u.sel)
			assert.Equal(t, u.err, err)
			assert.Equal(t, u.e, sel)
		})
	}
}
