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

var defaultCJHeader = model1.Header{
	model1.HeaderColumn{Name: colNamespace},
	model1.HeaderColumn{Name: colName},
	model1.HeaderColumn{Name: "SCHEDULE"},
	model1.HeaderColumn{Name: "SUSPEND"},
	model1.HeaderColumn{Name: "ACTIVE"},
	model1.HeaderColumn{Name: "LAST_SCHEDULE", Attrs: model1.Attrs{Time: true}},
	model1.HeaderColumn{Name: colSelector, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colContainers, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colImages, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colLabels, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colValid, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colAge, Attrs: model1.Attrs{Time: true}},
}

// CronJob renders a K8s CronJob to screen.
type CronJob struct {
	Base
}

// Header returns a header row.
func (c CronJob) Header(_ string) model1.Header {
	return c.doHeader(defaultCJHeader)
}

// Render renders a K8s resource to screen.
func (c CronJob) Render(o any, _ string, row *model1.Row) error {
	raw, ok := o.(*unstructured.Unstructured)
	if !ok {
		return fmt.Errorf("expected Unstructured, but got %T", o)
	}
	if err := c.defaultRow(raw, row); err != nil {
		return err
	}
	if c.specs.isEmpty() {
		return nil
	}

	cols, err := c.specs.realize(raw, defaultCJHeader, row)
	cols.hydrateRow(row)

	return err
}

func (CronJob) defaultRow(raw *unstructured.Unstructured, r *model1.Row) error {
	spec := mapField(raw.Object, "spec")
	status := mapField(raw.Object, "status")

	lastScheduled := "<none>"
	if t, ok := rfc3339Time(strField(status, "lastScheduleTime")); ok {
		lastScheduled = ToAge(t)
	}

	jobSpec := nestedMap(spec, "jobTemplate", "spec")
	cos, imgs := unstructuredContainerNamesAndImages(nestedMap(jobSpec, "template", "spec"), true)

	ns, name := raw.GetNamespace(), raw.GetName()
	ts := raw.GetCreationTimestamp()

	r.ID = metaFQN(ns, name)
	r.Fields = model1.Fields{
		ns,
		name,
		strField(spec, "schedule"),
		boolToStr(boolField(spec, "suspend")),
		strconv.Itoa(len(sliceField(status, "active"))),
		lastScheduled,
		unstructuredJobSelector(jobSpec),
		strings.Join(cos, ","),
		strings.Join(imgs, ","),
		rawLabelsStr(raw),
		"",
		ToAge(ts),
	}
	stashAge(r, ts)

	return nil
}
