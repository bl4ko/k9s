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

var defaultPDBHeader = model1.Header{
	model1.HeaderColumn{Name: colNamespace},
	model1.HeaderColumn{Name: colName},
	model1.HeaderColumn{Name: "MIN-AVAILABLE", Attrs: model1.Attrs{Align: tview.AlignRight}},
	model1.HeaderColumn{Name: "MAX-UNAVAILABLE", Attrs: model1.Attrs{Align: tview.AlignRight}},
	model1.HeaderColumn{Name: "ALLOWED-DISRUPTIONS", Attrs: model1.Attrs{Align: tview.AlignRight}},
	model1.HeaderColumn{Name: colCurrent, Attrs: model1.Attrs{Align: tview.AlignRight}},
	model1.HeaderColumn{Name: colDesired, Attrs: model1.Attrs{Align: tview.AlignRight}},
	model1.HeaderColumn{Name: "EXPECTED", Attrs: model1.Attrs{Align: tview.AlignRight}},
	model1.HeaderColumn{Name: colLabels, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colValid, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colAge, Attrs: model1.Attrs{Time: true}},
}

// PodDisruptionBudget renders a K8s PodDisruptionBudget to screen.
type PodDisruptionBudget struct {
	Base
}

// Header returns a header row.
func (p PodDisruptionBudget) Header(_ string) model1.Header {
	return p.doHeader(defaultPDBHeader)
}

// Render renders a K8s resource to screen.
func (p PodDisruptionBudget) Render(o any, _ string, row *model1.Row) error {
	raw, ok := o.(*unstructured.Unstructured)
	if !ok {
		return fmt.Errorf("expected Unstructured, but got %T", o)
	}
	if err := p.defaultRow(raw, row); err != nil {
		return err
	}
	if p.specs.isEmpty() {
		return nil
	}

	cols, err := p.specs.realize(raw, defaultPDBHeader, row)
	cols.hydrateRow(row)

	return err
}

func (p PodDisruptionBudget) defaultRow(raw *unstructured.Unstructured, r *model1.Row) error {
	spec := mapField(raw.Object, "spec")
	stMap := mapField(raw.Object, "status")

	minAvail, ok := intOrStringField(spec, "minAvailable")
	if !ok {
		minAvail = NAValue
	}
	maxUnavail, ok := intOrStringField(spec, "maxUnavailable")
	if !ok {
		maxUnavail = NAValue
	}
	disruptions, _ := int32Field(stMap, "disruptionsAllowed")
	current, _ := int32Field(stMap, "currentHealthy")
	desired, _ := int32Field(stMap, "desiredHealthy")
	expected, _ := int32Field(stMap, "expectedPods")

	ns, name := raw.GetNamespace(), raw.GetName()
	ts := raw.GetCreationTimestamp()

	r.ID = metaFQN(ns, name)
	r.Fields = model1.Fields{
		ns,
		name,
		minAvail,
		maxUnavail,
		strconv.Itoa(int(disruptions)),
		strconv.Itoa(int(current)),
		strconv.Itoa(int(desired)),
		strconv.Itoa(int(expected)),
		rawLabelsStr(raw),
		AsStatus(p.diagnose(desired, current)),
		ToAge(ts),
	}
	stashAge(r, ts)

	return nil
}

func (PodDisruptionBudget) diagnose(desired, current int32) error {
	// The controller resolves ints and percentages of both minAvailable and
	// maxUnavailable into DesiredHealthy, and leaves it at 0 when neither is
	// set, so one comparison covers every budget.
	if desired > current {
		return fmt.Errorf("expected %d but got %d", desired, current)
	}

	return nil
}
