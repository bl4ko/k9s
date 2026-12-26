// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"

	"github.com/bl4ko/k9s/internal/client"
	"github.com/bl4ko/k9s/internal/config"
	"github.com/bl4ko/k9s/internal/model1"
	"github.com/bl4ko/k9s/internal/slogs"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	mv1beta1 "k8s.io/metrics/pkg/apis/metrics/v1beta1"
)

const (
	labelNodeRolePrefix = "node-role.kubernetes.io/"
	labelNodeRoleSuffix = "kubernetes.io/role"
)

var (
	cordonErr   = errors.New("node is cordoned")
	notReadyErr = errors.New("node is not ready")
)

var defaultNOHeader = model1.Header{
	model1.HeaderColumn{Name: colName},
	model1.HeaderColumn{Name: colStatus},
	model1.HeaderColumn{Name: "ROLE"},
	model1.HeaderColumn{Name: "ARCH", Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: "TAINTS"},
	model1.HeaderColumn{Name: colVersion},
	model1.HeaderColumn{Name: "OS-IMAGE", Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: "KERNEL", Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: "INTERNAL-IP", Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: "EXTERNAL-IP", Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: "PODS", Attrs: model1.Attrs{Align: tview.AlignRight}},
	model1.HeaderColumn{Name: colCPU, Attrs: model1.Attrs{Align: tview.AlignRight, MX: true}},
	model1.HeaderColumn{Name: "CPU/A", Attrs: model1.Attrs{Align: tview.AlignRight, MX: true}},
	model1.HeaderColumn{Name: "%CPU", Attrs: model1.Attrs{Align: tview.AlignRight, MX: true}},
	model1.HeaderColumn{Name: colMEM, Attrs: model1.Attrs{Align: tview.AlignRight, MX: true}},
	model1.HeaderColumn{Name: "MEM/A", Attrs: model1.Attrs{Align: tview.AlignRight, MX: true}},
	model1.HeaderColumn{Name: "%MEM", Attrs: model1.Attrs{Align: tview.AlignRight, MX: true}},
	model1.HeaderColumn{Name: "GPU/A", Attrs: model1.Attrs{Align: tview.AlignRight, MX: true}},
	model1.HeaderColumn{Name: "GPU/C", Attrs: model1.Attrs{Align: tview.AlignRight, MX: true}},
	model1.HeaderColumn{Name: "SH-GPU/A", Attrs: model1.Attrs{Align: tview.AlignRight, MX: true}},
	model1.HeaderColumn{Name: "SH-GPU/C", Attrs: model1.Attrs{Align: tview.AlignRight, MX: true}},
	model1.HeaderColumn{Name: colLabels, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colValid, Attrs: model1.Attrs{Wide: true}},
	model1.HeaderColumn{Name: colAge, Attrs: model1.Attrs{Time: true}},
}

// Node renders a K8s Node to screen.
type Node struct {
	Base
}

// ColorerFunc colors a resource row.
func (*Node) ColorerFunc() model1.ColorerFunc {
	return func(ns string, h model1.Header, re *model1.RowEvent) tcell.Color {
		c := model1.DefaultColorer(ns, h, re)

		idx, ok := h.IndexOf("VALID", true)
		if !ok {
			return c
		}
		if strings.TrimSpace(re.Row.Fields[idx]) == cordonErr.Error() {
			c = model1.PendingColor
		}

		return c
	}
}

// Header returns a header row.
func (n Node) Header(_ string) model1.Header {
	return n.doHeader(defaultNOHeader)
}

// Render renders a K8s resource to screen.
func (n Node) Render(o any, _ string, row *model1.Row) error {
	nwm, ok := o.(*NodeWithMetrics)
	if !ok {
		return fmt.Errorf("expected NodeWithMetrics, but got %T", o)
	}
	if err := n.defaultRow(nwm, row); err != nil {
		return err
	}
	if n.specs.isEmpty() {
		return nil
	}

	cols, err := n.specs.realize(nwm.Raw, defaultNOHeader, row)
	cols.hydrateRow(row)

	return err
}

func (n Node) defaultRow(nwm *NodeWithMetrics, r *model1.Row) error {
	obj := nwm.Raw.Object
	spec := mapField(obj, "spec")
	stMap := mapField(obj, "status")
	nodeInfo := mapField(stMap, "nodeInfo")
	labelsMap := nestedMap(obj, "metadata", "labels")

	iIP, eIP := nodeIPs(sliceField(stMap, "addresses"))
	iIP, eIP = missing(iIP), missing(eIP)

	c, a := gatherNodeMXAny(stMap, nwm.MX)

	statuses := nodeStatuses(sliceField(stMap, "conditions"), boolField(spec, "unschedulable"))
	if len(statuses) > 1 {
		slices.Sort(statuses)
	}
	roles := nodeRoles(labelsMap)
	if len(roles) > 1 {
		slices.Sort(roles)
	}

	podCount := strconv.Itoa(nwm.PodCount)
	if nwm.PodCount == -1 {
		podCount = NAValue
	}

	name := nwm.Raw.GetName()
	ts := nwm.Raw.GetCreationTimestamp()

	r.ID = client.FQN("", name)
	r.Fields = model1.Fields{
		name,
		strings.Join(statuses, ","),
		strings.Join(roles, ","),
		strField(nodeInfo, "architecture"),
		strconv.Itoa(len(sliceField(spec, "taints"))),
		strField(nodeInfo, "kubeletVersion"),
		strField(nodeInfo, "osImage"),
		strField(nodeInfo, "kernelVersion"),
		iIP,
		eIP,
		podCount,
		toMc(c.cpu),
		toMc(a.cpu),
		client.ToPercentageStr(c.cpu, a.cpu),
		toMi(c.mem),
		toMi(a.mem),
		client.ToPercentageStr(c.mem, a.mem),
		toMu(a.gpu),
		toMu(c.gpu),
		toMu(a.gpuShared),
		toMu(c.gpuShared),
		anyMapToStr(labelsMap),
		AsStatus(n.diagnose(statuses)),
		ToAge(ts),
	}
	stashAge(r, ts)

	return nil
}

// Healthy checks component health.
func (n Node) Healthy(_ context.Context, o any) error {
	nwm, ok := o.(*NodeWithMetrics)
	if !ok {
		slog.Error("Expected *NodeWithMetrics", slogs.Type, fmt.Sprintf("%T", o))
		return nil
	}
	spec := mapField(nwm.Raw.Object, "spec")
	stMap := mapField(nwm.Raw.Object, "status")
	ss := nodeStatuses(sliceField(stMap, "conditions"), boolField(spec, "unschedulable"))

	return n.diagnose(ss)
}

func (Node) diagnose(ss []string) error {
	if len(ss) == 0 {
		return nil
	}

	var (
		ready    bool
		cordoned bool
	)
	for _, s := range ss {
		if s == "" {
			continue
		}
		if s == "SchedulingDisabled" {
			cordoned = true
		}
		if s == "Ready" {
			ready = true
		}
	}

	if !ready {
		return notReadyErr
	}
	if cordoned {
		return cordonErr
	}

	return nil
}

// ----------------------------------------------------------------------------
// Helpers...

// NodeWithMetrics represents a node with its associated metrics.
type NodeWithMetrics struct {
	Raw      *unstructured.Unstructured
	MX       *mv1beta1.NodeMetrics
	PodCount int
}

// GetObjectKind returns a schema object.
func (*NodeWithMetrics) GetObjectKind() schema.ObjectKind {
	return nil
}

// DeepCopyObject returns a container copy.
func (n *NodeWithMetrics) DeepCopyObject() runtime.Object {
	return n
}

type metric struct {
	cpu, mem       int64
	lcpu, lmem     int64
	gpu, gpuShared int64
	lgpu           int64
}

func gatherNodeMXAny(stMap map[string]any, mx *mv1beta1.NodeMetrics) (c, a metric) {
	alloc := mapField(stMap, "allocatable")
	capMap := mapField(stMap, "capacity")

	cpuQ := parseQuantityOrZero(strField(alloc, string(v1.ResourceCPU)))
	memQ := parseQuantityOrZero(strField(alloc, string(v1.ResourceMemory)))
	a.cpu = cpuQ.MilliValue()
	a.mem = memQ.Value()
	if mx != nil {
		c.cpu = mx.Usage.Cpu().MilliValue()
		c.mem = mx.Usage.Memory().Value()
	}

	a.gpu, a.gpuShared = extractNodeGPUAny(alloc)
	c.gpu, c.gpuShared = extractNodeGPUAny(capMap)

	return
}

func extractNodeGPUAny(rl map[string]any) (main, shared int64) {
	if len(rl) == 0 {
		return 0, 0
	}
	for _, v := range config.KnownGPUVendors {
		if raw, ok := rl[v]; ok {
			if s, ok := raw.(string); ok {
				q := parseQuantityOrZero(s)
				if strings.HasSuffix(v, "shared") {
					shared = q.Value()
				} else {
					main = q.Value()
				}
			}
		}
	}

	return main, shared
}

func gatherNodeMX(no *v1.Node, mx *mv1beta1.NodeMetrics) (c, a metric) {
	a.cpu = no.Status.Allocatable.Cpu().MilliValue()
	a.mem = no.Status.Allocatable.Memory().Value()
	if mx != nil {
		c.cpu = mx.Usage.Cpu().MilliValue()
		c.mem = mx.Usage.Memory().Value()
	}

	if gpu, gpuShared := extractNodeGPU(no.Status.Allocatable); gpu != nil || gpuShared != nil {
		if gpu != nil {
			a.gpu = gpu.Value()
		}
		if gpuShared != nil {
			a.gpuShared = gpuShared.Value()
		}
	}
	if gpu, gpuShared := extractNodeGPU(no.Status.Capacity); gpu != nil || gpuShared != nil {
		if gpu != nil {
			c.gpu = gpu.Value()
		}
		if gpuShared != nil {
			c.gpuShared = gpuShared.Value()
		}
	}

	return
}

func extractNodeGPU(rl v1.ResourceList) (main, shared *resource.Quantity) {
	for _, v := range config.KnownGPUVendors {
		if q, ok := rl[v1.ResourceName(v)]; ok {
			if strings.HasSuffix(v, "shared") {
				shared = &q
			} else {
				main = &q
			}
		}
	}

	return
}

func nodeRoles(labels map[string]any) []string {
	var res []string
	for k, raw := range labels {
		switch {
		case strings.HasPrefix(k, labelNodeRolePrefix):
			if role := strings.TrimPrefix(k, labelNodeRolePrefix); role != "" {
				res = append(res, role)
			}
		case strings.HasSuffix(k, labelNodeRoleSuffix):
			if v, _ := raw.(string); v != "" {
				res = append(res, v)
			}
		}
		if len(res) >= 10 {
			break
		}
	}
	if len(res) == 0 {
		return []string{MissingValue}
	}
	return res
}

func nodeIPs(addrs []any) (iIP, eIP string) {
	for _, item := range addrs {
		am, ok := item.(map[string]any)
		if !ok {
			continue
		}
		switch v1.NodeAddressType(strField(am, "type")) {
		case v1.NodeExternalIP:
			eIP = strField(am, "address")
		case v1.NodeInternalIP:
			iIP = strField(am, "address")
		}
	}

	return
}

func nodeStatuses(conds []any, exempt bool) []string {
	res := make([]string, 0, 2)
	var readyStatus string
	var hasReady bool
	for _, item := range conds {
		cm, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if v1.NodeConditionType(strField(cm, "type")) == v1.NodeReady {
			readyStatus = strField(cm, "status")
			hasReady = true
		}
	}
	if hasReady {
		if v1.ConditionStatus(readyStatus) != v1.ConditionTrue {
			res = append(res, "Not"+string(v1.NodeReady))
		} else {
			res = append(res, string(v1.NodeReady))
		}
	}
	if exempt {
		res = append(res, "SchedulingDisabled")
	}
	return res
}
