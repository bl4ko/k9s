// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package argocd

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

type ResourceRef struct {
	Group     string
	Kind      string
	Namespace string
	Name      string
}

type SyncOptions struct {
	Prune           bool
	DryRun          bool
	Force           bool
	Replace         bool
	ApplyOnly       bool
	ServerSideApply bool
	CreateNamespace bool
	Revision        string
	Revisions       []string
	Resources       []ResourceRef
}

type AutoSyncPolicy struct {
	Enabled  bool
	Prune    bool
	SelfHeal bool
}

type HelmParam struct {
	Name        string
	Value       string
	ForceString bool
}

type SourceSpec struct {
	Index           int
	IsMulti         bool
	RepoURL         string
	Chart           string
	Path            string
	Ref             string
	TargetRevision  string
	HelmParams      []HelmParam
	HasValuesObject bool
	ValuesYAML      string
	KustomizeImages []string
	NamePrefix      string
	NameSuffix      string
}

func (s SourceSpec) Label() string {
	var parts []string
	if s.IsMulti {
		parts = append(parts, fmt.Sprintf("[%d]", s.Index))
	}
	switch {
	case s.Chart != "":
		parts = append(parts, "chart:"+s.Chart)
	case s.Path != "":
		parts = append(parts, s.Path)
	case s.Ref != "":
		parts = append(parts, "$"+s.Ref)
	case s.RepoURL != "":
		parts = append(parts, s.RepoURL)
	}
	if s.TargetRevision != "" {
		parts = append(parts, "@"+s.TargetRevision)
	}
	return strings.Join(parts, " ")
}

type ManagedResourceObj struct {
	AppFQN          string
	Group           string
	Version         string
	Kind            string
	Namespace       string
	Name            string
	Status          string
	Health          string
	HealthMessage   string
	SyncWave        int64
	RequiresPruning bool
	Hook            bool
}

func (m ManagedResourceObj) GetObjectKind() schema.ObjectKind { return schema.EmptyObjectKind }
func (m ManagedResourceObj) DeepCopyObject() runtime.Object   { return m }

func (m ManagedResourceObj) ID() string {
	return strings.Join([]string{m.Group, m.Version, m.Kind, m.Namespace, m.Name}, "|")
}

func (m ManagedResourceObj) Ref() ResourceRef {
	return ResourceRef{
		Group:     m.Group,
		Kind:      m.Kind,
		Namespace: m.Namespace,
		Name:      m.Name,
	}
}

type HistoryEntryObj struct {
	AppFQN        string
	ID            int64
	DeployedAt    time.Time
	Revision      string
	Revisions     []string
	SourceSummary string
}

func (h HistoryEntryObj) GetObjectKind() schema.ObjectKind { return schema.EmptyObjectKind }
func (h HistoryEntryObj) DeepCopyObject() runtime.Object {
	cp := h
	cp.Revisions = append([]string(nil), h.Revisions...)
	return cp
}

func ParseSyncOptions(u *unstructured.Unstructured) SyncOptions {
	var opts SyncOptions
	if u == nil {
		return opts
	}
	if prune, found, _ := unstructured.NestedBool(u.Object, "spec", "syncPolicy", "automated", "prune"); found {
		opts.Prune = prune
	}
	rawOpts, _, _ := unstructured.NestedStringSlice(u.Object, "spec", "syncPolicy", "syncOptions")
	for _, opt := range rawOpts {
		switch opt {
		case "Replace=true":
			opts.Replace = true
		case "ServerSideApply=true":
			opts.ServerSideApply = true
		case "CreateNamespace=true":
			opts.CreateNamespace = true
		}
	}
	return opts
}

func ParseAutoSync(u *unstructured.Unstructured) AutoSyncPolicy {
	var p AutoSyncPolicy
	if u == nil {
		return p
	}
	auto, found, _ := unstructured.NestedMap(u.Object, "spec", "syncPolicy", "automated")
	if !found || auto == nil {
		return p
	}
	p.Enabled = true
	if v, ok := auto["prune"].(bool); ok {
		p.Prune = v
	}
	if v, ok := auto["selfHeal"].(bool); ok {
		p.SelfHeal = v
	}
	return p
}

func OwnerApplicationSet(u *unstructured.Unstructured) string {
	if u == nil {
		return ""
	}
	for _, ref := range u.GetOwnerReferences() {
		if ref.Kind == "ApplicationSet" {
			return ref.Name
		}
	}
	return ""
}

func ParseSources(u *unstructured.Unstructured) []SourceSpec {
	if u == nil {
		return nil
	}
	if rawSources, found, _ := unstructured.NestedSlice(u.Object, "spec", "sources"); found && len(rawSources) > 0 {
		out := make([]SourceSpec, 0, len(rawSources))
		for i, item := range rawSources {
			m, ok := item.(map[string]any)
			if !ok {
				continue
			}
			out = append(out, parseSourceMap(m, i, true))
		}
		return out
	}
	if src, found, _ := unstructured.NestedMap(u.Object, "spec", "source"); found && len(src) > 0 {
		return []SourceSpec{parseSourceMap(src, 0, false)}
	}
	return nil
}

func parseSourceMap(m map[string]any, idx int, multi bool) SourceSpec {
	s := SourceSpec{
		Index:          idx,
		IsMulti:        multi,
		RepoURL:        strField(m, "repoURL"),
		Chart:          strField(m, "chart"),
		Path:           strField(m, "path"),
		Ref:            strField(m, "ref"),
		TargetRevision: strField(m, "targetRevision"),
	}
	if helm, ok := m["helm"].(map[string]any); ok {
		if params, ok := helm["parameters"].([]any); ok {
			for _, raw := range params {
				pm, ok := raw.(map[string]any)
				if !ok {
					continue
				}
				fs, _ := pm["forceString"].(bool)
				s.HelmParams = append(s.HelmParams, HelmParam{
					Name:        strField(pm, "name"),
					Value:       strField(pm, "value"),
					ForceString: fs,
				})
			}
		}
		if vo, ok := helm["valuesObject"].(map[string]any); ok && len(vo) > 0 {
			s.HasValuesObject = true
			if b, err := yaml.Marshal(vo); err == nil {
				s.ValuesYAML = string(b)
			}
		} else if vals := strField(helm, "values"); vals != "" {
			s.ValuesYAML = vals
		}
	}
	if kust, ok := m["kustomize"].(map[string]any); ok {
		s.NamePrefix = strField(kust, "namePrefix")
		s.NameSuffix = strField(kust, "nameSuffix")
		if imgs, ok := kust["images"].([]any); ok {
			for _, img := range imgs {
				if str, ok := img.(string); ok && str != "" {
					s.KustomizeImages = append(s.KustomizeImages, str)
				}
			}
		}
	}
	return s
}

func ParseManagedResources(appFQN string, u *unstructured.Unstructured) []ManagedResourceObj {
	if u == nil {
		return nil
	}
	raw, found, _ := unstructured.NestedSlice(u.Object, "status", "resources")
	if !found || len(raw) == 0 {
		return nil
	}
	out := make([]ManagedResourceObj, 0, len(raw))
	for _, item := range raw {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		var health, healthMsg string
		if hm, ok := m["health"].(map[string]any); ok {
			health = strField(hm, "status")
			healthMsg = strField(hm, "message")
		}
		var wave int64
		switch w := m["syncWave"].(type) {
		case int64:
			wave = w
		case float64:
			wave = int64(w)
		case string:
			wave, _ = strconv.ParseInt(w, 10, 64)
		}
		prune, _ := m["requiresPruning"].(bool)
		hook, _ := m["hook"].(bool)
		out = append(out, ManagedResourceObj{
			AppFQN:          appFQN,
			Group:           strField(m, "group"),
			Version:         strField(m, "version"),
			Kind:            strField(m, "kind"),
			Namespace:       strField(m, "namespace"),
			Name:            strField(m, "name"),
			Status:          strField(m, "status"),
			Health:          health,
			HealthMessage:   healthMsg,
			SyncWave:        wave,
			RequiresPruning: prune,
			Hook:            hook,
		})
	}
	return out
}

func ParseHistory(appFQN string, u *unstructured.Unstructured) []HistoryEntryObj {
	if u == nil {
		return nil
	}
	raw, found, _ := unstructured.NestedSlice(u.Object, "status", "history")
	if !found || len(raw) == 0 {
		return nil
	}
	out := make([]HistoryEntryObj, 0, len(raw))
	for _, item := range raw {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		var id int64
		switch v := m["id"].(type) {
		case int64:
			id = v
		case float64:
			id = int64(v)
		}
		var deployed time.Time
		if ts := strField(m, "deployedAt"); ts != "" {
			deployed, _ = time.Parse(time.RFC3339, ts)
		}
		rev := strField(m, "revision")
		var revs []string
		if rawRevs, ok := m["revisions"].([]any); ok {
			for _, rr := range rawRevs {
				if s, ok := rr.(string); ok {
					revs = append(revs, s)
				}
			}
		}
		srcSummary := summarizeHistorySource(m)
		out = append(out, HistoryEntryObj{
			AppFQN:        appFQN,
			ID:            id,
			DeployedAt:    deployed,
			Revision:      rev,
			Revisions:     revs,
			SourceSummary: srcSummary,
		})
	}
	slices.SortFunc(out, func(a, b HistoryEntryObj) int {
		if a.ID > b.ID {
			return -1
		}
		if a.ID < b.ID {
			return 1
		}
		return 0
	})
	return out
}

func summarizeHistorySource(m map[string]any) string {
	if sources, ok := m["sources"].([]any); ok && len(sources) > 0 {
		first, _ := sources[0].(map[string]any)
		label := shortSourceLabel(first)
		if len(sources) > 1 {
			return fmt.Sprintf("%s (+%d)", label, len(sources)-1)
		}
		return label
	}
	if src, ok := m["source"].(map[string]any); ok {
		return shortSourceLabel(src)
	}
	return ""
}

func shortSourceLabel(m map[string]any) string {
	if m == nil {
		return ""
	}
	if c := strField(m, "chart"); c != "" {
		return c
	}
	if p := strField(m, "path"); p != "" {
		return p
	}
	if r := strField(m, "ref"); r != "" {
		return "$" + r
	}
	return strField(m, "repoURL")
}

func SummarizeRevision(u *unstructured.Unstructured) string {
	if u == nil {
		return ""
	}
	if revs, found, _ := unstructured.NestedStringSlice(u.Object, "status", "sync", "revisions"); found && len(revs) > 0 {
		first := shortRev(revs[0])
		if len(revs) > 1 {
			return fmt.Sprintf("%s (+%d)", first, len(revs)-1)
		}
		return first
	}
	if rev, found, _ := unstructured.NestedString(u.Object, "status", "sync", "revision"); found && rev != "" {
		return shortRev(rev)
	}
	if sources := ParseSources(u); len(sources) > 0 {
		first := shortRev(sources[0].TargetRevision)
		if len(sources) > 1 {
			return fmt.Sprintf("%s (+%d)", first, len(sources)-1)
		}
		return first
	}
	return ""
}

func shortRev(rev string) string {
	rev = strings.TrimSpace(rev)
	if len(rev) == 40 && isHex(rev) {
		return rev[:7]
	}
	return rev
}

func isHex(s string) bool {
	for i := range len(s) {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

func strField(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	v, _ := m[key].(string)
	return v
}

func ParseHelmParamsText(s string) []HelmParam {
	var out []HelmParam
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		forceStr := false
		if strings.HasSuffix(k, ":str") {
			k = strings.TrimSuffix(k, ":str")
			forceStr = true
		}
		out = append(out, HelmParam{
			Name:        k,
			Value:       strings.TrimSpace(v),
			ForceString: forceStr,
		})
	}
	return out
}

func FormatHelmParamsText(params []HelmParam) string {
	if len(params) == 0 {
		return ""
	}
	lines := make([]string, 0, len(params))
	for _, p := range params {
		k := p.Name
		if p.ForceString {
			k += ":str"
		}
		lines = append(lines, k+"="+p.Value)
	}
	return strings.Join(lines, "\n")
}

func ParseLinesList(s string) []string {
	var out []string
	for _, line := range strings.Split(s, "\n") {
		if t := strings.TrimSpace(line); t != "" {
			out = append(out, t)
		}
	}
	return out
}
