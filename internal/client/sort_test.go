// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package client

import "testing"

func TestNaturalLess(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"a", "b", true},
		{"b", "a", false},
		{"a", "a", false},
		{"pod-2", "pod-10", true},
		{"pod-10", "pod-2", false},
		{"pod-02", "pod-2", true},
		{"pod-2", "pod-02", false},
		{"1a", "a1", true},
		{"a1", "1a", false},
		{"v1.2.3", "v1.10.0", true},
		{"abc", "abcd", true},
		{"abcd", "abc", false},
	}
	for _, tc := range cases {
		if got := NaturalLess(tc.a, tc.b); got != tc.want {
			t.Errorf("NaturalLess(%q, %q) = %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
}
