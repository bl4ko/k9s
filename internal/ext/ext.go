// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ext

import (
	"sync"

	"github.com/bl4ko/k9s/internal/client"
	"github.com/bl4ko/k9s/internal/dao"
	"github.com/bl4ko/k9s/internal/model"
	"github.com/bl4ko/k9s/internal/model1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type Resource struct {
	GVR      *client.GVR
	Virtual  bool
	Meta     *metav1.APIResource
	Aliases  []string
	NewDAO   func() dao.Accessor
	Renderer model1.Renderer
}

type Extension struct {
	Name         string
	RequiredCRDs []*client.GVR
	Resources    []Resource
}

var (
	mu       sync.RWMutex
	registry = make(map[string]Extension)
)

func Register(e Extension) {
	mu.Lock()
	registry[e.Name] = e
	mu.Unlock()

	spec := dao.ExtensionSpec{
		Name:         e.Name,
		RequiredCRDs: e.RequiredCRDs,
		VirtualMetas: make(map[*client.GVR]*metav1.APIResource),
		Aliases:      make(map[*client.GVR][]string),
		Accessors:    make(map[*client.GVR]func() dao.Accessor),
	}

	for _, r := range e.Resources {
		if r.GVR == nil {
			continue
		}
		if r.Virtual {
			client.RegisterReservedGVR(r.GVR)
		}
		if r.Meta != nil {
			spec.VirtualMetas[r.GVR] = r.Meta
		}
		if len(r.Aliases) > 0 {
			spec.Aliases[r.GVR] = r.Aliases
		}
		if r.NewDAO != nil {
			spec.Accessors[r.GVR] = r.NewDAO
		}
		if r.NewDAO != nil || r.Renderer != nil {
			var d dao.Accessor
			if r.NewDAO != nil {
				d = r.NewDAO()
			}
			model.RegisterResource(r.GVR, model.ResourceMeta{
				DAO:      d,
				Renderer: r.Renderer,
			})
		}
	}

	dao.RegisterExtension(spec)
}

func All() []Extension {
	mu.RLock()
	defer mu.RUnlock()

	out := make([]Extension, 0, len(registry))
	for _, e := range registry {
		out = append(out, e)
	}
	return out
}
