// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package client

// NaturalLess compares two strings in natural order, comparing embedded
// decimal digit runs by numeric value rather than lexicographically.
func NaturalLess(s1, s2 string) bool {
	i, j := 0, 0
	for i < len(s1) && j < len(s2) {
		c1, c2 := s1[i], s2[j]
		d1 := c1 >= '0' && c1 <= '9'
		d2 := c2 >= '0' && c2 <= '9'
		if d1 != d2 {
			return d1
		}
		if !d1 {
			if c1 != c2 {
				return c1 < c2
			}
			i++
			j++
			continue
		}

		// Skip leading zeros so "02" and "2" compare numerically first.
		start1, start2 := i, j
		for i < len(s1) && s1[i] == '0' {
			i++
		}
		for j < len(s2) && s2[j] == '0' {
			j++
		}
		nz1, nz2 := i, j
		for i < len(s1) && s1[i] >= '0' && s1[i] <= '9' {
			i++
		}
		for j < len(s2) && s2[j] >= '0' && s2[j] <= '9' {
			j++
		}
		if len1, len2 := i-nz1, j-nz2; len1 != len2 {
			return len1 < len2
		}
		if cmp := s1[nz1:i]; cmp != s2[nz2:j] {
			return cmp < s2[nz2:j]
		}
		if nz1-start1 != nz2-start2 {
			return nz1-start1 > nz2-start2
		}
	}
	return len(s1) < len(s2)
}
