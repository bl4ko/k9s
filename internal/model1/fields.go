// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package model1

import "slices"

// Fields represents a collection of row fields.
type Fields []string

// Customize returns a subset of fields.
func (f Fields) Customize(cols []int, out Fields) {
	for i, c := range cols {
		if c < 0 {
			out[i] = NAValue
			continue
		}
		if c < len(f) {
			out[i] = f[c]
		}
	}
}

// Diff returns true if fields differ or false otherwise.
func (f Fields) Diff(ff Fields, ageCol int) bool {
	if len(f) != len(ff) {
		return true
	}
	if ageCol < 0 {
		if len(f) == 0 {
			return false
		}
		return !slices.Equal(f[:len(f)-1], ff[:len(ff)-1])
	}
	if !slices.Equal(f[:ageCol], ff[:ageCol]) {
		return true
	}
	return !slices.Equal(f[ageCol+1:], ff[ageCol+1:])
}

// Clone returns a copy of the fields.
func (f Fields) Clone() Fields {
	cp := make(Fields, len(f))
	copy(cp, f)

	return cp
}
