// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/bl4ko/k9s/internal/client"
	"github.com/bl4ko/k9s/internal/model1"
	"github.com/bl4ko/k9s/internal/slogs"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

var defaultCRDHeader = model1.Header{
	model1.HeaderColumn{Name: colName},
	model1.HeaderColumn{Name: "GROUP"},
	model1.HeaderColumn{Name: colKind},
	model1.HeaderColumn{Name: "VERSIONS"},
	model1.HeaderColumn{Name: "SCOPE"},
	model1.HeaderColumn{Name: "ALIASES", Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colLabels, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colValid, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colAge, Attrs: model1.Attrs{Time: true}},
}

// CustomResourceDefinition renders a K8s CustomResourceDefinition to screen.
type CustomResourceDefinition struct {
	Base
}

type crdVersion struct {
	name               string
	served             bool
	deprecated         bool
	deprecationWarning string
}

// Header returns a header row.
func (c CustomResourceDefinition) Header(_ string) model1.Header {
	return c.doHeader(defaultCRDHeader)
}

// Render renders a K8s resource to screen.
func (c CustomResourceDefinition) Render(o any, _ string, row *model1.Row) error {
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
	cols, err := c.specs.realize(raw, defaultCRDHeader, row)
	cols.hydrateRow(row)

	return err
}

func (c CustomResourceDefinition) defaultRow(raw *unstructured.Unstructured, r *model1.Row) error {
	obj := raw.Object
	group, _, _ := unstructured.NestedString(obj, "spec", "group")
	plural, _, _ := unstructured.NestedString(obj, "spec", "names", "plural")
	kind, _, _ := unstructured.NestedString(obj, "spec", "names", "kind")
	scope, _, _ := unstructured.NestedString(obj, "spec", "scope")
	shortNames, _, _ := unstructured.NestedStringSlice(obj, "spec", "names", "shortNames")
	rawVersions, _, _ := unstructured.NestedSlice(obj, "spec", "versions")

	crdVersions := make([]crdVersion, 0, len(rawVersions))
	versions := make([]string, 0, len(rawVersions))
	for _, item := range rawVersions {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		v := crdVersion{
			name:               strField(m, "name"),
			served:             boolField(m, "served"),
			deprecated:         boolField(m, "deprecated"),
			deprecationWarning: strField(m, "deprecationWarning"),
		}
		crdVersions = append(crdVersions, v)
		if v.served {
			n := v.name
			if v.deprecated {
				n += "!"
			}
			versions = append(versions, n)
		}
	}
	if len(versions) == 0 {
		slog.Warn("Unable to assert CRD versions", slogs.FQN, raw.GetName())
	}

	ns := raw.GetNamespace()
	if ns == "" {
		ns = client.ClusterScope
	}
	r.ID = client.FQN(ns, raw.GetName())
	r.Fields = model1.Fields{
		plural,
		group,
		kind,
		naStrings(versions),
		scope,
		naStrings(shortNames),
		mapToStr(raw.GetLabels()),
		AsStatus(c.diagnose(raw.GetName(), crdVersions)),
		ToAge(raw.GetCreationTimestamp()),
	}
	stashAge(r, raw.GetCreationTimestamp())

	return nil
}

func strField(m map[string]any, key string) string {
	s, _ := m[key].(string)
	return s
}

func boolField(m map[string]any, key string) bool {
	b, _ := m[key].(bool)
	return b
}

func (CustomResourceDefinition) diagnose(n string, vv []crdVersion) error {
	if len(vv) == 0 {
		return fmt.Errorf("unable to assert CRD servers versions for %s", n)
	}

	var (
		ee     []error
		served bool
	)
	for _, v := range vv {
		if v.served {
			served = true
		}
		if v.deprecated {
			if v.deprecationWarning != "" {
				ee = append(ee, errors.New(v.deprecationWarning))
			} else {
				ee = append(ee, fmt.Errorf("%s[%s] is deprecated", n, v.name))
			}
		}
	}
	if !served {
		ee = append(ee, fmt.Errorf("CRD %s is no longer served by the api server", n))
	}

	if len(ee) == 0 {
		return nil
	}
	errs := make([]string, 0, len(ee))
	for _, e := range ee {
		errs = append(errs, e.Error())
	}

	return errors.New(strings.Join(errs, " - "))
}
