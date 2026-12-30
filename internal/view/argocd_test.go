// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"testing"

	"github.com/bl4ko/k9s/internal/config"
	"github.com/bl4ko/k9s/internal/ext/argocd"
	"github.com/bl4ko/k9s/internal/model1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestColorizeUnifiedDiff(t *testing.T) {
	styles := config.NewStyles()
	lines := []string{
		"===== apps/Deployment default/web ======",
		"--- /tmp/live",
		"+++ /tmp/target",
		"@@ -1,3 +1,3 @@",
		"-  replicas: 1",
		"+  replicas: 2",
		"   image: nginx:1.27",
	}

	matches := diffMatches("replicas", lines)
	require.Len(t, matches, 2)

	formatted, sections := colorizeUnifiedDiff(styles, lines, matches)
	require.Equal(t, []string{"sec_0"}, sections)
	assert.Contains(t, formatted, `["sec_0"]`)
	assert.Contains(t, formatted, `["search_0"]`)
	assert.Contains(t, formatted, `["search_1"]`)
	// Never emit underline tags that bleed in rivo/tview.
	assert.NotContains(t, formatted, "::bu]")
}

func TestDiffMatchesInvalidRegexFallsBackToLiteral(t *testing.T) {
	lines := []string{"value: [unclosed", "other: ok"}
	matches := diffMatches("[unclosed", lines)
	require.Len(t, matches, 1)
	assert.Equal(t, 0, matches[0].Index)
}

func TestParseManagedRowID(t *testing.T) {
	m, ok := parseManagedRowID("apps|v1|Deployment|prod|api")
	require.True(t, ok)
	assert.Equal(t, "apps", m.Group)
	assert.Equal(t, "v1", m.Version)
	assert.Equal(t, "Deployment", m.Kind)
	assert.Equal(t, "prod", m.Namespace)
	assert.Equal(t, "api", m.Name)

	_, ok = parseManagedRowID("malformed")
	assert.False(t, ok)
}

func TestArgoApplicationDecorateData(t *testing.T) {
	argocd.Register()
	app := NewArgoApplication(argocd.AppGVR).(*ArgoApplication)
	data := model1.NewTableDataWithRows(
		argocd.AppGVR,
		argocd.ApplicationRenderer{}.Header(""),
		model1.NewRowEventsWithEvts(
			model1.RowEvent{Kind: model1.EventAdd, Row: model1.Row{ID: "argocd/a", Fields: model1.Fields{"argocd", "a", "Synced", "Healthy", "Auto", "1.0", "default", "", "", "1d"}}},
			model1.RowEvent{Kind: model1.EventAdd, Row: model1.Row{ID: "argocd/b", Fields: model1.Fields{"argocd", "b", "OutOfSync", "Degraded", "Auto", "1.0", "default", "SyncError", "err", "1d"}}},
			model1.RowEvent{Kind: model1.EventAdd, Row: model1.Row{ID: "argocd/c", Fields: model1.Fields{"argocd", "c", "OutOfSync", "Progressing", "Manual", "1.0", "infra", "", "err", "1d"}}},
		),
	)

	app.decorateData(data)
	assert.Equal(t, 3, data.RowCount())

	app.projectName = "infra"
	app.problemsOnly = true
	app.decorateData(data)
	assert.Equal(t, 1, data.RowCount())
}

func TestConfigArgoCDContextResolution(t *testing.T) {
	cfg := config.NewConfig(nil)
	cfg.K9s.ArgoCDContexts = map[string]string{
		"cg-fr-prod": "gitops.dev.cyber-grid.com",
	}
	assert.Equal(t, "", cfg.ArgoCDContext())
}
