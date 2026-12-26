// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package helm

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/bl4ko/k9s/internal/client"
	"github.com/bl4ko/k9s/internal/config"
	"github.com/bl4ko/k9s/internal/model1"
	"github.com/bl4ko/k9s/internal/render"
	"github.com/bl4ko/k9s/internal/slogs"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

type ReleaseTime struct {
	time.Time
}

func (t *ReleaseTime) UnmarshalJSON(b []byte) error {
	if len(b) == 0 || string(b) == "null" || string(b) == `""` {
		t.Time = time.Time{}
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	if s == "" {
		t.Time = time.Time{}
		return nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return err
	}
	t.Time = parsed
	return nil
}

type ReleaseInfo struct {
	LastDeployed ReleaseTime `json:"last_deployed,omitempty"`
	Description  string      `json:"description,omitempty"`
	Status       string      `json:"status,omitempty"`
	Notes        string      `json:"notes,omitempty"`
}

type ChartMetadata struct {
	Name       string `json:"name,omitempty"`
	Version    string `json:"version,omitempty"`
	AppVersion string `json:"appVersion,omitempty"`
}

type ChartData struct {
	Metadata *ChartMetadata `json:"metadata,omitempty"`
	Values   map[string]any `json:"values,omitempty"`
}

type Release struct {
	Name      string         `json:"name,omitempty"`
	Namespace string         `json:"namespace,omitempty"`
	Version   int            `json:"version,omitempty"`
	Info      *ReleaseInfo   `json:"info,omitempty"`
	Chart     *ChartData     `json:"chart,omitempty"`
	Config    map[string]any `json:"config,omitempty"`
	Manifest  string         `json:"manifest,omitempty"`
}

// Chart renders a helm chart to screen.
type Chart struct{}

// IsGeneric identifies a generic handler.
func (Chart) IsGeneric() bool {
	return false
}

func (Chart) SetViewSetting(*config.ViewSetting) {}

// ColorerFunc colors a resource row.
func (Chart) ColorerFunc() model1.ColorerFunc {
	return model1.DefaultColorer
}

// Header returns a header row.
func (Chart) Header(_ string) model1.Header {
	return model1.Header{
		model1.HeaderColumn{Name: "NAMESPACE"},
		model1.HeaderColumn{Name: "NAME"},
		model1.HeaderColumn{Name: "REVISION"},
		model1.HeaderColumn{Name: "STATUS"},
		model1.HeaderColumn{Name: "CHART"},
		model1.HeaderColumn{Name: "APP VERSION"},
		model1.HeaderColumn{Name: "VALID", Attrs: model1.Attrs{Wide: true}},
		model1.HeaderColumn{Name: "AGE", Attrs: model1.Attrs{Time: true}},
	}
}

// Render renders a chart to screen.
func (c Chart) Render(o any, _ string, r *model1.Row) error {
	h, ok := o.(ReleaseRes)
	if !ok {
		return fmt.Errorf("expected ReleaseRes, but got %T", o)
	}

	var status, chartName, appVersion string
	var deployed time.Time
	if h.Release.Info != nil {
		status = h.Release.Info.Status
		deployed = h.Release.Info.LastDeployed.Time
	}
	if h.Release.Chart != nil && h.Release.Chart.Metadata != nil {
		chartName = h.Release.Chart.Metadata.Name + "-" + h.Release.Chart.Metadata.Version
		appVersion = h.Release.Chart.Metadata.AppVersion
	}

	r.ID = client.FQN(h.Release.Namespace, h.Release.Name)
	r.Fields = model1.Fields{
		h.Release.Namespace,
		h.Release.Name,
		strconv.Itoa(h.Release.Version),
		status,
		chartName,
		appVersion,
		render.AsStatus(c.diagnose(status)),
		render.ToAge(metav1.Time{Time: deployed}),
	}
	r.Age = deployed

	return nil
}

// Healthy checks component health.
func (c Chart) Healthy(_ context.Context, o any) error {
	h, ok := o.(*ReleaseRes)
	if !ok {
		slog.Error("Expected *ReleaseRes, but got", slogs.Type, fmt.Sprintf("%T", o))
		return fmt.Errorf("expected *ReleaseRes, but got %T", o)
	}
	if h.Release.Info == nil {
		return c.diagnose("")
	}
	return c.diagnose(h.Release.Info.Status)
}

func (Chart) diagnose(s string) error {
	if s != "deployed" {
		return fmt.Errorf("chart is in an invalid state")
	}

	return nil
}

// ReleaseRes represents a helm chart resource.
type ReleaseRes struct {
	Release *Release
}

// GetObjectKind returns a schema object.
func (ReleaseRes) GetObjectKind() schema.ObjectKind {
	return nil
}

// DeepCopyObject returns a container copy.
func (h ReleaseRes) DeepCopyObject() runtime.Object {
	return h
}
