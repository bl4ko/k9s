// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package argocd

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/bl4ko/k9s/internal/client"
	"github.com/bl4ko/k9s/internal/dao"
	"go.yaml.in/yaml/v3"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"
)

const refreshAnnotation = "argocd.argoproj.io/refresh"

func BuildSyncPatch(opts SyncOptions, app *unstructured.Unstructured) ([]byte, error) {
	syncObj := map[string]any{
		"prune":  opts.Prune,
		"dryRun": opts.DryRun,
	}

	var syncOpts []string
	if app != nil {
		existing, _, _ := unstructured.NestedStringSlice(app.Object, "spec", "syncPolicy", "syncOptions")
		for _, o := range existing {
			if o == "Replace=true" || o == "ServerSideApply=true" || o == "CreateNamespace=true" {
				continue
			}
			syncOpts = append(syncOpts, o)
		}
	}
	if opts.Replace {
		syncOpts = append(syncOpts, "Replace=true")
	}
	if opts.ServerSideApply {
		syncOpts = append(syncOpts, "ServerSideApply=true")
	}
	if opts.CreateNamespace {
		syncOpts = append(syncOpts, "CreateNamespace=true")
	}
	if len(syncOpts) > 0 {
		syncObj["syncOptions"] = syncOpts
	}

	if opts.ApplyOnly {
		syncObj["syncStrategy"] = map[string]any{
			"apply": map[string]any{"force": opts.Force},
		}
	} else if opts.Force {
		syncObj["syncStrategy"] = map[string]any{
			"hook": map[string]any{"force": true},
		}
	}

	if len(opts.Revisions) > 0 {
		syncObj["revisions"] = opts.Revisions
	} else if rev := strings.TrimSpace(opts.Revision); rev != "" {
		syncObj["revision"] = rev
	}

	if len(opts.Resources) > 0 {
		resList := make([]map[string]any, 0, len(opts.Resources))
		for _, r := range opts.Resources {
			entry := map[string]any{
				"kind": r.Kind,
				"name": r.Name,
			}
			if r.Group != "" {
				entry["group"] = r.Group
			}
			if r.Namespace != "" {
				entry["namespace"] = r.Namespace
			}
			resList = append(resList, entry)
		}
		syncObj["resources"] = resList
	}

	patch := map[string]any{
		"operation": map[string]any{
			"initiatedBy": map[string]any{"username": "k9s"},
			"sync":        syncObj,
		},
	}
	return json.Marshal(patch)
}

func BuildRefreshPatch(hard bool) ([]byte, error) {
	mode := "normal"
	if hard {
		mode = "hard"
	}
	patch := map[string]any{
		"metadata": map[string]any{
			"annotations": map[string]any{
				refreshAnnotation: mode,
			},
		},
	}
	return json.Marshal(patch)
}

func BuildTerminatePatch() ([]byte, error) {
	return json.Marshal(map[string]any{"operation": nil})
}

func BuildAutoSyncPatch(policy AutoSyncPolicy) ([]byte, error) {
	var auto any
	if policy.Enabled {
		auto = map[string]any{
			"prune":    policy.Prune,
			"selfHeal": policy.SelfHeal,
		}
	}
	patch := map[string]any{
		"spec": map[string]any{
			"syncPolicy": map[string]any{
				"automated": auto,
			},
		},
	}
	return json.Marshal(patch)
}

func BuildRollbackPatch(entry HistoryEntryObj, app *unstructured.Unstructured) ([]byte, error) {
	opts := SyncOptions{
		Prune:     true,
		Revision:  entry.Revision,
		Revisions: entry.Revisions,
	}
	syncBytes, err := BuildSyncPatch(opts, app)
	if err != nil {
		return nil, err
	}
	var patch map[string]any
	if err := json.Unmarshal(syncBytes, &patch); err != nil {
		return nil, err
	}
	if ParseAutoSync(app).Enabled {
		patch["spec"] = map[string]any{
			"syncPolicy": map[string]any{
				"automated": nil,
			},
		}
	}
	return json.Marshal(patch)
}

func BuildSourceUpdatePatch(app *unstructured.Unstructured, src SourceSpec) ([]byte, error) {
	if app == nil {
		return nil, fmt.Errorf("application is nil")
	}
	if src.IsMulti {
		rawSources, found, _ := unstructured.NestedSlice(app.Object, "spec", "sources")
		if !found || src.Index < 0 || src.Index >= len(rawSources) {
			return nil, fmt.Errorf("source index %d out of range", src.Index)
		}
		sources := deepCopySlice(rawSources)
		entry, ok := sources[src.Index].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("source[%d] is not an object", src.Index)
		}
		applySourceUpdates(entry, src)
		sources[src.Index] = entry
		return json.Marshal(map[string]any{
			"spec": map[string]any{"sources": sources},
		})
	}

	rawSrc, _, _ := unstructured.NestedMap(app.Object, "spec", "source")
	entry := deepCopyMap(rawSrc)
	applySourceUpdates(entry, src)
	return json.Marshal(map[string]any{
		"spec": map[string]any{"source": entry},
	})
}

func applySourceUpdates(entry map[string]any, src SourceSpec) {
	if rev := strings.TrimSpace(src.TargetRevision); rev != "" {
		entry["targetRevision"] = rev
	}
	if len(src.HelmParams) > 0 {
		helm, _ := entry["helm"].(map[string]any)
		if helm == nil {
			helm = make(map[string]any)
		}
		params := make([]any, 0, len(src.HelmParams))
		for _, p := range src.HelmParams {
			pm := map[string]any{
				"name":  p.Name,
				"value": p.Value,
			}
			if p.ForceString {
				pm["forceString"] = true
			}
			params = append(params, pm)
		}
		helm["parameters"] = params
		entry["helm"] = helm
	} else if helm, ok := entry["helm"].(map[string]any); ok {
		delete(helm, "parameters")
		if len(helm) == 0 {
			entry["helm"] = nil
		}
	}

	kust, hasKust := entry["kustomize"].(map[string]any)
	wantKust := len(src.KustomizeImages) > 0 || src.NamePrefix != "" || src.NameSuffix != ""
	if wantKust {
		if kust == nil {
			kust = make(map[string]any)
		}
		if len(src.KustomizeImages) > 0 {
			imgs := make([]any, 0, len(src.KustomizeImages))
			for _, img := range src.KustomizeImages {
				imgs = append(imgs, img)
			}
			kust["images"] = imgs
		} else {
			delete(kust, "images")
		}
		if src.NamePrefix != "" {
			kust["namePrefix"] = src.NamePrefix
		} else {
			delete(kust, "namePrefix")
		}
		if src.NameSuffix != "" {
			kust["nameSuffix"] = src.NameSuffix
		} else {
			delete(kust, "nameSuffix")
		}
		entry["kustomize"] = kust
	} else if hasKust {
		delete(kust, "images")
		delete(kust, "namePrefix")
		delete(kust, "nameSuffix")
		if len(kust) == 0 {
			entry["kustomize"] = nil
		}
	}
}

func BuildValuesPatch(app *unstructured.Unstructured, sourceIdx int, isMulti bool, valuesYAML string) ([]byte, error) {
	if app == nil {
		return nil, fmt.Errorf("application is nil")
	}
	trimmed := strings.TrimSpace(valuesYAML)
	var parsed map[string]any
	if trimmed != "" {
		if err := yaml.Unmarshal([]byte(trimmed), &parsed); err != nil {
			return nil, fmt.Errorf("invalid YAML: %w", err)
		}
	}

	applyValues := func(entry map[string]any) {
		helm, _ := entry["helm"].(map[string]any)
		if len(parsed) == 0 {
			if helm != nil {
				delete(helm, "valuesObject")
				delete(helm, "values")
				if len(helm) == 0 {
					entry["helm"] = nil
				}
			}
			return
		}
		if helm == nil {
			helm = make(map[string]any)
		}
		delete(helm, "values")
		helm["valuesObject"] = parsed
		entry["helm"] = helm
	}

	if isMulti {
		rawSources, found, _ := unstructured.NestedSlice(app.Object, "spec", "sources")
		if !found || sourceIdx < 0 || sourceIdx >= len(rawSources) {
			return nil, fmt.Errorf("source index %d out of range", sourceIdx)
		}
		sources := deepCopySlice(rawSources)
		entry, ok := sources[sourceIdx].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("source[%d] is not an object", sourceIdx)
		}
		applyValues(entry)
		sources[sourceIdx] = entry
		return json.Marshal(map[string]any{
			"spec": map[string]any{"sources": sources},
		})
	}

	rawSrc, _, _ := unstructured.NestedMap(app.Object, "spec", "source")
	entry := deepCopyMap(rawSrc)
	applyValues(entry)
	return json.Marshal(map[string]any{
		"spec": map[string]any{"source": entry},
	})
}

func PatchApplication(ctx context.Context, f dao.Factory, fqn string, patch []byte) error {
	dial, err := f.Client().DynDial()
	if err != nil {
		return err
	}
	ns, name := client.Namespaced(fqn)
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
	}
	_, err = dial.Resource(AppGVR.GVR()).Namespace(ns).Patch(
		ctx,
		name,
		types.MergePatchType,
		patch,
		metav1.PatchOptions{},
	)
	return err
}

func FetchApplication(ctx context.Context, f dao.Factory, fqn string) (*unstructured.Unstructured, error) {
	dial, err := f.Client().DynDial()
	if err != nil {
		return nil, err
	}
	ns, name := client.Namespaced(fqn)
	return dial.Resource(AppGVR.GVR()).Namespace(ns).Get(ctx, name, metav1.GetOptions{})
}

func deepCopyMap(in map[string]any) map[string]any {
	if in == nil {
		return make(map[string]any)
	}
	b, err := json.Marshal(in)
	if err != nil {
		return make(map[string]any)
	}
	var out map[string]any
	_ = json.Unmarshal(b, &out)
	if out == nil {
		out = make(map[string]any)
	}
	return out
}

func deepCopySlice(in []any) []any {
	if in == nil {
		return nil
	}
	b, err := json.Marshal(in)
	if err != nil {
		return nil
	}
	var out []any
	_ = json.Unmarshal(b, &out)
	return out
}
