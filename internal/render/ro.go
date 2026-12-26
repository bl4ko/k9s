// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"

	"github.com/bl4ko/k9s/internal/model1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// Role renders a K8s Role to screen.
type Role struct {
	Base
}

// Header returns a header row.
func (r Role) Header(_ string) model1.Header {
	return r.doHeader(defaultROHeader)
}

var defaultROHeader = model1.Header{
	model1.HeaderColumn{Name: colNamespace},
	model1.HeaderColumn{Name: colName},
	model1.HeaderColumn{Name: colLabels, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colValid, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colAge, Attrs: model1.Attrs{Time: true}},
}

// Render renders a K8s resource to screen.
func (r Role) Render(o any, _ string, row *model1.Row) error {
	raw, ok := o.(*unstructured.Unstructured)
	if !ok {
		return fmt.Errorf("expected Unstructured, but got %T", o)
	}
	if err := r.defaultRow(raw, row); err != nil {
		return err
	}
	if r.specs.isEmpty() {
		return nil
	}
	cols, err := r.specs.realize(raw, defaultROHeader, row)
	cols.hydrateRow(row)

	return err
}

func (Role) defaultRow(raw *unstructured.Unstructured, row *model1.Row) error {
	ns, name := raw.GetNamespace(), raw.GetName()
	ts := raw.GetCreationTimestamp()

	row.ID = metaFQN(ns, name)
	row.Fields = model1.Fields{
		ns,
		name,
		rawLabelsStr(raw),
		"",
		ToAge(ts),
	}
	stashAge(row, ts)

	return nil
}
