// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"

	"github.com/bl4ko/k9s/internal/client"
	"github.com/bl4ko/k9s/internal/model1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// ClusterRole renders a K8s ClusterRole to screen.
type ClusterRole struct {
	Base
}

// Header returns a header row.
func (c ClusterRole) Header(_ string) model1.Header {
	return c.doHeader(defaultCRHeader)
}

// Header returns a header rbw.
var defaultCRHeader = model1.Header{
	model1.HeaderColumn{Name: colName},
	model1.HeaderColumn{Name: colLabels, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colAge, Attrs: model1.Attrs{Time: true}},
}

// Render renders a K8s resource to screen.
func (p ClusterRole) Render(o any, _ string, row *model1.Row) error {
	raw, ok := o.(*unstructured.Unstructured)
	if !ok {
		return fmt.Errorf("expecting Unstructured, but got %T", o)
	}
	if err := p.defaultRow(raw, row); err != nil {
		return err
	}
	if p.specs.isEmpty() {
		return nil
	}
	cols, err := p.specs.realize(raw, defaultCRHeader, row)
	cols.hydrateRow(row)

	return err
}

func (ClusterRole) defaultRow(raw *unstructured.Unstructured, r *model1.Row) error {
	name := raw.GetName()
	ts := raw.GetCreationTimestamp()

	r.ID = client.FQN("-", name)
	r.Fields = model1.Fields{
		name,
		rawLabelsStr(raw),
		ToAge(ts),
	}
	stashAge(r, ts)

	return nil
}
