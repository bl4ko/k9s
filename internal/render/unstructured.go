// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bl4ko/k9s/internal/client"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func metaFQN(ns, name string) string {
	if ns == "" {
		return client.FQN(client.ClusterScope, name)
	}
	return client.FQN(ns, name)
}

func strField(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	s, _ := m[key].(string)
	return s
}

func boolField(m map[string]any, key string) bool {
	if m == nil {
		return false
	}
	b, _ := m[key].(bool)
	return b
}

func mapField(m map[string]any, key string) map[string]any {
	if m == nil {
		return nil
	}
	sub, _ := m[key].(map[string]any)
	return sub
}

func sliceField(m map[string]any, key string) []any {
	if m == nil {
		return nil
	}
	s, _ := m[key].([]any)
	return s
}

func nestedMap(m map[string]any, keys ...string) map[string]any {
	cur := m
	for _, k := range keys {
		cur = mapField(cur, k)
		if cur == nil {
			return nil
		}
	}
	return cur
}

func int64Field(m map[string]any, key string) (int64, bool) {
	if m == nil {
		return 0, false
	}
	switch v := m[key].(type) {
	case int64:
		return v, true
	case int32:
		return int64(v), true
	case int:
		return int64(v), true
	case float64:
		return int64(v), true
	default:
		return 0, false
	}
}

func int32Field(m map[string]any, key string) (int32, bool) {
	v, ok := int64Field(m, key)
	return int32(v), ok
}

func intOrStringField(m map[string]any, key string) (string, bool) {
	if m == nil {
		return "", false
	}
	switch v := m[key].(type) {
	case int64:
		return strconv.FormatInt(v, 10), true
	case int32:
		return strconv.FormatInt(int64(v), 10), true
	case int:
		return strconv.Itoa(v), true
	case float64:
		return strconv.FormatInt(int64(v), 10), true
	case string:
		return v, true
	default:
		return "", false
	}
}

func strSliceField(m map[string]any, key string) []string {
	raw := sliceField(m, key)
	if len(raw) == 0 {
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func anyMapToStr(m map[string]any) string {
	if len(m) == 0 {
		return ""
	}
	if len(m) == 1 {
		for k, v := range m {
			s, _ := v.(string)
			return k + "=" + s
		}
	}

	kk := make([]string, 0, len(m))
	n := len(m) - 1
	for k, v := range m {
		kk = append(kk, k)
		s, _ := v.(string)
		n += len(k) + 1 + len(s)
	}
	slices.Sort(kk)

	var b strings.Builder
	b.Grow(n)
	for i, k := range kk {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(k)
		b.WriteByte('=')
		if s, ok := m[k].(string); ok {
			b.WriteString(s)
		}
	}
	return b.String()
}

func rawLabelsStr(raw *unstructured.Unstructured) string {
	return anyMapToStr(nestedMap(raw.Object, "metadata", "labels"))
}

func rfc3339Time(s string) (metav1.Time, bool) {
	if s == "" {
		return metav1.Time{}, false
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return metav1.Time{}, false
	}
	return metav1.Time{Time: t}, true
}

func parseQuantityOrZero(s string) resource.Quantity {
	if s == "" {
		return resource.Quantity{}
	}
	q, err := resource.ParseQuantity(s)
	if err != nil {
		return resource.Quantity{}
	}
	return q
}

func unstructuredLabelSelector(selMap map[string]any) *metav1.LabelSelector {
	if selMap == nil {
		return nil
	}
	sel := &metav1.LabelSelector{}
	if ml := mapField(selMap, "matchLabels"); len(ml) > 0 {
		sel.MatchLabels = make(map[string]string, len(ml))
		for k, v := range ml {
			if s, ok := v.(string); ok {
				sel.MatchLabels[k] = s
			}
		}
	}
	if me := sliceField(selMap, "matchExpressions"); len(me) > 0 {
		sel.MatchExpressions = make([]metav1.LabelSelectorRequirement, 0, len(me))
		for _, item := range me {
			rm, ok := item.(map[string]any)
			if !ok {
				continue
			}
			sel.MatchExpressions = append(sel.MatchExpressions, metav1.LabelSelectorRequirement{
				Key:      strField(rm, "key"),
				Operator: metav1.LabelSelectorOperator(strField(rm, "operator")),
				Values:   strSliceField(rm, "values"),
			})
		}
	}
	return sel
}

func unstructuredJobSelector(spec map[string]any) string {
	selMap := mapField(spec, "selector")
	if selMap == nil {
		return MissingValue
	}
	if ml := mapField(selMap, "matchLabels"); len(ml) > 0 {
		return anyMapToStr(ml)
	}
	me := sliceField(selMap, "matchExpressions")
	if len(me) == 0 {
		return ""
	}
	ss := make([]string, 0, len(me))
	for _, item := range me {
		rm, ok := item.(map[string]any)
		if !ok {
			continue
		}
		req := metav1.LabelSelectorRequirement{
			Key:      strField(rm, "key"),
			Operator: metav1.LabelSelectorOperator(strField(rm, "operator")),
			Values:   strSliceField(rm, "values"),
		}
		ss = append(ss, req.String())
	}
	return strings.Join(ss, " ")
}

func unstructuredContainerNamesAndImages(podSpec map[string]any, includeInit bool) (names, images []string) {
	var initCos []any
	if includeInit {
		initCos = sliceField(podSpec, "initContainers")
	}
	cos := sliceField(podSpec, "containers")
	total := len(initCos) + len(cos)
	if total == 0 {
		return nil, nil
	}
	names = make([]string, 0, total)
	images = make([]string, 0, total)
	for _, item := range initCos {
		if cm, ok := item.(map[string]any); ok {
			names = append(names, strField(cm, "name"))
			images = append(images, strField(cm, "image"))
		}
	}
	for _, item := range cos {
		if cm, ok := item.(map[string]any); ok {
			names = append(names, strField(cm, "name"))
			images = append(images, strField(cm, "image"))
		}
	}
	return names, images
}
