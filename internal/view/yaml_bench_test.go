// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"strings"
	"testing"

	"github.com/bl4ko/k9s/internal/config"
)

func makeBenchYAML(blocks int, withSearch bool) string {
	var b strings.Builder
	b.WriteString("apiVersion: apps/v1\nkind: Deployment\nmetadata:\n  name: web-frontend\n  namespace: production\n  labels:\n    app.kubernetes.io/name: web-frontend\n    app.kubernetes.io/part-of: platform\nspec:\n  replicas: 3\n  template:\n    spec:\n      containers:\n")
	for range blocks {
		b.WriteString("      - name: app\n")
		b.WriteString("        image: ghcr.io/example/web-frontend:v1.2.3\n")
		b.WriteString("        ports:\n")
		b.WriteString("        - containerPort: 8080\n")
		b.WriteString("          protocol: TCP\n")
		if withSearch {
			b.WriteString("        env:\n        - name: <<<\"search_0\">>>LOG_LEVEL<<<\"\">>>\n          value: info\n")
		} else {
			b.WriteString("        env:\n        - name: LOG_LEVEL\n          value: info\n")
		}
		b.WriteString("        resources:\n          limits:\n            cpu: 500m\n            memory: 256Mi\n")
	}
	return b.String()
}

func BenchmarkColorizeYAML(b *testing.B) {
	s := config.NewStyles()
	style := s.Views().Yaml

	b.Run("plain", func(b *testing.B) {
		raw := makeBenchYAML(25, false)
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			_ = colorizeYAML(style, raw)
		}
	})

	b.Run("with_search", func(b *testing.B) {
		raw := makeBenchYAML(25, true)
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			_ = colorizeYAML(style, raw)
		}
	})
}
