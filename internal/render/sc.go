// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"

	"github.com/bl4ko/k9s/internal/client"
	"github.com/bl4ko/k9s/internal/model1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/kubectl/pkg/util/storage"
)

var defaultSCHeader = model1.Header{
	model1.HeaderColumn{Name: colName},
	model1.HeaderColumn{Name: "PROVISIONER"},
	model1.HeaderColumn{Name: "RECLAIMPOLICY"},
	model1.HeaderColumn{Name: "VOLUMEBINDINGMODE"},
	model1.HeaderColumn{Name: "ALLOWVOLUMEEXPANSION"},
	model1.HeaderColumn{Name: colLabels, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colValid, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colAge, Attrs: model1.Attrs{Time: true}},
}

// StorageClass renders a K8s StorageClass to screen.
type StorageClass struct {
	Base
}

// Header returns a header row.
func (s StorageClass) Header(_ string) model1.Header {
	return s.doHeader(defaultSCHeader)
}

// Render renders a K8s resource to screen.
func (s StorageClass) Render(o any, _ string, row *model1.Row) error {
	raw, ok := o.(*unstructured.Unstructured)
	if !ok {
		return fmt.Errorf("expected Unstructured, but got %T", o)
	}
	if err := s.defaultRow(raw, row); err != nil {
		return err
	}
	if s.specs.isEmpty() {
		return nil
	}
	cols, err := s.specs.realize(raw, defaultSCHeader, row)
	cols.hydrateRow(row)

	return err
}

func (s StorageClass) defaultRow(raw *unstructured.Unstructured, r *model1.Row) error {
	obj := raw.Object
	name := raw.GetName()
	ts := raw.GetCreationTimestamp()

	r.ID = client.FQN(client.ClusterScope, name)
	r.Fields = model1.Fields{
		s.nameWithDefault(name, nestedMap(obj, "metadata", "annotations")),
		strField(obj, "provisioner"),
		strField(obj, "reclaimPolicy"),
		strField(obj, "volumeBindingMode"),
		boolToStr(boolField(obj, "allowVolumeExpansion")),
		rawLabelsStr(raw),
		"",
		ToAge(ts),
	}
	stashAge(r, ts)

	return nil
}

func (StorageClass) nameWithDefault(name string, ann map[string]any) string {
	if strField(ann, storage.IsDefaultStorageClassAnnotation) == "true" ||
		strField(ann, storage.BetaIsDefaultStorageClassAnnotation) == "true" {
		return name + " (default)"
	}
	return name
}
