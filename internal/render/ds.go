// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"
	"strconv"

	"github.com/bl4ko/k9s/internal/model1"
	"github.com/rivo/tview"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

var defaultDSHeader = model1.Header{
	model1.HeaderColumn{Name: colNamespace},
	model1.HeaderColumn{Name: colName},
	model1.HeaderColumn{Name: colDesired, Attrs: model1.Attrs{Align: tview.AlignRight}},
	model1.HeaderColumn{Name: colCurrent, Attrs: model1.Attrs{Align: tview.AlignRight}},
	model1.HeaderColumn{Name: colReady, Attrs: model1.Attrs{Align: tview.AlignRight}},
	model1.HeaderColumn{Name: "UP-TO-DATE", Attrs: model1.Attrs{Align: tview.AlignRight}},
	model1.HeaderColumn{Name: "AVAILABLE", Attrs: model1.Attrs{Align: tview.AlignRight}},
	model1.HeaderColumn{Name: colLabels, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colValid, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colAge, Attrs: model1.Attrs{Time: true}},
}

// DaemonSet renders a K8s DaemonSet to screen.
type DaemonSet struct {
	Base
}

// Header returns a header row.
func (d DaemonSet) Header(_ string) model1.Header {
	return d.doHeader(defaultDSHeader)
}

// Render renders a K8s resource to screen.
func (d DaemonSet) Render(o any, _ string, row *model1.Row) error {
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
	cols, err := d.specs.realize(raw, defaultDSHeader, row)
	cols.hydrateRow(row)

	return err
}

func (d DaemonSet) defaultRow(raw *unstructured.Unstructured, r *model1.Row) error {
	status := mapField(raw.Object, "status")
	desired, _ := int32Field(status, "desiredNumberScheduled")
	current, _ := int32Field(status, "currentNumberScheduled")
	ready, _ := int32Field(status, "numberReady")
	updated, _ := int32Field(status, "updatedNumberScheduled")
	available, _ := int32Field(status, "numberAvailable")

	ns, name := raw.GetNamespace(), raw.GetName()
	ts := raw.GetCreationTimestamp()

	r.ID = metaFQN(ns, name)
	r.Fields = model1.Fields{
		ns,
		name,
		strconv.Itoa(int(desired)),
		strconv.Itoa(int(current)),
		strconv.Itoa(int(ready)),
		strconv.Itoa(int(updated)),
		strconv.Itoa(int(available)),
		rawLabelsStr(raw),
		AsStatus(d.diagnose(desired, ready)),
		ToAge(ts),
	}
	stashAge(r, ts)

	return nil
}

// Happy returns true if resource is happy, false otherwise.
func (DaemonSet) diagnose(d, r int32) error {
	if d != r {
		return fmt.Errorf("desiring %d replicas but %d ready", d, r)
	}
	return nil
}
