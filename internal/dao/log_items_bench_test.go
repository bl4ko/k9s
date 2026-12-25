// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao_test

import (
	"fmt"
	"testing"

	"github.com/bl4ko/k9s/internal/dao"
)

func BenchmarkLogItemsShift(b *testing.B) {
	const capLines = 2000
	items := dao.NewLogItems()
	for i := range capLines {
		items.Add(&dao.LogItem{
			Pod:       "api-0",
			Container: "app",
			Bytes:     fmt.Appendf(nil, "2026-12-25T09:00:00Z level=info msg=req-%d status=200", i),
		})
	}
	incoming := &dao.LogItem{
		Pod:       "api-0",
		Container: "app",
		Bytes:     []byte("2026-12-25T09:00:01Z level=error msg=timeout upstream=db"),
	}
	b.ReportAllocs()
	for b.Loop() {
		items.Shift(incoming)
	}
}

func BenchmarkLogItemsFilter(b *testing.B) {
	const capLines = 2000
	items := dao.NewLogItems()
	for i := range capLines {
		lvl := "info"
		if i%10 == 0 {
			lvl = "error"
		}
		items.Add(&dao.LogItem{
			Pod:       fmt.Sprintf("api-%d", i%4),
			Container: "app",
			Bytes:     fmt.Appendf(nil, "2026-12-25T09:00:00Z level=%s msg=request-%d latency=12ms", lvl, i),
		})
	}
	b.ReportAllocs()
	for b.Loop() {
		_, _, err := items.Filter(0, "level=error", true)
		if err != nil {
			b.Fatal(err)
		}
	}
}
