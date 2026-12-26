// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/bl4ko/k9s/internal"
	"github.com/bl4ko/k9s/internal/client"
	"github.com/bl4ko/k9s/internal/config/data"
	"github.com/bl4ko/k9s/internal/render/helm"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

var (
	_ Accessor  = (*HelmHistory)(nil)
	_ Nuker     = (*HelmHistory)(nil)
	_ Describer = (*HelmHistory)(nil)
	_ Valuer    = (*HelmHistory)(nil)
)

// HelmHistory represents a helm chart revision history.
type HelmHistory struct {
	NonResource
}

// List returns all revisions for the release in ctx.
func (h *HelmHistory) List(ctx context.Context, _ string) ([]runtime.Object, error) {
	path, ok := ctx.Value(internal.KeyFQN).(string)
	if !ok {
		return nil, fmt.Errorf("expecting FQN in context")
	}
	ns, n := client.Namespaced(path)
	rels, err := listHelmReleases(ctx, h.Client(), ns, n)
	if err != nil {
		return nil, err
	}

	oo := make([]runtime.Object, 0, len(rels))
	for _, r := range rels {
		oo = append(oo, helm.ReleaseRes{Release: r})
	}
	return oo, nil
}

// Get returns a specific revision of a release.
func (h *HelmHistory) Get(ctx context.Context, path string) (runtime.Object, error) {
	fqn, rev, found := strings.Cut(path, ":")
	if !found || rev == "" {
		return nil, fmt.Errorf("invalid path %q", path)
	}
	ns, n := client.Namespaced(fqn)
	ver, err := strconv.Atoi(rev)
	if err != nil {
		return nil, err
	}
	rel, err := getHelmRelease(ctx, h.Client(), ns, n, ver)
	if err != nil {
		return nil, err
	}
	return helm.ReleaseRes{Release: rel}, nil
}

// Describe returns the chart notes.
func (h *HelmHistory) Describe(path string) (string, error) {
	rel, err := h.Get(context.Background(), path)
	if err != nil {
		return "", err
	}
	resp, ok := rel.(helm.ReleaseRes)
	if !ok {
		return "", fmt.Errorf("expected helm.ReleaseRes, but got %T", rel)
	}
	if resp.Release.Info == nil {
		return "", nil
	}
	return resp.Release.Info.Notes, nil
}

// ToYAML returns the chart manifest.
func (h *HelmHistory) ToYAML(path string, _ bool) (string, error) {
	rel, err := h.Get(context.Background(), path)
	if err != nil {
		return "", err
	}
	resp, ok := rel.(helm.ReleaseRes)
	if !ok {
		return "", fmt.Errorf("expected helm.ReleaseRes, but got %T", rel)
	}
	return resp.Release.Manifest, nil
}

// GetValues returns the values for a release revision.
func (h *HelmHistory) GetValues(path string, allValues bool) ([]byte, error) {
	rel, err := h.Get(context.Background(), path)
	if err != nil {
		return nil, err
	}
	resp, ok := rel.(helm.ReleaseRes)
	if !ok {
		return nil, fmt.Errorf("expected helm.ReleaseRes, but got %T", rel)
	}

	var content any
	if allValues {
		if resp.Release.Chart != nil {
			content = resp.Release.Chart.Values
		}
	} else {
		content = resp.Release.Config
	}
	return data.WriteYAML(content)
}

func (h *HelmHistory) Rollback(ctx context.Context, path, rev string) error {
	ns, n := client.Namespaced(path)
	if _, err := strconv.Atoi(rev); err != nil {
		return fmt.Errorf("could not convert revision to a number: %w", err)
	}
	return runHelmCLI(ctx, h.Client().Config().Flags(), ns, "rollback", n, rev)
}

// Delete uninstalls a Helm release.
func (h *HelmHistory) Delete(ctx context.Context, path string, _ *metav1.DeletionPropagation, _ Grace) error {
	ns, n := client.Namespaced(path)
	return runHelmCLI(ctx, h.Client().Config().Flags(), ns, "uninstall", n)
}
