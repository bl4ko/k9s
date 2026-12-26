// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"
	"strconv"

	"github.com/bl4ko/k9s/internal/client"
	"github.com/bl4ko/k9s/internal/model1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// ConfigMap renders a K8s ConfigMap to screen.
type ConfigMap struct {
	Base
}

// Header returns a header row.
func (m ConfigMap) Header(_ string) model1.Header {
	return m.doHeader(defaultCMHeader)
}

var defaultCMHeader = model1.Header{
	model1.HeaderColumn{Name: colNamespace},
	model1.HeaderColumn{Name: colName},
	model1.HeaderColumn{Name: "DATA"},
	model1.HeaderColumn{Name: colValid, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colAge, Attrs: model1.Attrs{Time: true}},
}

// Render renders a K8s resource to screen.
func (m ConfigMap) Render(o any, _ string, row *model1.Row) error {
	if err := m.defaultRow(o, row); err != nil {
		return err
	}
	if m.specs.isEmpty() {
		return nil
	}

	cols, err := m.specs.realize(o.(*unstructured.Unstructured), defaultCMHeader, row)
	cols.hydrateRow(row)

	return err
}

func (ConfigMap) defaultRow(o any, r *model1.Row) error {
	raw, ok := o.(*unstructured.Unstructured)
	if !ok {
		return fmt.Errorf("expected *Unstructured, but got %T", o)
	}

	ns, name := raw.GetNamespace(), raw.GetName()
	ts := raw.GetCreationTimestamp()

	r.ID = client.FQN(ns, name)
	r.Fields = model1.Fields{
		ns,
		name,
		strconv.Itoa(len(mapField(raw.Object, "data"))),
		"",
		ToAge(ts),
	}
	stashAge(r, ts)

	return nil
}
