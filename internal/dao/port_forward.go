// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"context"
	"strings"

	"github.com/bl4ko/k9s/internal"
	"github.com/bl4ko/k9s/internal/render"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

var (
	_ Accessor = (*PortForward)(nil)
	_ Nuker    = (*PortForward)(nil)
)

type PortForward struct {
	NonResource
}

func (p *PortForward) Delete(_ context.Context, path string, _ *metav1.DeletionPropagation, _ Grace) error {
	p.getFactory().DeleteForwarder(path)

	return nil
}

func (p *PortForward) List(ctx context.Context, _ string) ([]runtime.Object, error) {
	path, _ := ctx.Value(internal.KeyPath).(string)

	ff := p.getFactory().Forwarders()
	oo := make([]runtime.Object, 0, len(ff))
	for k, f := range ff {
		if !strings.HasPrefix(k, path) {
			continue
		}
		oo = append(oo, render.ForwardRes{
			Forwarder: f,
		})
	}

	return oo, nil
}
