// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"

	"github.com/bl4ko/k9s/internal/client"
	"github.com/bl4ko/k9s/internal/ext/argocd"
	"github.com/bl4ko/k9s/internal/ui"
)

type ArgoApplicationSet struct {
	ResourceViewer
}

func NewArgoApplicationSet(gvr *client.GVR) ResourceViewer {
	s := &ArgoApplicationSet{
		ResourceViewer: NewBrowser(gvr),
	}
	s.GetTable().SetEnterFn(s.showOwnedApps)
	return s
}

func (s *ArgoApplicationSet) Init(ctx context.Context) error {
	if err := s.ResourceViewer.Init(ctx); err != nil {
		return err
	}
	applyDefaultAllNS(s.ResourceViewer)
	return nil
}

func (s *ArgoApplicationSet) showOwnedApps(app *App, _ ui.Tabular, _ *client.GVR, path string) {
	if path == "" {
		return
	}
	_, name := client.Namespaced(path)
	v := NewArgoApplication(argocd.AppGVR).(*ArgoApplication)
	v.ownerSet = name
	v.GetTable().Extras = "appset:" + name
	if err := app.inject(v, false); err != nil {
		app.Flash().Err(err)
	}
}

func (*ArgoApplicationSet) ExtraHints() map[string]string {
	return map[string]string{
		"Owned Applications": "enter",
	}
}

type ArgoAppProject struct {
	ResourceViewer
}

func NewArgoAppProject(gvr *client.GVR) ResourceViewer {
	p := &ArgoAppProject{
		ResourceViewer: NewBrowser(gvr),
	}
	p.GetTable().SetEnterFn(p.showProjectApps)
	return p
}

func (p *ArgoAppProject) Init(ctx context.Context) error {
	if err := p.ResourceViewer.Init(ctx); err != nil {
		return err
	}
	applyDefaultAllNS(p.ResourceViewer)
	return nil
}

func (p *ArgoAppProject) showProjectApps(app *App, _ ui.Tabular, _ *client.GVR, path string) {
	if path == "" {
		return
	}
	_, name := client.Namespaced(path)
	v := NewArgoApplication(argocd.AppGVR).(*ArgoApplication)
	v.projectName = name
	v.GetTable().Extras = "project:" + name
	if err := app.inject(v, false); err != nil {
		app.Flash().Err(err)
	}
}

func (*ArgoAppProject) ExtraHints() map[string]string {
	return map[string]string{
		"Project Applications": "enter",
	}
}
