// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"sync"

	"github.com/bl4ko/k9s/internal/client"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const extCat = "ext"

type ExtensionSpec struct {
	Name         string
	RequiredCRDs []*client.GVR
	VirtualMetas map[*client.GVR]*metav1.APIResource
	Aliases      map[*client.GVR][]string
	Accessors    map[*client.GVR]func() Accessor
}

var (
	extMu        sync.RWMutex
	extensions   = make(map[string]ExtensionSpec)
	extAccessors = make(map[*client.GVR]func() Accessor)
)

func RegisterExtension(spec ExtensionSpec) {
	extMu.Lock()
	defer extMu.Unlock()

	extensions[spec.Name] = spec
	for gvr, fn := range spec.Accessors {
		extAccessors[gvr] = fn
	}
}

func extAccessorFor(gvr *client.GVR) (Accessor, bool) {
	extMu.RLock()
	fn, ok := extAccessors[gvr]
	extMu.RUnlock()
	if !ok || fn == nil {
		return nil, false
	}
	return fn(), true
}

func loadExtensions(m ResourceMetas) {
	extMu.RLock()
	defer extMu.RUnlock()

	for _, spec := range extensions {
		if !extensionActive(spec, m) {
			continue
		}
		for gvr, meta := range spec.VirtualMetas {
			cp := *meta
			cp.Categories = append(append([]string(nil), meta.Categories...), extCat)
			m[gvr] = &cp
		}
	}
}

func loadExtensionAliases(a *Alias) {
	extMu.RLock()
	defer extMu.RUnlock()

	for _, spec := range extensions {
		for gvr, names := range spec.Aliases {
			if _, err := MetaAccess.MetaFor(gvr); err != nil {
				continue
			}
			a.Define(gvr, names...)
		}
	}
}

func extensionActive(spec ExtensionSpec, m ResourceMetas) bool {
	if len(spec.RequiredCRDs) == 0 {
		return true
	}
	for _, gvr := range spec.RequiredCRDs {
		if _, ok := m[gvr]; ok {
			return true
		}
	}
	return false
}
