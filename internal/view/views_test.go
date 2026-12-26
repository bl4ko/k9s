// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view_test

import (
	"context"
	"testing"

	"github.com/bl4ko/k9s/internal"
	"github.com/bl4ko/k9s/internal/client"
	"github.com/bl4ko/k9s/internal/config/mock"
	"github.com/bl4ko/k9s/internal/dao"
	"github.com/bl4ko/k9s/internal/model"
	"github.com/bl4ko/k9s/internal/view"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func init() {
	metas := []struct {
		gvr        string
		name       string
		singular   string
		kind       string
		namespaced bool
	}{
		{client.PodGVR.String(), "pods", "pod", "Pods", true},
		{client.NsGVR.String(), "namespaces", "namespace", "Namespaces", true},
		{client.SvcGVR.String(), "services", "service", "Services", true},
		{client.SecGVR.String(), "secrets", "secret", "Secrets", true},
		{client.PcGVR.String(), "priorityclasses", "priorityclass", "PriorityClass", false},
		{client.CmGVR.String(), "configmaps", "configmap", "ConfigMaps", true},
		{client.RefGVR.String(), "references", "reference", "References", true},
		{client.AliGVR.String(), "aliases", "alias", "Aliases", true},
		{client.CoGVR.String(), "containers", "container", "Containers", true},
		{client.CtGVR.String(), "contexts", "context", "Contexts", true},
		{"subjects", "subjects", "subject", "Subjects", true},
		{client.RbacGVR.String(), "rbacs", "rbac", "Rbac", true},
		{client.PfGVR.String(), "portforwards", "portforward", "PortForwards", true},
		{client.StsGVR.String(), "statefulsets", "statefulset", "StatefulSets", true},
		{client.DsGVR.String(), "daemonsets", "daemonset", "DaemonSets", true},
		{client.DpGVR.String(), "deployments", "deployment", "Deployments", true},
		{client.PvcGVR.String(), "persistentvolumeclaims", "persistentvolumeclaim", "PersistentVolumeClaims", true},
	}
	for _, m := range metas {
		dao.MetaAccess.RegisterMeta(m.gvr, &metav1.APIResource{
			Name:         m.name,
			SingularName: m.singular,
			Namespaced:   m.namespaced,
			Kind:         m.kind,
			Verbs:        []string{"get", "list", "watch", "delete"},
			Categories:   []string{"k9s"},
		})
	}
}

func TestResourceViewsInit(t *testing.T) {
	type initView interface {
		Init(context.Context) error
		Name() string
		Hints() model.MenuHints
	}

	uu := map[string]struct {
		v    initView
		name string
	}{
		"configmap":     {view.NewConfigMap(client.CmGVR), "ConfigMaps"},
		"container":     {view.NewContainer(client.CoGVR), "Containers"},
		"context":       {view.NewContext(client.CtGVR), "Contexts"},
		"daemonset":     {view.NewDaemonSet(client.DsGVR), "DaemonSets"},
		"deployment":    {view.NewDeploy(client.DpGVR), "Deployments"},
		"namespace":     {view.NewNamespace(client.NsGVR), "Namespaces"},
		"pod":           {view.NewPod(client.PodGVR), "Pods"},
		"portforward":   {view.NewPortForward(client.PfGVR), "PortForwards"},
		"priorityclass": {view.NewPriorityClass(client.PcGVR), "PriorityClass"},
		"pvc":           {view.NewPersistentVolumeClaim(client.PvcGVR), "PersistentVolumeClaims"},
		"rbac":          {view.NewRbac(client.RbacGVR), "Rbac"},
		"reference":     {view.NewReference(client.RefGVR), "References"},
		"secret":        {view.NewSecret(client.SecGVR), "Secrets"},
		"service":       {view.NewService(client.SvcGVR), "Services"},
		"statefulset":   {view.NewStatefulSet(client.StsGVR), "StatefulSets"},
	}

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			require.NoError(t, u.v.Init(makeCtx(t)))
			assert.Equal(t, u.name, u.v.Name())
			assert.NotEmpty(t, u.v.Hints())
		})
	}
}

func makeCtx(t testing.TB) context.Context {
	cfg := mock.NewMockConfig(t)
	return context.WithValue(context.Background(), internal.KeyApp, view.NewApp(cfg))
}
