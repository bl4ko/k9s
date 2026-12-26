// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"
	"strings"

	"github.com/bl4ko/k9s/internal/model1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

var defaultNPHeader = model1.Header{
	model1.HeaderColumn{Name: colNamespace},
	model1.HeaderColumn{Name: colName},
	model1.HeaderColumn{Name: "POD-SELECTOR"},
	model1.HeaderColumn{Name: "ING-SELECTOR", Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: "ING-PORTS", Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: "ING-BLOCK", Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: "EGR-SELECTOR", Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: "EGR-PORTS", Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: "EGR-BLOCK", Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colLabels, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colValid, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colAge, Attrs: model1.Attrs{Time: true}},
}

// NetworkPolicy renders a K8s NetworkPolicy to screen.
type NetworkPolicy struct {
	Base
}

// Header returns a header row.
func (p NetworkPolicy) Header(_ string) model1.Header {
	return p.doHeader(defaultNPHeader)
}

// Render renders a K8s resource to screen.
func (p NetworkPolicy) Render(o any, _ string, row *model1.Row) error {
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

	cols, err := p.specs.realize(raw, defaultNPHeader, row)
	cols.hydrateRow(row)

	return err
}

func (NetworkPolicy) defaultRow(raw *unstructured.Unstructured, r *model1.Row) error {
	spec := mapField(raw.Object, "spec")

	ip, is, ib := npRules(sliceField(spec, "ingress"), "from")
	ep, es, eb := npRules(sliceField(spec, "egress"), "to")

	podSelMap := mapField(spec, "podSelector")
	var podSel string
	if ml := mapField(podSelMap, "matchLabels"); len(ml) > 0 {
		podSel = anyMapToStr(ml)
	}
	if me := sliceField(podSelMap, "matchExpressions"); len(me) > 0 {
		podSel += "::" + expAnyToStr(me)
	}

	ns, name := raw.GetNamespace(), raw.GetName()
	ts := raw.GetCreationTimestamp()

	r.ID = metaFQN(ns, name)
	r.Fields = model1.Fields{
		ns,
		name,
		podSel,
		is,
		ip,
		ib,
		es,
		ep,
		eb,
		rawLabelsStr(raw),
		"",
		ToAge(ts),
	}
	stashAge(r, ts)

	return nil
}

// Helpers...

func npRules(rules []any, peerKey string) (port, selector, block string) {
	var ports, sels, blocks []string
	for _, item := range rules {
		rm, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if p := portsAnyToStr(sliceField(rm, "ports")); p != "" {
			ports = append(ports, p)
		}
		ll, pp := peersAnyToStr(sliceField(rm, peerKey))
		if ll != "" {
			sels = append(sels, ll)
		}
		if pp != "" {
			blocks = append(blocks, pp)
		}
	}
	return strings.Join(ports, ","), strings.Join(sels, ","), strings.Join(blocks, ",")
}

func portsAnyToStr(pp []any) string {
	if len(pp) == 0 {
		return ""
	}
	ports := make([]string, 0, len(pp))
	for _, item := range pp {
		pm, ok := item.(map[string]any)
		if !ok {
			continue
		}
		proto := NAValue
		if p, ok := pm["protocol"].(string); ok {
			proto = p
		}
		port := NAValue
		if ps, ok := intOrStringField(pm, "port"); ok {
			port = ps
		}
		ports = append(ports, proto+":"+port)
	}
	return strings.Join(ports, ",")
}

func peersAnyToStr(pp []any) (selector, ip string) {
	if len(pp) == 0 {
		return "", ""
	}
	sels := make([]string, 0, len(pp))
	ips := make([]string, 0, len(pp))
	for _, item := range pp {
		pm, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if peer := renderPeerAny(pm); peer != "" {
			sels = append(sels, peer)
		}
		if ipBlock := mapField(pm, "ipBlock"); ipBlock != nil {
			if b := renderBlockAny(ipBlock); b != "" {
				ips = append(ips, b)
			}
		}
	}
	return strings.Join(sels, ","), strings.Join(ips, ",")
}

func renderBlockAny(b map[string]any) string {
	s := strField(b, "cidr")
	except := strSliceField(b, "except")
	if len(except) == 0 {
		return s
	}
	if len(except) > 2 {
		return s + "[" + strings.Join(except[:2], ",") + "...]"
	}
	return s + "[" + strings.Join(except, ",") + "]"
}

func renderPeerAny(pm map[string]any) string {
	var s string
	if ps := mapField(pm, "podSelector"); ps != nil {
		if m := anyMapToStr(mapField(ps, "matchLabels")); m != "" {
			s += "po:" + m
		}
		if e := expAnyToStr(sliceField(ps, "matchExpressions")); e != "" {
			s += "--" + e
		}
	}
	if ns := mapField(pm, "namespaceSelector"); ns != nil {
		if m := anyMapToStr(mapField(ns, "matchLabels")); m != "" {
			s += "ns:" + m
		}
		if e := expAnyToStr(sliceField(ns, "matchExpressions")); e != "" {
			s += "--" + e
		}
	}
	return s
}

func expAnyToStr(ee []any) string {
	if len(ee) == 0 {
		return ""
	}
	ss := make([]string, 0, len(ee))
	for _, item := range ee {
		em, ok := item.(map[string]any)
		if !ok {
			continue
		}
		ss = append(ss, strField(em, "key")+"-"+strField(em, "operator")+strings.Join(strSliceField(em, "values"), ","))
	}
	return strings.Join(ss, ",")
}
