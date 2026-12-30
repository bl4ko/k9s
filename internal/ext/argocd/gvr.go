// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package argocd

import (
	"github.com/bl4ko/k9s/internal/client"
	"github.com/bl4ko/k9s/internal/dao"
	"github.com/bl4ko/k9s/internal/ext"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const ExtensionName = "argocd"

var (
	AppGVR       = client.NewGVR("argoproj.io/v1alpha1/applications")
	AppSetGVR    = client.NewGVR("argoproj.io/v1alpha1/applicationsets")
	AppProjGVR   = client.NewGVR("argoproj.io/v1alpha1/appprojects")
	ResourcesGVR = client.NewGVR("argocd-resources")
	HistoryGVR   = client.NewGVR("argocd-history")
)

func Register() {
	ext.Register(ext.Extension{
		Name:         ExtensionName,
		RequiredCRDs: []*client.GVR{AppGVR},
		Resources: []ext.Resource{
			{
				GVR:      AppGVR,
				Aliases:  []string{"argo", "app", "apps"},
				NewDAO:   func() dao.Accessor { return new(ApplicationDAO) },
				Renderer: new(ApplicationRenderer),
			},
			{
				GVR:      AppSetGVR,
				Aliases:  []string{"appset", "appsets"},
				NewDAO:   func() dao.Accessor { return new(ApplicationSetDAO) },
				Renderer: new(ApplicationSetRenderer),
			},
			{
				GVR:      AppProjGVR,
				Aliases:  []string{"appproj", "appprojs"},
				NewDAO:   func() dao.Accessor { return new(AppProjectDAO) },
				Renderer: new(AppProjectRenderer),
			},
			{
				GVR:     ResourcesGVR,
				Virtual: true,
				Meta: &metav1.APIResource{
					Name:         "argocd-resources",
					Kind:         "ManagedResources",
					SingularName: "argocd-resource",
					Namespaced:   true,
					Verbs:        []string{"get", "list"},
				},
				NewDAO:   func() dao.Accessor { return new(ManagedResourceDAO) },
				Renderer: new(ManagedResourceRenderer),
			},
			{
				GVR:     HistoryGVR,
				Virtual: true,
				Meta: &metav1.APIResource{
					Name:         "argocd-history",
					Kind:         "SyncHistory",
					SingularName: "argocd-history",
					Namespaced:   true,
					Verbs:        []string{"get", "list"},
				},
				NewDAO:   func() dao.Accessor { return new(SyncHistoryDAO) },
				Renderer: new(SyncHistoryRenderer),
			},
		},
	})
}
