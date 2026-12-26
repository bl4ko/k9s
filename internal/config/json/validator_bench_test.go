// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package json_test

import (
	"testing"

	"github.com/bl4ko/k9s/internal/config/json"
)

var benchK9sYAML = []byte(`k9s:
  refreshRate: 2
  ui:
    enableMouse: false
    headless: false
`)

func BenchmarkNewValidator(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		_ = json.NewValidator()
	}
}

func BenchmarkValidatorSingleSchemaCold(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		v := json.NewValidator()
		if err := v.Validate(json.K9sSchema, benchK9sYAML); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkValidatorWarm(b *testing.B) {
	v := json.NewValidator()
	if err := v.Validate(json.K9sSchema, benchK9sYAML); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if err := v.Validate(json.K9sSchema, benchK9sYAML); err != nil {
			b.Fatal(err)
		}
	}
}
