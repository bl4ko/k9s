// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package model_test

import (
	"testing"

	"github.com/bl4ko/k9s/internal/model"
	"github.com/sahilm/fuzzy"
	"github.com/stretchr/testify/assert"
)

func TestTextFilter(t *testing.T) {
	uu := map[string]struct {
		filter   string
		filtered int
		matches  int
		index    int
	}{
		"no-filter": {},
		"rx-match": {
			filter:   "world",
			filtered: 1,
			matches:  1,
			index:    6,
		},
		"fuzzy-match": {
			filter:   "-f world",
			filtered: 1,
			matches:  1,
			index:    6,
		},
		"no-match": {
			filter:   "blee",
			filtered: 1,
		},
	}

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			m := model.NewText()
			lis := textLis{}
			m.AddListener(&lis)
			m.SetText("Hello World\nBumbleBeeTuna")
			if u.filter != "" {
				m.Filter(u.filter)
			}

			assert.Equal(t, 1, lis.changed)
			assert.Equal(t, 2, lis.lines)
			assert.Equal(t, u.filtered, lis.filtered)
			assert.Equal(t, u.matches, lis.matches)
			assert.Equal(t, u.index, lis.index)
		})
	}
}

type textLis struct {
	changed, filtered, matches, lines, index int
}

func (l *textLis) TextChanged(ll []string) {
	l.lines = len(ll)
	l.changed++
}

func (l *textLis) TextFiltered(_ []string, mm fuzzy.Matches) {
	l.matches = len(mm)
	l.filtered++
	if len(mm) > 0 && len(mm[0].MatchedIndexes) > 0 {
		l.index = mm[0].MatchedIndexes[0]
	}
}
