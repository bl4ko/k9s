// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"
	"path"
	"strings"

	"github.com/bl4ko/k9s/internal/model1"
	"github.com/gdamore/tcell/v2"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

const terminatingPhase = "Terminating"

// PersistentVolume renders a K8s PersistentVolume to screen.
type PersistentVolume struct {
	Base
}

// ColorerFunc colors a resource row.
func (PersistentVolume) ColorerFunc() model1.ColorerFunc {
	return func(ns string, h model1.Header, re *model1.RowEvent) tcell.Color {
		c := model1.DefaultColorer(ns, h, re)

		idx, ok := h.IndexOf("STATUS", true)
		if !ok {
			return c
		}
		switch strings.TrimSpace(re.Row.Fields[idx]) {
		case string(v1.VolumeBound):
			return model1.StdColor
		case string(v1.VolumeAvailable):
			return tcell.ColorGreen
		case string(v1.VolumePending):
			return model1.PendingColor
		case terminatingPhase:
			return model1.CompletedColor
		}

		return c
	}
}

// Header returns a header row.
func (p PersistentVolume) Header(_ string) model1.Header {
	return p.doHeader(defaultPVHeader)
}

var defaultPVHeader = model1.Header{
	model1.HeaderColumn{Name: colName},
	model1.HeaderColumn{Name: "CAPACITY", Attrs: model1.Attrs{Capacity: true}},
	model1.HeaderColumn{Name: "ACCESS MODES"},
	model1.HeaderColumn{Name: "RECLAIM POLICY"},
	model1.HeaderColumn{Name: colStatus},
	model1.HeaderColumn{Name: "CLAIM"},
	model1.HeaderColumn{Name: "STORAGECLASS"},
	model1.HeaderColumn{Name: "REASON"},
	model1.HeaderColumn{Name: "VOLUMEMODE", Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colLabels, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colValid, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colAge, Attrs: model1.Attrs{Time: true}},
}

// Render renders a K8s resource to screen.
func (p PersistentVolume) Render(o any, _ string, row *model1.Row) error {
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
	cols, err := p.specs.realize(raw, defaultPVHeader, row)
	cols.hydrateRow(row)

	return err
}

func (p PersistentVolume) defaultRow(raw *unstructured.Unstructured, r *model1.Row) error {
	spec := mapField(raw.Object, "spec")
	stMap := mapField(raw.Object, "status")

	phase := v1.PersistentVolumePhase(strField(stMap, "phase"))
	if raw.GetDeletionTimestamp() != nil {
		phase = terminatingPhase
	}
	var claim string
	if cr := mapField(spec, "claimRef"); cr != nil {
		claim = path.Join(strField(cr, "namespace"), strField(cr, "name"))
	}
	ann := nestedMap(raw.Object, "metadata", "annotations")
	class, found := ann[v1.BetaStorageClassAnnotation].(string)
	if !found {
		class = strField(spec, "storageClassName")
	}

	size := parseQuantityOrZero(strField(mapField(spec, "capacity"), string(v1.ResourceStorage)))

	volMode := MissingValue
	if vm, ok := spec["volumeMode"].(string); ok {
		volMode = vm
	}

	name := raw.GetName()
	ts := raw.GetCreationTimestamp()

	r.ID = metaFQN(raw.GetNamespace(), name)
	r.Fields = model1.Fields{
		name,
		size.String(),
		accessModeAny(sliceField(spec, "accessModes")),
		strField(spec, "persistentVolumeReclaimPolicy"),
		string(phase),
		claim,
		class,
		strField(stMap, "reason"),
		volMode,
		rawLabelsStr(raw),
		AsStatus(p.diagnose(phase)),
		ToAge(ts),
	}
	stashAge(r, ts)

	return nil
}

func (PersistentVolume) diagnose(phase v1.PersistentVolumePhase) error {
	if phase == v1.VolumeFailed {
		return fmt.Errorf("failed to delete or recycle")
	}

	return nil
}

// ----------------------------------------------------------------------------
// Helpers...

func accessModeAny(aa []any) string {
	if len(aa) == 0 {
		return ""
	}
	var seen [4]bool
	s := make([]string, 0, len(aa))
	for _, item := range aa {
		am, ok := item.(string)
		if !ok {
			continue
		}
		switch v1.PersistentVolumeAccessMode(am) {
		case v1.ReadWriteOnce:
			if !seen[0] {
				seen[0] = true
				s = append(s, "RWO")
			}
		case v1.ReadOnlyMany:
			if !seen[1] {
				seen[1] = true
				s = append(s, "ROX")
			}
		case v1.ReadWriteMany:
			if !seen[2] {
				seen[2] = true
				s = append(s, "RWX")
			}
		case v1.ReadWriteOncePod:
			if !seen[3] {
				seen[3] = true
				s = append(s, "RWOP")
			}
		}
	}

	return strings.Join(s, ",")
}
