// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/bl4ko/k9s/internal/model1"
	"github.com/bl4ko/k9s/internal/slogs"
	"github.com/gdamore/tcell/v2"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

var defaultNSHeader = model1.Header{
	model1.HeaderColumn{Name: colName},
	model1.HeaderColumn{Name: colStatus},
	model1.HeaderColumn{Name: colLabels, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colValid, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colAge, Attrs: model1.Attrs{Time: true}},
}

// Namespace renders a K8s Namespace to screen.
type Namespace struct {
	Base
}

// ColorerFunc colors a resource row.
func (Namespace) ColorerFunc() model1.ColorerFunc {
	return func(ns string, h model1.Header, re *model1.RowEvent) tcell.Color {
		c := model1.DefaultColorer(ns, h, re)
		if c == model1.ErrColor {
			return c
		}
		if re.Kind == model1.EventUpdate {
			c = model1.StdColor
		}
		if strings.Contains(strings.TrimSpace(re.Row.Fields[0]), "*") {
			c = model1.HighlightColor
		}

		return c
	}
}

// Header returns a header row.
func (n Namespace) Header(_ string) model1.Header {
	return n.doHeader(defaultNSHeader)
}

// Render renders a K8s resource to screen.
func (n Namespace) Render(o any, _ string, row *model1.Row) error {
	raw, ok := o.(*unstructured.Unstructured)
	if !ok {
		return fmt.Errorf("expected Unstructured, but got %T", o)
	}
	if err := n.defaultRow(raw, row); err != nil {
		return err
	}
	if n.specs.isEmpty() {
		return nil
	}

	cols, err := n.specs.realize(raw, defaultNSHeader, row)
	cols.hydrateRow(row)

	return err
}

func (n Namespace) defaultRow(raw *unstructured.Unstructured, r *model1.Row) error {
	phase := v1.NamespacePhase(strField(mapField(raw.Object, "status"), "phase"))
	name := raw.GetName()
	ts := raw.GetCreationTimestamp()

	r.ID = metaFQN(raw.GetNamespace(), name)
	r.Fields = model1.Fields{
		name,
		string(phase),
		rawLabelsStr(raw),
		AsStatus(n.diagnose(phase)),
		ToAge(ts),
	}
	stashAge(r, ts)

	return nil
}

// Healthy checks component health.
func (n Namespace) Healthy(_ context.Context, o any) error {
	res, ok := o.(*unstructured.Unstructured)
	if !ok {
		slog.Error("Expected *Unstructured, but got", slogs.Type, fmt.Sprintf("%T", o))
		return nil
	}
	phase := v1.NamespacePhase(strField(mapField(res.Object, "status"), "phase"))

	return n.diagnose(phase)
}

func (Namespace) diagnose(phase v1.NamespacePhase) error {
	if phase != v1.NamespaceActive && phase != v1.NamespaceTerminating {
		return errors.New("namespace not ready")
	}

	return nil
}
