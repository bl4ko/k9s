// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDecodeHelmRelease(t *testing.T) {
	payload := `{"name":"demo","namespace":"default","version":3,"info":{"status":"deployed","notes":"hello","description":"Upgrade complete","last_deployed":"2026-12-26T10:00:00Z"},"chart":{"metadata":{"name":"app","version":"1.2.3","appVersion":"2.0.0"},"values":{"a":1,"nested":{"x":1,"y":2}}},"config":{"nested":{"y":9}},"manifest":"kind: ConfigMap"}`

	var gz bytes.Buffer
	w := gzip.NewWriter(&gz)
	_, err := w.Write([]byte(payload))
	require.NoError(t, err)
	require.NoError(t, w.Close())

	for name, encoded := range map[string]string{
		"gzipped": base64.StdEncoding.EncodeToString(gz.Bytes()),
		"plain":   base64.StdEncoding.EncodeToString([]byte(payload)),
	} {
		t.Run(name, func(t *testing.T) {
			rel, err := decodeHelmRelease(encoded)
			require.NoError(t, err)
			assert.Equal(t, "demo", rel.Name)
			assert.Equal(t, "default", rel.Namespace)
			assert.Equal(t, 3, rel.Version)
			assert.Equal(t, "deployed", rel.Info.Status)
			assert.Equal(t, "hello", rel.Info.Notes)
			assert.Equal(t, "app", rel.Chart.Metadata.Name)
			assert.Equal(t, "kind: ConfigMap", rel.Manifest)

			merged := coalesceHelmValues(rel.Chart.Values, rel.Config)
			assert.Equal(t, float64(1), merged["a"])
			nested := merged["nested"].(map[string]any)
			assert.Equal(t, float64(1), nested["x"])
			assert.Equal(t, float64(9), nested["y"])
		})
	}
}
