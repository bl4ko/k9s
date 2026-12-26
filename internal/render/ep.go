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

var defaultEPHeader = model1.Header{
	model1.HeaderColumn{Name: colNamespace},
	model1.HeaderColumn{Name: colName},
	model1.HeaderColumn{Name: "ENDPOINTS"},
	model1.HeaderColumn{Name: colAge, Attrs: model1.Attrs{Time: true}},
}

// Endpoints renders a K8s Endpoints to screen.
type Endpoints struct {
	Base
}

// Header returns a header row.
func (e Endpoints) Header(_ string) model1.Header {
	return e.doHeader(defaultEPHeader)
}

// Render renders a K8s resource to screen.
func (e Endpoints) Render(o any, ns string, row *model1.Row) error {
	if err := e.defaultRow(o, ns, row); err != nil {
		return err
	}
	if e.specs.isEmpty() {
		return nil
	}
	cols, err := e.specs.realize(o.(*unstructured.Unstructured), defaultEPHeader, row)
	cols.hydrateRow(row)

	return err
}

func (e Endpoints) defaultRow(o any, _ string, r *model1.Row) error {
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
		missing(toEPsAny(sliceField(raw.Object, "subsets"))),
		ToAge(ts),
	}
	stashAge(r, ts)

	return nil
}

// ----------------------------------------------------------------------------
// Helpers...

func toEPsAny(ss []any) string {
	if len(ss) == 0 {
		return ""
	}
	const maxIPs = 3
	aa := make([]string, 0, len(ss))
	for _, item := range ss {
		sm, ok := item.(map[string]any)
		if !ok {
			continue
		}
		rawPorts := sliceField(sm, "ports")
		pp := make([]string, 0, len(rawPorts))
		for _, pItem := range rawPorts {
			if pm, ok := pItem.(map[string]any); ok {
				port, _ := int64Field(pm, "port")
				pp = append(pp, strconv.FormatInt(port, 10))
			}
		}
		var portSuffix string
		if len(pp) > maxIPs {
			portSuffix = ":" + strings.Join(pp[:maxIPs], ",") + "..."
		} else if len(pp) > 0 {
			portSuffix = ":" + strings.Join(pp, ",")
		}
		rawAddrs := sliceField(sm, "addresses")
		a := make([]string, 0, len(rawAddrs))
		for _, aItem := range rawAddrs {
			if am, ok := aItem.(map[string]any); ok {
				ip := strField(am, "ip")
				if ip == "" {
					continue
				}
				a = append(a, ip+portSuffix)
			}
		}
		aa = append(aa, strings.Join(a, ","))
	}
	return strings.Join(aa, ",")
}
