// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package data_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bl4ko/k9s/internal/config/data"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

func TestSanitizeFileName(t *testing.T) {
	uu := map[string]struct {
		file, e string
	}{
		"empty": {},
		"plain": {
			file: "bumble-bee-tuna",
			e:    "bumble-bee-tuna",
		},
		"slash": {
			file: "bumble/bee/tuna",
			e:    "bumble-bee-tuna",
		},
		"column": {
			file: "bumble::bee:tuna",
			e:    "bumble-bee-tuna",
		},
		"eks": {
			file: "arn:aws:eks:us-east-1:123456789:cluster/us-east-1-app-dev-common-eks",
			e:    "arn-aws-eks-us-east-1-123456789-cluster-us-east-1-app-dev-common-eks",
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			assert.Equal(t, u.e, data.SanitizeFileName(u.file))
		})
	}
}

func TestEnsureDirPath(t *testing.T) {
	const mod os.FileMode = 0744

	for _, preCreate := range []bool{false, true} {
		name := "missing"
		if preCreate {
			name = "existing"
		}
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "k9s-test")
			if preCreate {
				require.NoError(t, os.Mkdir(dir, mod))
			}
			require.NoError(t, data.EnsureDirPath(filepath.Join(dir, "duh.yaml"), mod))

			p, err := os.Stat(dir)
			require.NoError(t, err)
			assert.Equal(t, "drwxr--r--", p.Mode().String())
		})
	}
}

func TestSaveYAML(t *testing.T) {
	type payload struct {
		Name  string `yaml:"name"`
		Count int    `yaml:"count"`
	}

	path := filepath.Join(t.TempDir(), "out.yaml")
	require.NoError(t, data.SaveYAML(path, payload{Name: "fred", Count: 3}))

	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	var out payload
	require.NoError(t, yaml.Unmarshal(raw, &out))
	assert.Equal(t, payload{Name: "fred", Count: 3}, out)

	require.NoError(t, data.SaveYAML(path, payload{Name: "bo", Count: 7}))
	raw, err = os.ReadFile(path)
	require.NoError(t, err)
	require.NoError(t, yaml.Unmarshal(raw, &out))
	assert.Equal(t, payload{Name: "bo", Count: 7}, out)
}
