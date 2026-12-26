// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSplitShellWords(t *testing.T) {
	cases := []struct {
		in      string
		want    []string
		wantErr bool
	}{
		{in: `code -w`, want: []string{"code", "-w"}},
		{in: `"/Applications/Sublime Text.app/bin/subl" -w`, want: []string{"/Applications/Sublime Text.app/bin/subl", "-w"}},
		{in: `vim -c 'set ft=yaml'`, want: []string{"vim", "-c", "set ft=yaml"}},
		{in: `grep -E "foo\"bar"`, want: []string{"grep", "-E", `foo"bar`}},
		{in: `a\ b c`, want: []string{"a b", "c"}},
		{in: `"unterminated`, wantErr: true},
	}
	for _, tc := range cases {
		got, err := splitShellWords(tc.in)
		if tc.wantErr {
			require.Error(t, err, tc.in)
			continue
		}
		require.NoError(t, err, tc.in)
		assert.Equal(t, tc.want, got, tc.in)
	}
}
