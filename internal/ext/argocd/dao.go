// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package argocd

import (
	"context"
	"fmt"

	"github.com/bl4ko/k9s/internal"
	"github.com/bl4ko/k9s/internal/dao"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
)

type ApplicationDAO struct {
	dao.Resource
}

type ApplicationSetDAO struct {
	dao.Resource
}

type AppProjectDAO struct {
	dao.Resource
}

type ManagedResourceDAO struct {
	dao.NonResource
}

func (m *ManagedResourceDAO) List(ctx context.Context, _ string) ([]runtime.Object, error) {
	fqn, ok := ctx.Value(internal.KeyFQN).(string)
	if !ok || fqn == "" {
		return nil, fmt.Errorf("missing application FQN in context")
	}
	o, err := m.GetFactory().Get(AppGVR, fqn, true, nil)
	if err != nil {
		return nil, err
	}
	u, ok := o.(*unstructured.Unstructured)
	if !ok {
		return nil, fmt.Errorf("expected *unstructured.Unstructured, got %T", o)
	}
	items := ParseManagedResources(fqn, u)
	oo := make([]runtime.Object, 0, len(items))
	for _, it := range items {
		oo = append(oo, it)
	}
	return oo, nil
}

func (*ManagedResourceDAO) Get(_ context.Context, _ string) (runtime.Object, error) {
	return nil, fmt.Errorf("not supported")
}

type SyncHistoryDAO struct {
	dao.NonResource
}

func (h *SyncHistoryDAO) List(ctx context.Context, _ string) ([]runtime.Object, error) {
	fqn, ok := ctx.Value(internal.KeyFQN).(string)
	if !ok || fqn == "" {
		return nil, fmt.Errorf("missing application FQN in context")
	}
	o, err := h.GetFactory().Get(AppGVR, fqn, true, nil)
	if err != nil {
		return nil, err
	}
	u, ok := o.(*unstructured.Unstructured)
	if !ok {
		return nil, fmt.Errorf("expected *unstructured.Unstructured, got %T", o)
	}
	items := ParseHistory(fqn, u)
	oo := make([]runtime.Object, 0, len(items))
	for _, it := range items {
		oo = append(oo, it)
	}
	return oo, nil
}

func (*SyncHistoryDAO) Get(_ context.Context, _ string) (runtime.Object, error) {
	return nil, fmt.Errorf("not supported")
}
