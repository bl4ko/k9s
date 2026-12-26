// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"context"

	"github.com/bl4ko/k9s/internal/client"
	"github.com/bl4ko/k9s/internal/config/data"
	"github.com/bl4ko/k9s/internal/render/helm"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

var (
	_ Accessor  = (*HelmChart)(nil)
	_ Nuker     = (*HelmChart)(nil)
	_ Describer = (*HelmChart)(nil)
	_ Valuer    = (*HelmChart)(nil)
)

// HelmChart represents a helm chart.
type HelmChart struct {
	NonResource
}

// List returns the latest revision of each release in ns.
func (h *HelmChart) List(ctx context.Context, ns string) ([]runtime.Object, error) {
	rels, err := listHelmReleases(ctx, h.Client(), ns, "")
	if err != nil {
		return nil, err
	}

	latest := make(map[string]*helm.Release, len(rels))
	order := make([]string, 0, len(rels))
	for _, r := range rels {
		key := client.FQN(r.Namespace, r.Name)
		if prev, ok := latest[key]; !ok {
			order = append(order, key)
			latest[key] = r
		} else if r.Version >= prev.Version {
			latest[key] = r
		}
	}

	oo := make([]runtime.Object, 0, len(order))
	for _, key := range order {
		oo = append(oo, helm.ReleaseRes{Release: latest[key]})
	}
	return oo, nil
}

// Get returns a resource.
func (h *HelmChart) Get(ctx context.Context, path string) (runtime.Object, error) {
	ns, n := client.Namespaced(path)
	rel, err := getHelmRelease(ctx, h.Client(), ns, n, 0)
	if err != nil {
		return nil, err
	}
	return helm.ReleaseRes{Release: rel}, nil
}

// GetValues returns values for a release.
func (h *HelmChart) GetValues(path string, allValues bool) ([]byte, error) {
	ns, n := client.Namespaced(path)
	rel, err := getHelmRelease(context.Background(), h.Client(), ns, n, 0)
	if err != nil {
		return nil, err
	}
	var vals map[string]any
	if allValues {
		var defaults map[string]any
		if rel.Chart != nil {
			defaults = rel.Chart.Values
		}
		vals = coalesceHelmValues(defaults, rel.Config)
	} else {
		vals = rel.Config
	}
	return data.WriteYAML(vals)
}

// Describe returns the chart notes.
func (h *HelmChart) Describe(path string) (string, error) {
	ns, n := client.Namespaced(path)
	rel, err := getHelmRelease(context.Background(), h.Client(), ns, n, 0)
	if err != nil {
		return "", err
	}
	if rel.Info == nil {
		return "", nil
	}
	return rel.Info.Notes, nil
}

// ToYAML returns the chart manifest.
func (h *HelmChart) ToYAML(path string, _ bool) (string, error) {
	ns, n := client.Namespaced(path)
	rel, err := getHelmRelease(context.Background(), h.Client(), ns, n, 0)
	if err != nil {
		return "", err
	}
	return rel.Manifest, nil
}

// Delete uninstalls a HelmChart.
func (h *HelmChart) Delete(ctx context.Context, path string, _ *metav1.DeletionPropagation, _ Grace) error {
	return h.Uninstall(path, false)
}

// Uninstall uninstalls a HelmChart via the helm CLI.
func (h *HelmChart) Uninstall(path string, keepHist bool) error {
	ns, n := client.Namespaced(path)
	args := []string{"uninstall", n}
	if keepHist {
		args = append(args, "--keep-history")
	}
	return runHelmCLI(context.Background(), h.Client().Config().Flags(), ns, args...)
}
