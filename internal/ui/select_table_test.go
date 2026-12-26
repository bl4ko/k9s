// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui

import (
	"testing"

	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"
	"k8s.io/apimachinery/pkg/util/sets"
)

func TestClearMark(t *testing.T) {
	uu := map[string]struct {
		marks []string
	}{
		"empty":    {},
		"single":   {marks: []string{"id1"}},
		"multiple": {marks: []string{"id1", "id2", "id3"}},
	}

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			s := SelectTable{
				Table: tview.NewTable(),
				marks: sets.New(u.marks...),
			}
			s.ClearMarks()
			assert.Empty(t, s.marks)
		})
	}
}
