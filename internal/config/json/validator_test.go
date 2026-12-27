// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package json_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bl4ko/k9s/internal/config/json"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testValidator = json.NewValidator()

func TestValidateSkinDir(t *testing.T) {
	skinDir := "../../../skins"
	ee, err := os.ReadDir(skinDir)
	require.NoError(t, err)
	for _, e := range ee {
		if e.IsDir() || e.Name() == "embed.go" {
			continue
		}
		ext := filepath.Ext(e.Name())
		assert.Equal(t, ".yaml", ext, "expected yaml file: %q", e.Name())
		assert.NotContains(t, "_", e.Name(), "underscore in: %q", e.Name())
		bb, err := os.ReadFile(filepath.Join(skinDir, e.Name()))
		require.NoError(t, err)
		require.NoError(t, testValidator.Validate(json.SkinSchema, bb), e.Name())
	}
}

func TestValidateSchemas(t *testing.T) {
	uu := map[string]struct {
		schema string
		f      string
		err    string
	}{
		"skin/happy":    {schema: json.SkinSchema, f: "testdata/skins/cool.yaml"},
		"skin/toast":    {schema: json.SkinSchema, f: "testdata/skins/toast.yaml", err: `at '/k9s': additional properties 'bodys' not allowed`},
		"k9s/happy":     {schema: json.K9sSchema, f: "testdata/k9s/cool.yaml"},
		"k9s/toast":     {schema: json.K9sSchema, f: "testdata/k9s/toast.yaml", err: `at '/k9s': additional properties 'shellPods' not allowed`},
		"context/happy": {schema: json.ContextSchema, f: "testdata/context/cool.yaml"},
		"context/toast": {schema: json.ContextSchema, f: "testdata/context/toast.yaml", err: `at '/k9s': additional properties 'fred', 'namespaces' not allowed`},
		"aliases/happy": {schema: json.AliasesSchema, f: "testdata/aliases/cool.yaml"},
		"aliases/toast": {
			schema: json.AliasesSchema,
			f:      "testdata/aliases/toast.yaml",
			err: `at '': additional properties 'alias' not allowed
at '': missing property 'aliases'`,
		},
		"views/happy": {schema: json.ViewsSchema, f: "testdata/views/cool.yaml"},
		"views/toast": {
			schema: json.ViewsSchema,
			f:      "testdata/views/toast.yaml",
			err: `at '/views/v1~1endpoints': additional properties 'cols', 'sortCol' not allowed
at '/views/v1~1endpoints': missing property 'columns'
at '/views/v1~1nodes': got null, want object`,
		},
	}

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			bb, err := os.ReadFile(u.f)
			require.NoError(t, err)
			err = testValidator.Validate(u.schema, bb)
			if u.err == "" {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Equal(t, u.err, err.Error())
		})
	}
}

func TestValidateSkinFieldTypes(t *testing.T) {
	uu := map[string]struct {
		raw string
		err string
	}{
		"status/addColor": {
			raw: "k9s:\n  frame:\n    status:\n      addColor: 1\n",
			err: "at '/k9s/frame/status/addColor': got number, want string",
		},
		"table":  {raw: "k9s:\n  views:\n    table:\n      fgColor: 1\n", err: "got number, want string"},
		"header": {raw: "k9s:\n  views:\n    table:\n      header:\n        sorterColor: 1\n", err: "got number, want string"},
		"xray":   {raw: "k9s:\n  views:\n    xray:\n      cursorColor: 1\n", err: "got number, want string"},
		"yaml":   {raw: "k9s:\n  views:\n    yaml:\n      keyColor: 1\n", err: "got number, want string"},
		"logs":   {raw: "k9s:\n  views:\n    logs:\n      indicator:\n        toggleOnColor: 1\n", err: "got number, want string"},
	}

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			err := testValidator.Validate(json.SkinSchema, []byte(u.raw))
			require.Error(t, err)
			assert.Contains(t, err.Error(), u.err)
		})
	}
}
