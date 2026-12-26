// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render_test

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/bl4ko/k9s/internal/model1"
	"github.com/bl4ko/k9s/internal/render"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func TestResourceRender(t *testing.T) {
	uu := map[string]struct {
		renderer interface {
			Render(any, string, *model1.Row) error
		}
		fixture string
		ns      string
		cols    int
		wantID  string
		fields  model1.Fields
		check   func(t *testing.T, r model1.Row)
	}{
		"clusterrole": {
			renderer: render.ClusterRole{},
			fixture:  "cr",
			ns:       "-",
			cols:     2,
			wantID:   "-/blee",
			fields:   model1.Fields{"blee"},
		},
		"clusterrolebinding": {
			renderer: render.ClusterRoleBinding{},
			fixture:  "crb",
			ns:       "-",
			cols:     5,
			wantID:   "-/blee",
			fields:   model1.Fields{"blee", "blee", "User", "fernand"},
		},
		"crd": {
			renderer: render.CustomResourceDefinition{},
			fixture:  "crd",
			cols:     2,
			wantID:   "-/adapters.config.istio.io",
			fields:   model1.Fields{"adapters", "config.istio.io"},
			check: func(t *testing.T, r model1.Row) {
				assert.Equal(
					t,
					"addonmanager.kubernetes.io/mode=Reconcile,app=mixer,istio=mixer-adapter,k8s-app=istio,package=adapter",
					r.Fields[6],
				)
			},
		},
		"cronjob": {
			renderer: render.CronJob{},
			fixture:  "cj",
			cols:     6,
			wantID:   "default/hello",
			fields:   model1.Fields{"default", "hello", "*/1 * * * *", "false", "0"},
		},
		"daemonset": {
			renderer: render.DaemonSet{},
			fixture:  "ds",
			cols:     9,
			wantID:   "kube-system/fluentd-gcp-v3.2.0",
			fields:   model1.Fields{"kube-system", "fluentd-gcp-v3.2.0", "2", "2", "2", "2", "2"},
		},
		"endpoints": {
			renderer: render.Endpoints{},
			fixture:  "ep",
			cols:     4,
			wantID:   "ns-1/blee",
			fields:   model1.Fields{"ns-1", "blee", "10.0.0.67:8080"},
		},
		"endpointslice": {
			renderer: render.EndpointSlice{},
			fixture:  "eps",
			cols:     4,
			wantID:   "blee/fred",
			fields:   model1.Fields{"blee", "fred", "IPv4", "4244", "172.20.0.2,172.20.0.3"},
		},
		"networkpolicy": {
			renderer: render.NetworkPolicy{},
			fixture:  "np",
			cols:     9,
			wantID:   "default/fred",
			fields:   model1.Fields{"default", "fred", "app=nginx", "ns:app=blee,po:app=fred", "TCP:6379", "172.17.0.0/16[172.17.1.0/24,172.17.3.0/24...]", "", "TCP:5978", "10.0.0.0/24"},
		},
		"pv": {
			renderer: render.PersistentVolume{},
			fixture:  "pv",
			ns:       "-",
			cols:     9,
			wantID:   "-/pvc-07aa4e2c-8726-11e9-a8e8-42010a80015b",
			fields:   model1.Fields{"pvc-07aa4e2c-8726-11e9-a8e8-42010a80015b", "1Gi", "RWO", "Delete", "Bound", "default/www-nginx-sts-1", "standard"},
		},
		"pv-terminating": {
			renderer: render.PersistentVolume{},
			fixture:  "pv_terminating",
			ns:       "-",
			cols:     9,
			wantID:   "-/pvc-a4d86f51-916c-476b-83af-b551c91a8ac0",
			fields:   model1.Fields{"pvc-a4d86f51-916c-476b-83af-b551c91a8ac0", "1Gi", "RWO", "Delete", "Terminating", "default/www-nginx-sts-2", "standard"},
		},
		"pvc": {
			renderer: render.PersistentVolumeClaim{},
			fixture:  "pvc",
			cols:     8,
			wantID:   "default/www-nginx-sts-0",
			fields:   model1.Fields{"default", "www-nginx-sts-0", "Bound", "pvc-fbabd470-8725-11e9-a8e8-42010a80015b", "1Gi", "RWO", "standard"},
		},
		"role": {
			renderer: render.Role{},
			fixture:  "ro",
			cols:     3,
			wantID:   "default/blee",
			fields:   model1.Fields{"default", "blee"},
		},
		"rolebinding": {
			renderer: render.RoleBinding{},
			fixture:  "rb",
			cols:     6,
			wantID:   "default/blee",
			fields:   model1.Fields{"default", "blee", "blee", "SvcAcct", "fernand"},
		},
		"serviceaccount": {
			renderer: render.ServiceAccount{},
			fixture:  "sa",
			cols:     4,
			wantID:   "default/blee",
			fields:   model1.Fields{"default", "blee", "2"},
		},
		"storageclass": {
			renderer: render.StorageClass{},
			fixture:  "sc",
			cols:     4,
			wantID:   "-/standard",
			fields:   model1.Fields{"standard (default)", "kubernetes.io/gce-pd", "Delete", "Immediate", "true"},
		},
		"statefulset": {
			renderer: render.StatefulSet{},
			fixture:  "sts",
			cols:     4,
			wantID:   "default/nginx-sts",
			fields:   model1.Fields{"default", "nginx-sts", "4/4", "app=nginx-sts", "nginx-sts", "nginx", "k8s.gcr.io/nginx-slim:0.8", "app=nginx-sts", ""},
		},
	}

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			r := model1.NewRow(u.cols)
			require.NoError(t, u.renderer.Render(load(t, u.fixture), u.ns, &r))
			assert.Equal(t, u.wantID, r.ID)
			assert.Equal(t, u.fields, r.Fields[:len(u.fields)])
			if u.check != nil {
				u.check(t, r)
			}
		})
	}
}

func load(t testing.TB, n string) *unstructured.Unstructured {
	raw, err := os.ReadFile(fmt.Sprintf("testdata/%s.json", n))
	require.NoError(t, err)

	var o unstructured.Unstructured
	err = json.Unmarshal(raw, &o)
	require.NoError(t, err)

	return &o
}
