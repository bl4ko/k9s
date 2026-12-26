// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"

	"github.com/bl4ko/k9s/internal/model1"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

var defaultPVCHeader = model1.Header{
	model1.HeaderColumn{Name: colNamespace},
	model1.HeaderColumn{Name: colName},
	model1.HeaderColumn{Name: colStatus},
	model1.HeaderColumn{Name: "VOLUME"},
	model1.HeaderColumn{Name: "CAPACITY", Attrs: model1.Attrs{Capacity: true}},
	model1.HeaderColumn{Name: "ACCESS MODES"},
	model1.HeaderColumn{Name: "STORAGECLASS"},
	model1.HeaderColumn{Name: colLabels, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colValid, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colAge, Attrs: model1.Attrs{Time: true}},
}

// PersistentVolumeClaim renders a K8s PersistentVolumeClaim to screen.
type PersistentVolumeClaim struct {
	Base
}

// Header returns a header row.
func (p PersistentVolumeClaim) Header(_ string) model1.Header {
	return p.doHeader(defaultPVCHeader)
}

// Render renders a K8s resource to screen.
func (p PersistentVolumeClaim) Render(o any, _ string, row *model1.Row) error {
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

	cols, err := p.specs.realize(raw, defaultPVCHeader, row)
	cols.hydrateRow(row)

	return err
}

func (p PersistentVolumeClaim) defaultRow(raw *unstructured.Unstructured, r *model1.Row) error {
	spec := mapField(raw.Object, "spec")
	stMap := mapField(raw.Object, "status")

	phase := strField(stMap, "phase")
	if raw.GetDeletionTimestamp() != nil {
		phase = "Terminating"
	}

	volumeName := strField(spec, "volumeName")
	var capacity, accessModes string
	if volumeName != "" {
		accessModes = accessModeAny(sliceField(stMap, "accessModes"))
		q := parseQuantityOrZero(strField(mapField(stMap, "capacity"), string(v1.ResourceStorage)))
		capacity = q.String()
	}

	ann := nestedMap(raw.Object, "metadata", "annotations")
	class, found := ann[v1.BetaStorageClassAnnotation].(string)
	if !found {
		class = strField(spec, "storageClassName")
	}

	ns, name := raw.GetNamespace(), raw.GetName()
	ts := raw.GetCreationTimestamp()

	r.ID = metaFQN(ns, name)
	r.Fields = model1.Fields{
		ns,
		name,
		phase,
		volumeName,
		capacity,
		accessModes,
		class,
		rawLabelsStr(raw),
		AsStatus(p.diagnose(phase)),
		ToAge(ts),
	}
	stashAge(r, ts)

	return nil
}

func (PersistentVolumeClaim) diagnose(r string) error {
	if r != "Bound" && r != "Available" {
		return fmt.Errorf("unexpected status %s", r)
	}
	return nil
}
