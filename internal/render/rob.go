// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"
	"strings"

	"github.com/bl4ko/k9s/internal/model1"
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

var defaultROBHeader = model1.Header{
	model1.HeaderColumn{Name: colNamespace},
	model1.HeaderColumn{Name: colName},
	model1.HeaderColumn{Name: "ROLE"},
	model1.HeaderColumn{Name: colKind},
	model1.HeaderColumn{Name: "SUBJECTS"},
	model1.HeaderColumn{Name: colLabels, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colValid, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colAge, Attrs: model1.Attrs{Time: true}},
}

// RoleBinding renders a K8s RoleBinding to screen.
type RoleBinding struct {
	Base
}

// Header returns a header row.
func (r RoleBinding) Header(_ string) model1.Header {
	return r.doHeader(defaultROBHeader)
}

// Render renders a K8s resource to screen.
func (r RoleBinding) Render(o any, _ string, row *model1.Row) error {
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
	cols, err := r.specs.realize(raw, defaultROBHeader, row)
	cols.hydrateRow(row)

	return err
}

func (RoleBinding) defaultRow(raw *unstructured.Unstructured, row *model1.Row) error {
	kind, ss := renderSubjectsAny(sliceField(raw.Object, "subjects"))
	ns, name := raw.GetNamespace(), raw.GetName()
	ts := raw.GetCreationTimestamp()

	row.ID = metaFQN(ns, name)
	row.Fields = model1.Fields{
		ns,
		name,
		strField(mapField(raw.Object, "roleRef"), "name"),
		kind,
		ss,
		rawLabelsStr(raw),
		"",
		ToAge(ts),
	}
	stashAge(row, ts)

	return nil
}

// ----------------------------------------------------------------------------
// Helpers...

func renderSubjectsAny(ss []any) (kind, subjects string) {
	if len(ss) == 0 {
		return NAValue, ""
	}

	tt := make([]string, 0, len(ss))
	for _, item := range ss {
		sm, ok := item.(map[string]any)
		if !ok {
			continue
		}
		kind = toSubjectAlias(strField(sm, "kind"))
		tt = append(tt, strField(sm, "name"))
	}
	return kind, strings.Join(tt, ",")
}

func toSubjectAlias(s string) string {
	if s == "" {
		return s
	}

	switch s {
	case rbacv1.UserKind:
		return "User"
	case rbacv1.GroupKind:
		return "Group"
	case rbacv1.ServiceAccountKind:
		return "SvcAcct"
	default:
		return strings.ToUpper(s)
	}
}
