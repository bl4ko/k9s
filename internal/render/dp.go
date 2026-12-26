// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/bl4ko/k9s/internal/model1"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

var defaultDPHeader = model1.Header{
	model1.HeaderColumn{Name: colNamespace},
	model1.HeaderColumn{Name: colName},
	model1.HeaderColumn{Name: colReady, Attrs: model1.Attrs{Align: tview.AlignRight}},
	model1.HeaderColumn{Name: "UP-TO-DATE", Attrs: model1.Attrs{Align: tview.AlignRight}},
	model1.HeaderColumn{Name: "AVAILABLE", Attrs: model1.Attrs{Align: tview.AlignRight}},
	model1.HeaderColumn{Name: colLabels, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colValid, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colAge, Attrs: model1.Attrs{Time: true}},
}

// Deployment renders a K8s Deployment to screen.
type Deployment struct {
	Base
}

// ColorerFunc colors a resource row.
func (Deployment) ColorerFunc() model1.ColorerFunc {
	return func(ns string, h model1.Header, re *model1.RowEvent) tcell.Color {
		c := model1.DefaultColorer(ns, h, re)

		idx, ok := h.IndexOf("READY", true)
		if !ok {
			return c
		}
		ready := strings.TrimSpace(re.Row.Fields[idx])
		tt := strings.Split(ready, "/")
		if len(tt) == 2 && tt[1] == "0" {
			return model1.PendingColor
		}

		return c
	}
}

// Header returns a header row.
func (d Deployment) Header(_ string) model1.Header {
	return d.doHeader(defaultDPHeader)
}

// Render renders a K8s resource to screen.
func (d Deployment) Render(o any, _ string, row *model1.Row) error {
	raw, ok := o.(*unstructured.Unstructured)
	if !ok {
		return fmt.Errorf("expected Unstructured, but got %T", o)
	}
	if err := d.defaultRow(raw, row); err != nil {
		return err
	}
	if d.specs.isEmpty() {
		return nil
	}
	cols, err := d.specs.realize(raw, defaultDPHeader, row)
	cols.hydrateRow(row)

	return err
}

func (d Deployment) defaultRow(raw *unstructured.Unstructured, r *model1.Row) error {
	spec := mapField(raw.Object, "spec")
	status := mapField(raw.Object, "status")

	desired, _ := int32Field(spec, "replicas")
	replicas, _ := int32Field(status, "replicas")
	updated, _ := int32Field(status, "updatedReplicas")
	available, _ := int32Field(status, "availableReplicas")

	ns, name := raw.GetNamespace(), raw.GetName()
	ts := raw.GetCreationTimestamp()

	r.ID = metaFQN(ns, name)
	r.Fields = model1.Fields{
		ns,
		name,
		strconv.Itoa(int(available)) + "/" + strconv.Itoa(int(desired)),
		strconv.Itoa(int(updated)),
		strconv.Itoa(int(available)),
		rawLabelsStr(raw),
		AsStatus(d.diagnose(desired, replicas, available)),
		ToAge(ts),
	}
	stashAge(r, ts)

	return nil
}

func (Deployment) diagnose(desired, current, avail int32) error {
	if current != avail {
		return fmt.Errorf("desiring %d replicas got %d available", current, avail)
	}
	if desired != avail {
		return fmt.Errorf("want %d replicas got %d available", desired, avail)
	}

	return nil
}
