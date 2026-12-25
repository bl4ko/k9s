// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package model1_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/bl4ko/k9s/internal/client"
	"github.com/bl4ko/k9s/internal/model1"
)

func makeBenchTableData(n int) *model1.TableData {
	h := model1.Header{
		{Name: "NAMESPACE"},
		{Name: "NAME"},
		{Name: "READY"},
		{Name: "STATUS"},
		{Name: "RESTARTS", Attrs: model1.Attrs{MX: true}},
		{Name: "CPU", Attrs: model1.Attrs{MX: true}},
		{Name: "MEM", Attrs: model1.Attrs{Capacity: true}},
		{Name: "AGE", Attrs: model1.Attrs{Time: true}},
	}
	re := model1.NewRowEvents(n)
	now := time.Now()
	statuses := []string{"Running", "Pending", "CrashLoopBackOff", "Completed"}
	for i := range n {
		ns := fmt.Sprintf("ns-%02d", i%20)
		name := fmt.Sprintf("workload-pod-%04d", i)
		row := model1.Row{
			ID:  ns + "/" + name,
			Age: now.Add(-time.Duration(i*37) * time.Second),
			Fields: model1.Fields{
				ns,
				name,
				"1/1",
				statuses[i%len(statuses)],
				fmt.Sprintf("%d", i%15),
				fmt.Sprintf("%d", (i*17)%2000),
				fmt.Sprintf("%dMi", 64+(i*13)%4096),
				fmt.Sprintf("%dm%ds", i%60, (i*7)%60),
			},
		}
		re.Add(&model1.RowEvent{Kind: model1.EventAdd, Row: row})
	}
	return model1.NewTableDataFull(client.PodGVR, client.NamespaceAll, h, re)
}

func BenchmarkTableSort(b *testing.B) {
	base := makeBenchTableData(1000)
	cases := []struct {
		name string
		col  model1.SortColumn
	}{
		{"name", model1.SortColumn{Name: "NAME", ASC: true}},
		{"mem_capacity", model1.SortColumn{Name: "MEM", ASC: false}},
		{"duration", model1.SortColumn{Name: "AGE", ASC: true}},
		{"numeric", model1.SortColumn{Name: "CPU", ASC: false}},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				td := base.Clone()
				td.Sort(tc.col)
			}
		})
	}
}

func BenchmarkTableFilterRegex(b *testing.B) {
	base := makeBenchTableData(1000)
	opts := model1.FilterOpts{Filter: "workload-pod-0[12]"}
	b.ReportAllocs()
	for b.Loop() {
		_ = base.Filter(opts)
	}
}
