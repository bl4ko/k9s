// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/bl4ko/k9s/internal/model1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

var defaultSTSHeader = model1.Header{
	model1.HeaderColumn{Name: colNamespace},
	model1.HeaderColumn{Name: colName},
	model1.HeaderColumn{Name: colReady},
	model1.HeaderColumn{Name: colSelector, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: "SERVICE"},
	model1.HeaderColumn{Name: colContainers, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colImages, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colLabels, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colValid, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colAge, Attrs: model1.Attrs{Time: true}},
}

// StatefulSet renders a K8s StatefulSet to screen.
type StatefulSet struct {
	Base
}

// Header returns a header row.
func (s StatefulSet) Header(_ string) model1.Header {
	return s.doHeader(defaultSTSHeader)
}

// Render renders a K8s resource to screen.
func (s StatefulSet) Render(o any, _ string, row *model1.Row) error {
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
	cols, err := s.specs.realize(raw, defaultSTSHeader, row)
	cols.hydrateRow(row)

	return err
}

func (s StatefulSet) defaultRow(raw *unstructured.Unstructured, r *model1.Row) error {
	spec := mapField(raw.Object, "spec")
	status := mapField(raw.Object, "status")

	desired, _ := int32Field(spec, "replicas")
	replicas, _ := int32Field(status, "replicas")
	ready, _ := int32Field(status, "readyReplicas")

	cos, imgs := unstructuredContainerNamesAndImages(nestedMap(spec, "template", "spec"), true)

	ns, name := raw.GetNamespace(), raw.GetName()
	ts := raw.GetCreationTimestamp()

	r.ID = metaFQN(ns, name)
	r.Fields = model1.Fields{
		ns,
		name,
		strconv.Itoa(int(ready)) + "/" + strconv.Itoa(int(desired)),
		asSelector(unstructuredLabelSelector(mapField(spec, "selector"))),
		na(strField(spec, "serviceName")),
		strings.Join(cos, ","),
		strings.Join(imgs, ","),
		rawLabelsStr(raw),
		AsStatus(s.diagnose(desired, replicas, ready)),
		ToAge(ts),
	}
	stashAge(r, ts)

	return nil
}

func (StatefulSet) diagnose(d, c, r int32) error {
	if c != r {
		return fmt.Errorf("desired %d replicas got %d available", c, r)
	}
	if d != r {
		return fmt.Errorf("want %d replicas got %d available", d, r)
	}

	return nil
}
