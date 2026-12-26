// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/bl4ko/k9s/internal/model1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

var defaultEPsHeader = model1.Header{
	model1.HeaderColumn{Name: colNamespace},
	model1.HeaderColumn{Name: colName},
	model1.HeaderColumn{Name: "ADDRESSTYPE"},
	model1.HeaderColumn{Name: colPorts},
	model1.HeaderColumn{Name: "ENDPOINTS"},
	model1.HeaderColumn{Name: colAge, Attrs: model1.Attrs{Time: true}},
}

// EndpointSlice renders a K8s EndpointSlice to screen.
type EndpointSlice struct {
	Base
}

// Header returns a header row.
func (e EndpointSlice) Header(_ string) model1.Header {
	return e.doHeader(defaultEPsHeader)
}

// Render renders a K8s resource to screen.
func (e EndpointSlice) Render(o any, ns string, row *model1.Row) error {
	if err := e.defaultRow(o, ns, row); err != nil {
		return err
	}
	if e.specs.isEmpty() {
		return nil
	}
	cols, err := e.specs.realize(o.(*unstructured.Unstructured), defaultEPsHeader, row)
	cols.hydrateRow(row)

	return err
}

func (e EndpointSlice) defaultRow(o any, _ string, r *model1.Row) error {
	raw, ok := o.(*unstructured.Unstructured)
	if !ok {
		return fmt.Errorf("expected Unstructured, but got %T", o)
	}

	ns, name := raw.GetNamespace(), raw.GetName()
	ts := raw.GetCreationTimestamp()

	r.ID = metaFQN(ns, name)
	r.Fields = model1.Fields{
		ns,
		name,
		strField(raw.Object, "addressType"),
		toPortsAny(sliceField(raw.Object, "ports")),
		toEPssAny(sliceField(raw.Object, "endpoints")),
		ToAge(ts),
	}
	stashAge(r, ts)

	return nil
}

// ----------------------------------------------------------------------------
// Helpers...

func toEPssAny(ee []any) string {
	if len(ee) == 0 {
		return UnsetValue
	}

	aa := make([]string, 0, len(ee))
	for _, item := range ee {
		em, ok := item.(map[string]any)
		if !ok {
			continue
		}
		for _, a := range sliceField(em, "addresses") {
			if s, ok := a.(string); ok {
				aa = append(aa, s)
			}
		}
	}

	return strings.Join(aa, ",")
}

func toPortsAny(ee []any) string {
	if len(ee) == 0 {
		return UnsetValue
	}

	aa := make([]string, 0, len(ee))
	for _, item := range ee {
		pm, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if port, ok := int64Field(pm, "port"); ok {
			aa = append(aa, strconv.FormatInt(port, 10))
		}
	}

	return strings.Join(aa, ",")
}
