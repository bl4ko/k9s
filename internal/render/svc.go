// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/bl4ko/k9s/internal/model1"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// Header returns a header row.
var defaultSVCHeader = model1.Header{
	model1.HeaderColumn{Name: colNamespace},
	model1.HeaderColumn{Name: colName},
	model1.HeaderColumn{Name: colType},
	model1.HeaderColumn{Name: "CLUSTER-IP"},
	model1.HeaderColumn{Name: "EXTERNAL-IP"},
	model1.HeaderColumn{Name: colSelector, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colPorts, Attrs: model1.Attrs{Wide: false}},
	model1.HeaderColumn{Name: colLabels, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colValid, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colAge, Attrs: model1.Attrs{Time: true}},
}

// Service renders a K8s Service to screen.
type Service struct {
	Base
}

// Header returns a header row.
func (s Service) Header(_ string) model1.Header {
	return s.doHeader(defaultSVCHeader)
}

// Render renders a K8s resource to screen.
func (s Service) Render(o any, _ string, row *model1.Row) error {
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
	cols, err := s.specs.realize(raw, defaultSVCHeader, row)
	cols.hydrateRow(row)

	return err
}

func (s Service) defaultRow(raw *unstructured.Unstructured, r *model1.Row) error {
	spec := mapField(raw.Object, "spec")
	stMap := mapField(raw.Object, "status")
	svcType := v1.ServiceType(strField(spec, "type"))

	ns, name := raw.GetNamespace(), raw.GetName()
	ts := raw.GetCreationTimestamp()

	r.ID = metaFQN(ns, name)
	r.Fields = model1.Fields{
		ns,
		name,
		string(svcType),
		toIP(strField(spec, "clusterIP")),
		toIPs(svcType, getSvcExtIPS(svcType, spec, stMap)),
		anyMapToStr(mapField(spec, "selector")),
		unstructuredSvcPorts(sliceField(spec, "ports")),
		rawLabelsStr(raw),
		AsStatus(s.diagnose()),
		ToAge(ts),
	}
	stashAge(r, ts)

	return nil
}

func (Service) diagnose() error {
	return nil
}

// ----------------------------------------------------------------------------
// Helpers...

func toIP(ip string) string {
	if ip == "" || ip == "None" {
		return ""
	}
	return ip
}

func getSvcExtIPS(svcType v1.ServiceType, spec, stMap map[string]any) []string {
	switch svcType {
	case v1.ServiceTypeNodePort, v1.ServiceTypeClusterIP:
		return strSliceField(spec, "externalIPs")
	case v1.ServiceTypeLoadBalancer:
		lbIps := lbIngressIP(nestedMap(stMap, "loadBalancer"))
		extIPs := strSliceField(spec, "externalIPs")
		if len(extIPs) > 0 {
			if lbIps != "" {
				results := make([]string, 0, 1+len(extIPs))
				results = append(results, lbIps)
				return append(results, extIPs...)
			}
			return extIPs
		}
		if lbIps != "" {
			return []string{lbIps}
		}
	case v1.ServiceTypeExternalName:
		return []string{strField(spec, "externalName")}
	}

	return nil
}

func lbIngressIP(lb map[string]any) string {
	ingress := sliceField(lb, "ingress")
	if len(ingress) == 0 {
		return ""
	}
	result := make([]string, 0, len(ingress))
	for _, item := range ingress {
		im, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if ip := strField(im, "ip"); ip != "" {
			result = append(result, ip)
		} else if host := strField(im, "hostname"); host != "" {
			result = append(result, host)
		}
	}

	return strings.Join(result, ",")
}

func toIPs(svcType v1.ServiceType, ips []string) string {
	if len(ips) == 0 {
		if svcType == v1.ServiceTypeLoadBalancer {
			return "<pending>"
		}
		return ""
	}
	if len(ips) == 1 {
		return ips[0]
	}
	slices.Sort(ips)

	return strings.Join(ips, ",")
}

func unstructuredSvcPorts(pp []any) string {
	if len(pp) == 0 {
		return ""
	}
	var b strings.Builder
	b.Grow(len(pp) * 16)
	for i, item := range pp {
		pm, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if i > 0 {
			b.WriteByte(' ')
		}
		if name := strField(pm, "name"); name != "" {
			b.WriteString(name)
			b.WriteByte(':')
		}
		port, _ := int64Field(pm, "port")
		nodePort, _ := int64Field(pm, "nodePort")
		b.WriteString(strconv.FormatInt(port, 10))
		b.WriteString("►")
		b.WriteString(strconv.FormatInt(nodePort, 10))
		if proto := strField(pm, "protocol"); proto != "TCP" {
			b.WriteString("╱")
			b.WriteString(proto)
		}
	}

	return b.String()
}

// ToPorts returns service ports as a string.
func ToPorts(pp []v1.ServicePort) string {
	ports := make([]string, len(pp))
	for i, p := range pp {
		if p.Name != "" {
			ports[i] = p.Name + ":"
		}
		ports[i] += strconv.Itoa(int(p.Port)) +
			"►" +
			strconv.Itoa(int(p.NodePort))
		if p.Protocol != "TCP" {
			ports[i] += "╱" + string(p.Protocol)
		}
	}

	return strings.Join(ports, " ")
}
