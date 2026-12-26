// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package model1_test

import (
	"testing"

	"github.com/bl4ko/k9s/internal/model1"
)

func BenchmarkTableDataClone(b *testing.B) {
	base := makeBenchTableData(1000)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = base.Clone()
	}
}

func BenchmarkTableDataUpdateUnchanged(b *testing.B) {
	base := makeBenchTableData(1000)
	rows := make(model1.Rows, 0, base.RowCount())
	base.RowsRange(func(_ int, re model1.RowEvent) bool {
		rows = append(rows, re.Row.Clone())
		return true
	})

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		base.Update(rows)
	}
}

func BenchmarkTableDataDiffEqual(b *testing.B) {
	t1 := makeBenchTableData(1000)
	t2 := t1.Clone()

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = t1.Diff(t2)
	}
}
