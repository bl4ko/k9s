// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package model1

import (
	"testing"

	"github.com/bl4ko/k9s/internal/client"
	"github.com/stretchr/testify/assert"
)

func TestTableDataColumnFilter(t *testing.T) {
	td := NewTableDataWithRows(
		client.NewGVR("argoproj.io/v1alpha1/applications"),
		Header{
			HeaderColumn{Name: "NAMESPACE"},
			HeaderColumn{Name: "NAME"},
			HeaderColumn{Name: "SYNC"},
			HeaderColumn{Name: "HEALTH"},
			HeaderColumn{Name: "PROJECT"},
			HeaderColumn{Name: "AGE", Attrs: Attrs{Time: true}},
		},
		NewRowEventsWithEvts(
			RowEvent{Row: Row{ID: "argocd/a", Fields: Fields{"argocd", "alloy", "OutOfSync", "Degraded", "obs", "2d"}}},
			RowEvent{Row: Row{ID: "argocd/b", Fields: Fields{"argocd", "loki", "OutOfSync", "Healthy", "obs", "5d"}}},
			RowEvent{Row: Row{ID: "argocd/c", Fields: Fields{"argocd", "coredns", "Synced", "Healthy", "infra", "10d"}}},
			RowEvent{Row: Row{ID: "team/d", Fields: Fields{"team", "web", "Synced", "Progressing", "apps", "1h"}}},
		),
	)

	tests := map[string]struct {
		filter string
		want   []string
	}{
		"column exact": {
			filter: "sync=OutOfSync",
			want:   []string{"argocd/a", "argocd/b"},
		},
		"column prefix and case-insensitive": {
			filter: "hea=deg",
			want:   []string{"argocd/a"},
		},
		"column negated": {
			filter: "sync!=Synced",
			want:   []string{"argocd/a", "argocd/b"},
		},
		"multi-clause AND": {
			filter: "sync=out health=healthy",
			want:   []string{"argocd/b"},
		},
		"ns shorthand and term": {
			filter: "ns=argocd proj=obs !loki",
			want:   []string{"argocd/a"},
		},
		"colon separator": {
			filter: "health:prog",
			want:   []string{"team/d"},
		},
		"single token regex preserved": {
			filter: "core",
			want:   []string{"argocd/c"},
		},
		"single token inverse preserved": {
			filter: "!Synced",
			want:   []string{"argocd/a", "argocd/b"},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got := td.Filter(FilterOpts{Filter: tc.filter})
			var ids []string
			got.RowsRange(func(_ int, re RowEvent) bool {
				ids = append(ids, re.Row.ID)
				return true
			})
			assert.Equal(t, tc.want, ids)
		})
	}
}
