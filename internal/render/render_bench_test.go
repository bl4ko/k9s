// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render_test

import (
	"testing"

	"github.com/bl4ko/k9s/internal/model1"
	"github.com/bl4ko/k9s/internal/render"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

func BenchmarkUnstructuredRenderers(b *testing.B) {
	cases := []struct {
		name     string
		fixture  string
		renderer model1.Renderer
	}{
		{"ReplicaSet", "rs", &render.ReplicaSet{}},
		{"DaemonSet", "ds", &render.DaemonSet{}},
		{"StatefulSet", "sts", &render.StatefulSet{}},
		{"Job", "job", &render.Job{}},
		{"CronJob", "cj", &render.CronJob{}},
		{"Namespace", "ns", &render.Namespace{}},
		{"ConfigMap", "cm", &render.ConfigMap{}},
		{"Secret", "sec", &render.Secret{}},
		{"ServiceAccount", "sa", &render.ServiceAccount{}},
		{"PVC", "pvc", &render.PersistentVolumeClaim{}},
		{"PV", "pv", &render.PersistentVolume{}},
		{"StorageClass", "sc", &render.StorageClass{}},
		{"ClusterRole", "cr", &render.ClusterRole{}},
		{"ClusterRoleBinding", "crb", &render.ClusterRoleBinding{}},
		{"Role", "ro", &render.Role{}},
		{"RoleBinding", "rb", &render.RoleBinding{}},
		{"PDB", "pdb", &render.PodDisruptionBudget{}},
		{"NetworkPolicy", "np", &render.NetworkPolicy{}},
		{"Endpoints", "ep", &render.Endpoints{}},
		{"EndpointSlice", "eps", &render.EndpointSlice{}},
	}

	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			o := load(b, tc.fixture)
			var r model1.Row
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				if err := tc.renderer.Render(o, "", &r); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkGenericTableRender(b *testing.B) {
	tbl := &metav1.Table{
		ColumnDefinitions: []metav1.TableColumnDefinition{
			{Name: "Name", Type: "string"},
			{Name: "Type", Type: "string"},
			{Name: "Reason", Type: "string"},
			{Name: "Count", Type: "integer"},
			{Name: "Age", Type: "string"},
		},
		Rows: []metav1.TableRow{
			{
				Cells: []any{"my-event-1", "Normal", "Scheduled", int64(3), "5m"},
				Object: runtime.RawExtension{
					Raw: []byte(`{"metadata":{"namespace":"default","name":"my-event-1","creationTimestamp":"2026-01-01T00:00:00Z","labels":{"a":"1","b":"2"},"annotations":{"k":"v","long":"payload"},"managedFields":[{"manager":"kubelet","operation":"Update"}]}}`),
				},
			},
		},
	}

	var tr render.Table
	tr.SetTable("default", tbl)
	var r model1.Row

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if err := tr.Render(tbl.Rows[0], "default", &r); err != nil {
			b.Fatal(err)
		}
	}
}
