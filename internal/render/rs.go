// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/bl4ko/k9s/internal/model1"
	"github.com/rivo/tview"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// ReplicaSet renders a K8s ReplicaSet to screen.
type ReplicaSet struct {
	Base
}

// ColorerFunc colors a resource row.
func (ReplicaSet) ColorerFunc() model1.ColorerFunc {
	return model1.DefaultColorer
}

// Header returns a header row.
func (r ReplicaSet) Header(_ string) model1.Header {
	return r.doHeader(defaultRSHeader)
}

var defaultRSHeader = model1.Header{
	model1.HeaderColumn{Name: colNamespace},
	model1.HeaderColumn{Name: colName},
	model1.HeaderColumn{Name: colDesired, Attrs: model1.Attrs{Align: tview.AlignRight}},
	model1.HeaderColumn{Name: colCurrent, Attrs: model1.Attrs{Align: tview.AlignRight}},
	model1.HeaderColumn{Name: colReady, Attrs: model1.Attrs{Align: tview.AlignRight}},
	model1.HeaderColumn{Name: colContainers, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colImages, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colSelector, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colValid, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colAge, Attrs: model1.Attrs{Time: true}},
}

// Render renders a K8s resource to screen.
func (r ReplicaSet) Render(o any, _ string, row *model1.Row) error {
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
	cols, err := r.specs.realize(raw, defaultRSHeader, row)
	cols.hydrateRow(row)

	return err
}

func (r ReplicaSet) defaultRow(raw *unstructured.Unstructured, row *model1.Row) error {
	spec := mapField(raw.Object, "spec")
	status := mapField(raw.Object, "status")

	desired, _ := int32Field(spec, "replicas")
	replicas, _ := int32Field(status, "replicas")
	ready, _ := int32Field(status, "readyReplicas")

	cos, imgs := unstructuredContainerNamesAndImages(nestedMap(spec, "template", "spec"), false)

	ns, name := raw.GetNamespace(), raw.GetName()
	ts := raw.GetCreationTimestamp()

	row.ID = metaFQN(ns, name)
	row.Fields = model1.Fields{
		ns,
		name,
		strconv.Itoa(int(desired)),
		strconv.Itoa(int(replicas)),
		strconv.Itoa(int(ready)),
		strings.Join(cos, ","),
		strings.Join(imgs, ","),
		rawLabelsStr(raw),
		AsStatus(r.diagnose(desired, replicas, ready)),
		ToAge(ts),
	}
	stashAge(row, ts)

	return nil
}

func (ReplicaSet) diagnose(want, replicas, ready int32) error {
	if replicas != ready {
		if replicas == 0 {
			return fmt.Errorf("did not phase down correctly expecting 0 replicas but got %d", ready)
		}
		return fmt.Errorf("mismatch desired(%d) vs ready(%d)", replicas, ready)
	}
	// Pods that were never created leave status at 0, so compare against spec.
	if ready < want {
		return fmt.Errorf("want %d replicas got %d ready", want, ready)
	}

	return nil
}
