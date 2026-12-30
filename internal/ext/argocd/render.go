// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package argocd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/bl4ko/k9s/internal/client"
	"github.com/bl4ko/k9s/internal/model1"
	"github.com/bl4ko/k9s/internal/render"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

var (
	appHeader = model1.Header{
		model1.HeaderColumn{Name: "NAMESPACE"},
		model1.HeaderColumn{Name: "NAME"},
		model1.HeaderColumn{Name: "SYNC"},
		model1.HeaderColumn{Name: "HEALTH"},
		model1.HeaderColumn{Name: "AUTO"},
		model1.HeaderColumn{Name: "REVISION"},
		model1.HeaderColumn{Name: "PROJECT"},
		model1.HeaderColumn{Name: "CONDITIONS"},
		model1.HeaderColumn{Name: "VALID", Attrs: model1.Attrs{Wide: true}},
		model1.HeaderColumn{Name: "AGE", Attrs: model1.Attrs{Time: true}},
	}

	managedResHeader = model1.Header{
		model1.HeaderColumn{Name: "KIND"},
		model1.HeaderColumn{Name: "NAMESPACE"},
		model1.HeaderColumn{Name: "NAME"},
		model1.HeaderColumn{Name: "SYNC"},
		model1.HeaderColumn{Name: "HEALTH"},
		model1.HeaderColumn{Name: "WAVE", Attrs: model1.Attrs{Align: tview.AlignRight}},
		model1.HeaderColumn{Name: "MESSAGE"},
		model1.HeaderColumn{Name: "VALID", Attrs: model1.Attrs{Wide: true}},
	}

	historyHeader = model1.Header{
		model1.HeaderColumn{Name: "ID", Attrs: model1.Attrs{Align: tview.AlignRight}},
		model1.HeaderColumn{Name: "REVISION"},
		model1.HeaderColumn{Name: "DEPLOYED", Attrs: model1.Attrs{Time: true}},
		model1.HeaderColumn{Name: "SOURCE"},
		model1.HeaderColumn{Name: "VALID", Attrs: model1.Attrs{Wide: true}},
	}

	appSetHeader = model1.Header{
		model1.HeaderColumn{Name: "NAMESPACE"},
		model1.HeaderColumn{Name: "NAME"},
		model1.HeaderColumn{Name: "STATUS"},
		model1.HeaderColumn{Name: "GENERATORS"},
		model1.HeaderColumn{Name: "APPS", Attrs: model1.Attrs{Align: tview.AlignRight}},
		model1.HeaderColumn{Name: "VALID", Attrs: model1.Attrs{Wide: true}},
		model1.HeaderColumn{Name: "AGE", Attrs: model1.Attrs{Time: true}},
	}

	appProjHeader = model1.Header{
		model1.HeaderColumn{Name: "NAMESPACE"},
		model1.HeaderColumn{Name: "NAME"},
		model1.HeaderColumn{Name: "DESCRIPTION"},
		model1.HeaderColumn{Name: "DESTINATIONS", Attrs: model1.Attrs{Align: tview.AlignRight}},
		model1.HeaderColumn{Name: "REPOS", Attrs: model1.Attrs{Align: tview.AlignRight}},
		model1.HeaderColumn{Name: "VALID", Attrs: model1.Attrs{Wide: true}},
		model1.HeaderColumn{Name: "AGE", Attrs: model1.Attrs{Time: true}},
	}
)

type ApplicationRenderer struct {
	render.Base
}

func (ApplicationRenderer) Header(_ string) model1.Header { return appHeader }

func (ApplicationRenderer) ColorerFunc() model1.ColorerFunc {
	return func(ns string, h model1.Header, re *model1.RowEvent) tcell.Color {
		syncStatus := fieldByName(h, re, "SYNC")
		healthStatus := fieldByName(h, re, "HEALTH")
		cond := fieldByName(h, re, "CONDITIONS")
		return statusColor(ns, h, re, syncStatus, healthStatus, cond)
	}
}

func (ApplicationRenderer) Render(o any, _ string, r *model1.Row) error {
	u, ok := o.(*unstructured.Unstructured)
	if !ok {
		return fmt.Errorf("expected *unstructured.Unstructured, got %T", o)
	}
	ns, name := u.GetNamespace(), u.GetName()
	syncStatus, _, _ := unstructured.NestedString(u.Object, "status", "sync", "status")
	healthStatus, _, _ := unstructured.NestedString(u.Object, "status", "health", "status")
	project, _, _ := unstructured.NestedString(u.Object, "spec", "project")
	auto := formatAutoSync(ParseAutoSync(u))
	rev := SummarizeRevision(u)
	conds := summarizeConditions(u)

	r.ID = client.FQN(ns, name)
	r.Fields = model1.Fields{
		ns,
		name,
		fallbackNA(syncStatus),
		fallbackNA(healthStatus),
		auto,
		fallbackNA(rev),
		fallbackNA(project),
		conds,
		render.AsStatus(diagnoseApp(syncStatus, healthStatus, conds)),
		render.ToAge(u.GetCreationTimestamp()),
	}
	return nil
}

func formatAutoSync(p AutoSyncPolicy) string {
	if !p.Enabled {
		return "Manual"
	}
	var flags []string
	if p.Prune {
		flags = append(flags, "P")
	}
	if p.SelfHeal {
		flags = append(flags, "H")
	}
	if len(flags) == 0 {
		return "Auto"
	}
	return "Auto(" + strings.Join(flags, ",") + ")"
}

func summarizeConditions(u *unstructured.Unstructured) string {
	conds, found, _ := unstructured.NestedSlice(u.Object, "status", "conditions")
	if !found || len(conds) == 0 {
		return ""
	}
	first, _ := conds[0].(map[string]any)
	t := strField(first, "type")
	if len(conds) > 1 {
		return fmt.Sprintf("%s (+%d)", t, len(conds)-1)
	}
	return t
}

func diagnoseApp(syncStatus, healthStatus, conds string) error {
	var issues []string
	if syncStatus != "" && syncStatus != "Synced" {
		issues = append(issues, syncStatus)
	}
	if healthStatus != "" && healthStatus != "Healthy" {
		issues = append(issues, healthStatus)
	}
	if conds != "" {
		issues = append(issues, conds)
	}
	if len(issues) == 0 {
		return nil
	}
	return fmt.Errorf("%s", strings.Join(issues, ", "))
}

type ManagedResourceRenderer struct {
	render.Base
}

func (ManagedResourceRenderer) Header(_ string) model1.Header { return managedResHeader }

func (ManagedResourceRenderer) ColorerFunc() model1.ColorerFunc {
	return func(ns string, h model1.Header, re *model1.RowEvent) tcell.Color {
		syncStatus := fieldByName(h, re, "SYNC")
		healthStatus := fieldByName(h, re, "HEALTH")
		return statusColor(ns, h, re, syncStatus, healthStatus, "")
	}
}

func (ManagedResourceRenderer) Render(o any, _ string, r *model1.Row) error {
	m, ok := o.(ManagedResourceObj)
	if !ok {
		return fmt.Errorf("expected ManagedResourceObj, got %T", o)
	}
	kind := m.Kind
	if m.Group != "" {
		kind = m.Group + "/" + m.Kind
	}
	sync := m.Status
	if m.RequiresPruning {
		sync += " (Prune)"
	}
	if m.Hook {
		sync += " (Hook)"
	}
	msg := strings.ReplaceAll(strings.TrimSpace(m.HealthMessage), "\n", " ")

	r.ID = m.ID()
	r.Fields = model1.Fields{
		kind,
		fallbackNA(m.Namespace),
		m.Name,
		fallbackNA(strings.TrimSpace(sync)),
		fallbackNA(m.Health),
		strconv.FormatInt(m.SyncWave, 10),
		msg,
		render.AsStatus(diagnoseApp(m.Status, m.Health, "")),
	}
	return nil
}

type SyncHistoryRenderer struct {
	render.Base
}

func (SyncHistoryRenderer) Header(_ string) model1.Header { return historyHeader }

func (SyncHistoryRenderer) ColorerFunc() model1.ColorerFunc { return model1.DefaultColorer }

func (SyncHistoryRenderer) Render(o any, _ string, r *model1.Row) error {
	h, ok := o.(HistoryEntryObj)
	if !ok {
		return fmt.Errorf("expected HistoryEntryObj, got %T", o)
	}
	rev := shortRev(h.Revision)
	if len(h.Revisions) > 0 {
		rev = shortRev(h.Revisions[0])
		if len(h.Revisions) > 1 {
			rev = fmt.Sprintf("%s (+%d)", rev, len(h.Revisions)-1)
		}
	}
	deployed := client.NA
	if !h.DeployedAt.IsZero() {
		deployed = render.ToAge(metav1.NewTime(h.DeployedAt))
	}

	r.ID = strconv.FormatInt(h.ID, 10)
	r.Fields = model1.Fields{
		strconv.FormatInt(h.ID, 10),
		fallbackNA(rev),
		deployed,
		fallbackNA(h.SourceSummary),
		"",
	}
	return nil
}

type ApplicationSetRenderer struct {
	render.Base
}

func (ApplicationSetRenderer) Header(_ string) model1.Header { return appSetHeader }

func (ApplicationSetRenderer) ColorerFunc() model1.ColorerFunc {
	return func(ns string, h model1.Header, re *model1.RowEvent) tcell.Color {
		if fieldByName(h, re, "VALID") != "" {
			return model1.ErrColor
		}
		return model1.DefaultColorer(ns, h, re)
	}
}

func (ApplicationSetRenderer) Render(o any, _ string, r *model1.Row) error {
	u, ok := o.(*unstructured.Unstructured)
	if !ok {
		return fmt.Errorf("expected *unstructured.Unstructured, got %T", o)
	}
	ns, name := u.GetNamespace(), u.GetName()
	gens, _, _ := unstructured.NestedSlice(u.Object, "spec", "generators")
	var genTypes []string
	for _, g := range gens {
		if gm, ok := g.(map[string]any); ok {
			for k := range gm {
				genTypes = append(genTypes, k)
			}
		}
	}
	resources, _, _ := unstructured.NestedSlice(u.Object, "status", "resources")
	status, diag := appSetStatus(u)

	r.ID = client.FQN(ns, name)
	r.Fields = model1.Fields{
		ns,
		name,
		status,
		fallbackNA(strings.Join(genTypes, ",")),
		strconv.Itoa(len(resources)),
		render.AsStatus(diag),
		render.ToAge(u.GetCreationTimestamp()),
	}
	return nil
}

func appSetStatus(u *unstructured.Unstructured) (string, error) {
	conds, _, _ := unstructured.NestedSlice(u.Object, "status", "conditions")
	for _, raw := range conds {
		cm, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if strField(cm, "type") == "ErrorOccurred" && strField(cm, "status") == "True" {
			msg := strField(cm, "message")
			return "Error", fmt.Errorf("%s", msg)
		}
	}
	for _, raw := range conds {
		cm, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if strField(cm, "type") == "ResourcesUpToDate" {
			if strField(cm, "status") == "True" {
				return "UpToDate", nil
			}
			return strField(cm, "reason"), fmt.Errorf("%s", strField(cm, "message"))
		}
	}
	return "Ready", nil
}

type AppProjectRenderer struct {
	render.Base
}

func (AppProjectRenderer) Header(_ string) model1.Header { return appProjHeader }

func (AppProjectRenderer) ColorerFunc() model1.ColorerFunc { return model1.DefaultColorer }

func (AppProjectRenderer) Render(o any, _ string, r *model1.Row) error {
	u, ok := o.(*unstructured.Unstructured)
	if !ok {
		return fmt.Errorf("expected *unstructured.Unstructured, got %T", o)
	}
	ns, name := u.GetNamespace(), u.GetName()
	desc, _, _ := unstructured.NestedString(u.Object, "spec", "description")
	dests, _, _ := unstructured.NestedSlice(u.Object, "spec", "destinations")
	repos, _, _ := unstructured.NestedStringSlice(u.Object, "spec", "sourceRepos")

	r.ID = client.FQN(ns, name)
	r.Fields = model1.Fields{
		ns,
		name,
		desc,
		strconv.Itoa(len(dests)),
		strconv.Itoa(len(repos)),
		"",
		render.ToAge(u.GetCreationTimestamp()),
	}
	return nil
}

func statusColor(ns string, h model1.Header, re *model1.RowEvent, syncStatus, healthStatus, conds string) tcell.Color {
	switch {
	case healthStatus == "Degraded" || healthStatus == "Missing" || strings.Contains(conds, "Error"):
		return model1.ErrColor
	case syncStatus == "OutOfSync" || strings.HasPrefix(syncStatus, "OutOfSync") ||
		healthStatus == "Progressing" || healthStatus == "Suspended" || syncStatus == "Unknown" || conds != "":
		return model1.PendingColor
	default:
		return model1.DefaultColorer(ns, h, re)
	}
}

func fieldByName(h model1.Header, re *model1.RowEvent, name string) string {
	idx, ok := h.IndexOf(name, true)
	if !ok || idx >= len(re.Row.Fields) {
		return ""
	}
	return strings.TrimSpace(re.Row.Fields[idx])
}

func fallbackNA(s string) string {
	if strings.TrimSpace(s) == "" {
		return client.NA
	}
	return s
}
