// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package argocd

import (
	"encoding/json"
	"testing"

	"github.com/bl4ko/k9s/internal/model1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func sampleMultiSourceApp() *unstructured.Unstructured {
	return &unstructured.Unstructured{
		Object: map[string]any{
			"apiVersion": "argoproj.io/v1alpha1",
			"kind":       "Application",
			"metadata": map[string]any{
				"name":      "alloy",
				"namespace": "argocd",
				"ownerReferences": []any{
					map[string]any{
						"kind": "ApplicationSet",
						"name": "observability-apps",
					},
				},
			},
			"spec": map[string]any{
				"project": "default",
				"sources": []any{
					map[string]any{
						"chart":          "alloy",
						"repoURL":        "https://grafana.github.io/helm-charts",
						"targetRevision": "1.16.1",
						"helm": map[string]any{
							"releaseName": "alloy",
							"parameters": []any{
								map[string]any{"name": "replicas", "value": "2"},
								map[string]any{"name": "tag", "value": "123", "forceString": true},
							},
							"valuesObject": map[string]any{
								"alloy": map[string]any{"stabilityLevel": "generally-available"},
							},
						},
					},
					map[string]any{
						"path":           "observability/manifests/alloy",
						"ref":            "root",
						"repoURL":        "https://github.com/bl4ko/gitops-home",
						"targetRevision": "HEAD",
					},
				},
				"syncPolicy": map[string]any{
					"automated": map[string]any{
						"prune":    true,
						"selfHeal": true,
					},
					"syncOptions": []any{
						"CreateNamespace=true",
						"ServerSideApply=true",
						"PrunePropagationPolicy=foreground",
					},
				},
			},
			"status": map[string]any{
				"sync": map[string]any{
					"status":    "OutOfSync",
					"revisions": []any{"1.16.1", "abcdef1234567890abcdef1234567890abcdef12"},
				},
				"health": map[string]any{
					"status": "Healthy",
				},
				"resources": []any{
					map[string]any{
						"group":     "apps",
						"version":   "v1",
						"kind":      "DaemonSet",
						"namespace": "alloy",
						"name":      "alloy",
						"status":    "OutOfSync",
						"syncWave":  int64(1),
						"health":    map[string]any{"status": "Degraded", "message": "1 pod failing"},
					},
				},
				"history": []any{
					map[string]any{
						"id":         int64(1),
						"deployedAt": "2026-12-01T10:00:00Z",
						"revisions":  []any{"1.15.0", "1111111111111111111111111111111111111111"},
						"sources": []any{
							map[string]any{"chart": "alloy"},
							map[string]any{"path": "observability/manifests/alloy"},
						},
					},
					map[string]any{
						"id":         int64(2),
						"deployedAt": "2026-12-10T10:00:00Z",
						"revisions":  []any{"1.16.1", "2222222222222222222222222222222222222222"},
						"sources": []any{
							map[string]any{"chart": "alloy"},
							map[string]any{"path": "observability/manifests/alloy"},
						},
					},
				},
			},
		},
	}
}

func TestParsingHelpers(t *testing.T) {
	app := sampleMultiSourceApp()

	opts := ParseSyncOptions(app)
	assert.True(t, opts.Prune)
	assert.True(t, opts.ServerSideApply)
	assert.True(t, opts.CreateNamespace)
	assert.False(t, opts.Replace)

	auto := ParseAutoSync(app)
	assert.True(t, auto.Enabled)
	assert.True(t, auto.Prune)
	assert.True(t, auto.SelfHeal)

	assert.Equal(t, "observability-apps", OwnerApplicationSet(app))
	assert.Equal(t, "1.16.1 (+1)", SummarizeRevision(app))

	sources := ParseSources(app)
	require.Len(t, sources, 2)
	assert.True(t, sources[0].IsMulti)
	assert.Equal(t, "alloy", sources[0].Chart)
	assert.Equal(t, "[0] chart:alloy @1.16.1", sources[0].Label())
	assert.Len(t, sources[0].HelmParams, 2)
	assert.True(t, sources[0].HasValuesObject)
	assert.Contains(t, sources[0].ValuesYAML, "stabilityLevel")
	assert.Equal(t, "[1] observability/manifests/alloy @HEAD", sources[1].Label())

	resources := ParseManagedResources("argocd/alloy", app)
	require.Len(t, resources, 1)
	assert.Equal(t, "apps|v1|DaemonSet|alloy|alloy", resources[0].ID())
	assert.Equal(t, int64(1), resources[0].SyncWave)
	assert.Equal(t, "Degraded", resources[0].Health)

	hist := ParseHistory("argocd/alloy", app)
	require.Len(t, hist, 2)
	assert.Equal(t, int64(2), hist[0].ID)
	assert.Equal(t, int64(1), hist[1].ID)
	assert.Equal(t, "alloy (+1)", hist[0].SourceSummary)
}

func TestHelmParamsRoundTrip(t *testing.T) {
	in := "replicas=3\n# comment\ntag:str=00123\ninvalidline\n"
	params := ParseHelmParamsText(in)
	require.Len(t, params, 2)
	assert.Equal(t, HelmParam{Name: "replicas", Value: "3"}, params[0])
	assert.Equal(t, HelmParam{Name: "tag", Value: "00123", ForceString: true}, params[1])
	assert.Equal(t, "replicas=3\ntag:str=00123", FormatHelmParamsText(params))
}

func TestBuildSyncPatch(t *testing.T) {
	app := sampleMultiSourceApp()
	opts := SyncOptions{
		Prune:           true,
		DryRun:          true,
		Force:           true,
		Replace:         true,
		ApplyOnly:       true,
		ServerSideApply: false,
		CreateNamespace: true,
		Revision:        "v2.0.0",
		Resources: []ResourceRef{
			{Group: "apps", Kind: "DaemonSet", Namespace: "alloy", Name: "alloy"},
		},
	}

	b, err := BuildSyncPatch(opts, app)
	require.NoError(t, err)

	var m map[string]any
	require.NoError(t, json.Unmarshal(b, &m))
	op := m["operation"].(map[string]any)
	syncObj := op["sync"].(map[string]any)

	assert.Equal(t, true, syncObj["prune"])
	assert.Equal(t, true, syncObj["dryRun"])
	assert.Equal(t, "v2.0.0", syncObj["revision"])

	syncOpts := syncObj["syncOptions"].([]any)
	assert.Contains(t, syncOpts, "PrunePropagationPolicy=foreground")
	assert.Contains(t, syncOpts, "Replace=true")
	assert.Contains(t, syncOpts, "CreateNamespace=true")
	assert.NotContains(t, syncOpts, "ServerSideApply=true")

	strategy := syncObj["syncStrategy"].(map[string]any)
	apply := strategy["apply"].(map[string]any)
	assert.Equal(t, true, apply["force"])

	resList := syncObj["resources"].([]any)
	require.Len(t, resList, 1)
	res0 := resList[0].(map[string]any)
	assert.Equal(t, "DaemonSet", res0["kind"])
	assert.Equal(t, "alloy", res0["name"])
}

func TestBuildRefreshTerminateAutoSyncRollbackPatches(t *testing.T) {
	b, err := BuildRefreshPatch(true)
	require.NoError(t, err)
	assert.Contains(t, string(b), `"argocd.argoproj.io/refresh":"hard"`)

	b, err = BuildRefreshPatch(false)
	require.NoError(t, err)
	assert.Contains(t, string(b), `"argocd.argoproj.io/refresh":"normal"`)

	b, err = BuildTerminatePatch()
	require.NoError(t, err)
	assert.Equal(t, `{"operation":null}`, string(b))

	b, err = BuildAutoSyncPatch(AutoSyncPolicy{Enabled: false})
	require.NoError(t, err)
	assert.Contains(t, string(b), `"automated":null`)

	b, err = BuildAutoSyncPatch(AutoSyncPolicy{Enabled: true, Prune: true, SelfHeal: false})
	require.NoError(t, err)
	assert.Contains(t, string(b), `"prune":true`)
	assert.Contains(t, string(b), `"selfHeal":false`)

	app := sampleMultiSourceApp()
	hist := ParseHistory("argocd/alloy", app)
	b, err = BuildRollbackPatch(hist[1], app)
	require.NoError(t, err)
	var m map[string]any
	require.NoError(t, json.Unmarshal(b, &m))
	opSync := m["operation"].(map[string]any)["sync"].(map[string]any)
	assert.Equal(t, []any{"1.15.0", "1111111111111111111111111111111111111111"}, opSync["revisions"])
	specAuto := m["spec"].(map[string]any)["syncPolicy"].(map[string]any)["automated"]
	assert.Nil(t, specAuto)
}

func TestBuildSourceUpdateAndValuesPatchMultiSource(t *testing.T) {
	app := sampleMultiSourceApp()
	sources := ParseSources(app)
	updated := sources[0]
	updated.TargetRevision = "1.17.0"
	updated.HelmParams = []HelmParam{{Name: "replicas", Value: "4"}}

	b, err := BuildSourceUpdatePatch(app, updated)
	require.NoError(t, err)

	var m map[string]any
	require.NoError(t, json.Unmarshal(b, &m))
	patchedSources := m["spec"].(map[string]any)["sources"].([]any)
	require.Len(t, patchedSources, 2)
	s0 := patchedSources[0].(map[string]any)
	s1 := patchedSources[1].(map[string]any)
	assert.Equal(t, "1.17.0", s0["targetRevision"])
	assert.Equal(t, "observability/manifests/alloy", s1["path"])

	vb, err := BuildValuesPatch(app, 0, true, "replicaCount: 5\n")
	require.NoError(t, err)
	var vm map[string]any
	require.NoError(t, json.Unmarshal(vb, &vm))
	vs := vm["spec"].(map[string]any)["sources"].([]any)
	require.Len(t, vs, 2)
	vo := vs[0].(map[string]any)["helm"].(map[string]any)["valuesObject"].(map[string]any)
	assert.Equal(t, float64(5), vo["replicaCount"])

	_, err = BuildValuesPatch(app, 0, true, ":\n\tbad: [yaml")
	assert.Error(t, err)
}

func TestRenderers(t *testing.T) {
	app := sampleMultiSourceApp()
	var row model1.Row
	require.NoError(t, ApplicationRenderer{}.Render(app, "argocd", &row))
	assert.Equal(t, "argocd/alloy", row.ID)
	assert.Equal(t, "OutOfSync", row.Fields[2])
	assert.Equal(t, "Healthy", row.Fields[3])
	assert.Equal(t, "Auto(P,H)", row.Fields[4])
	assert.Equal(t, "1.16.1 (+1)", row.Fields[5])
	assert.NotEmpty(t, row.Fields[8])

	res := ParseManagedResources("argocd/alloy", app)[0]
	var rrow model1.Row
	require.NoError(t, ManagedResourceRenderer{}.Render(res, "argocd", &rrow))
	assert.Equal(t, "apps/DaemonSet", rrow.Fields[0])
	assert.Equal(t, "OutOfSync", rrow.Fields[3])
	assert.Equal(t, "Degraded", rrow.Fields[4])
	assert.Equal(t, "1", rrow.Fields[5])

	hist := ParseHistory("argocd/alloy", app)[0]
	var hrow model1.Row
	require.NoError(t, SyncHistoryRenderer{}.Render(hist, "argocd", &hrow))
	assert.Equal(t, "2", hrow.ID)
	assert.Equal(t, "1.16.1 (+1)", hrow.Fields[1])
}

func TestDiffArgsAndResourceFilter(t *testing.T) {
	coreArgs := BuildDiffArgs(DiffOpts{
		AppName:      "alloy",
		AppNamespace: "argocd",
		KubeContext:  "prod-bezigrad",
		HardRefresh:  true,
	})
	assert.Equal(t, []string{
		"app", "diff", "alloy", "--diff-exit-code", "1",
		"--hard-refresh", "--core", "--kube-context", "prod-bezigrad",
	}, coreArgs)

	srvArgs := BuildDiffArgs(DiffOpts{
		AppName:       "alloy",
		AppNamespace:  "argocd",
		ArgoCDContext: "gitops.dev.cyber-grid.com",
	})
	assert.Equal(t, []string{
		"app", "diff", "alloy", "--diff-exit-code", "1",
		"--app-namespace", "argocd", "--argocd-context", "gitops.dev.cyber-grid.com",
	}, srvArgs)

	sampleDiff := `===== apps/Deployment app/web ======
--- /tmp/live
+++ /tmp/target
@@ -1,3 +1,3 @@
-  replicas: 1
+  replicas: 2
===== /ConfigMap app/cfg ======
--- /tmp/live2
+++ /tmp/target2
-  foo: bar
+  foo: baz`

	filtered := FilterDiffForResource(sampleDiff, ResourceRef{
		Group:     "",
		Kind:      "ConfigMap",
		Namespace: "app",
		Name:      "cfg",
	})
	assert.Contains(t, filtered, "ConfigMap app/cfg")
	assert.Contains(t, filtered, "+  foo: baz")
	assert.NotContains(t, filtered, "replicas: 2")
}
