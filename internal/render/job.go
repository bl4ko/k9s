// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/bl4ko/k9s/internal/model1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/util/duration"
)

var defaultJOBHeader = model1.Header{
	model1.HeaderColumn{Name: colNamespace},
	model1.HeaderColumn{Name: colName},
	model1.HeaderColumn{Name: "COMPLETIONS"},
	model1.HeaderColumn{Name: "DURATION", Attrs: model1.Attrs{Time: true}},
	model1.HeaderColumn{Name: colSelector, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colContainers, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colImages, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colValid, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colAge, Attrs: model1.Attrs{Time: true}},
}

// Job renders a K8s Job to screen.
type Job struct {
	Base
}

// Header returns a header row.
func (j Job) Header(_ string) model1.Header {
	return j.doHeader(defaultJOBHeader)
}

// Render renders a K8s resource to screen.
func (j Job) Render(o any, _ string, row *model1.Row) error {
	raw, ok := o.(*unstructured.Unstructured)
	if !ok {
		return fmt.Errorf("expected Unstructured, but got %T", o)
	}
	if err := j.defaultRow(raw, row); err != nil {
		return err
	}
	if j.specs.isEmpty() {
		return nil
	}
	cols, err := j.specs.realize(raw, defaultJOBHeader, row)
	cols.hydrateRow(row)

	return err
}

func (j Job) defaultRow(raw *unstructured.Unstructured, r *model1.Row) error {
	spec := mapField(raw.Object, "spec")
	status := mapField(raw.Object, "status")

	completions, hasCompletions := int32Field(spec, "completions")
	parallelism, hasParallelism := int32Field(spec, "parallelism")
	succeeded, _ := int32Field(status, "succeeded")
	failed, _ := int32Field(status, "failed")

	cc, ii := jobContainers(nestedMap(spec, "template", "spec"))

	ns, name := raw.GetNamespace(), raw.GetName()
	ts := raw.GetCreationTimestamp()

	r.ID = metaFQN(ns, name)
	r.Fields = model1.Fields{
		ns,
		name,
		jobCompletion(completions, hasCompletions, parallelism, hasParallelism, succeeded),
		jobDuration(status),
		unstructuredJobSelector(spec),
		cc,
		ii,
		AsStatus(j.diagnose(completions, hasCompletions, succeeded, failed)),
		ToAge(ts),
	}
	stashAge(r, ts)

	return nil
}

func (Job) diagnose(completions int32, hasCompletions bool, succeeded, failed int32) error {
	want := int32(1)
	if hasCompletions {
		want = completions
	}
	if succeeded < want && failed > 0 {
		return fmt.Errorf("%d pods failed", failed)
	}

	return nil
}

// ----------------------------------------------------------------------------
// Helpers...

const maxShow = 2

func jobContainers(podSpec map[string]any) (containers, images string) {
	cc, ii := unstructuredContainerNamesAndImages(podSpec, true)
	if len(cc) > maxShow {
		cc = append(cc[:2], "(+"+strconv.Itoa(len(cc)-maxShow)+")...")
	}
	if len(ii) > maxShow {
		ii = append(ii[:2], "(+"+strconv.Itoa(len(ii)-maxShow)+")...")
	}
	return strings.Join(cc, ","), strings.Join(ii, ",")
}

func jobCompletion(completions int32, hasCompletions bool, parallelism int32, hasParallelism bool, succeeded int32) string {
	if hasCompletions {
		return strconv.Itoa(int(succeeded)) + "/" + strconv.Itoa(int(completions))
	}
	if !hasParallelism || parallelism <= 1 {
		return strconv.Itoa(int(succeeded)) + "/1"
	}
	return strconv.Itoa(int(succeeded)) + "/1 of " + strconv.Itoa(int(parallelism))
}

func jobDuration(status map[string]any) string {
	start, ok1 := rfc3339Time(strField(status, "startTime"))
	end, ok2 := rfc3339Time(strField(status, "completionTime"))
	if !ok1 || !ok2 {
		return MissingValue
	}
	return duration.HumanDuration(end.Sub(start.Time))
}
