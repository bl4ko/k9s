// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"fmt"
	"strings"

	"github.com/bl4ko/k9s/internal"
	"github.com/bl4ko/k9s/internal/client"
	"github.com/bl4ko/k9s/internal/dao"
	"github.com/bl4ko/k9s/internal/ext/argocd"
	"github.com/bl4ko/k9s/internal/model"
	"github.com/bl4ko/k9s/internal/ui"
	"github.com/bl4ko/k9s/internal/ui/dialog"
	"github.com/gdamore/tcell/v2"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

type ArgoManagedResources struct {
	ResourceViewer
}

func NewArgoManagedResources(gvr *client.GVR) ResourceViewer {
	r := &ArgoManagedResources{
		ResourceViewer: NewBrowser(gvr),
	}
	r.AddBindKeysFn(r.bindKeys)
	r.GetTable().SetEnterFn(r.enterResource)
	return r
}

func (r *ArgoManagedResources) bindKeys(aa *ui.KeyActions) {
	aa.Delete(ui.KeyD, ui.KeyY, ui.KeyE, tcell.KeyCtrlD)
	aa.Bulk(ui.KeyMap{
		ui.KeyD:      ui.NewKeyAction("Describe", r.describeLiveCmd, true),
		ui.KeyY:      ui.NewKeyAction("YAML", r.yamlLiveCmd, true),
		ui.KeyShiftD: ui.NewKeyAction("Diff", r.diffResourceCmd, true),
	})
	if !r.App().Config.IsReadOnly() {
		aa.Bulk(ui.KeyMap{
			ui.KeyS: ui.NewKeyAction("Selective Sync", r.selectiveSyncCmd, true),
			ui.KeyE: ui.NewKeyAction("Edit", r.editLiveCmd, true),
			tcell.KeyCtrlD: ui.NewKeyActionWithOpts("Delete", r.deleteLiveCmd, ui.ActionOpts{
				Visible:   true,
				Dangerous: true,
			}),
		})
	}
}

func (*ArgoManagedResources) ExtraHints() map[string]string {
	return map[string]string{
		"Open Live Resource": "enter",
	}
}

func (r *ArgoManagedResources) appFQN() string {
	ctx := r.GetTable().GetContext()
	if ctx != nil {
		if fqn, ok := ctx.Value(internal.KeyFQN).(string); ok && fqn != "" {
			return fqn
		}
	}
	return r.GetTable().Path
}

func parseManagedRowID(id string) (argocd.ManagedResourceObj, bool) {
	parts := strings.Split(id, "|")
	if len(parts) != 5 {
		return argocd.ManagedResourceObj{}, false
	}
	return argocd.ManagedResourceObj{
		Group:     parts[0],
		Version:   parts[1],
		Kind:      parts[2],
		Namespace: parts[3],
		Name:      parts[4],
	}, true
}

func (r *ArgoManagedResources) resolveSelected() (argocd.ManagedResourceObj, *client.GVR, string, error) {
	id := r.GetTable().GetSelectedItem()
	if id == "" {
		return argocd.ManagedResourceObj{}, nil, "", fmt.Errorf("no resource selected")
	}
	m, ok := parseManagedRowID(id)
	if !ok {
		return argocd.ManagedResourceObj{}, nil, "", fmt.Errorf("invalid resource id %q", id)
	}
	gv := schema.GroupVersion{Group: m.Group, Version: m.Version}
	gvr, namespaced, found := dao.MetaAccess.GVK2GVR(gv, m.Kind)
	if !found {
		return m, nil, "", fmt.Errorf("resource %s/%s (%s) not found in cluster", m.Group, m.Version, m.Kind)
	}
	fqn := m.Name
	if namespaced {
		fqn = client.FQN(m.Namespace, m.Name)
	}
	return m, gvr, fqn, nil
}

func (r *ArgoManagedResources) enterResource(app *App, _ ui.Tabular, _ *client.GVR, id string) {
	m, ok := parseManagedRowID(id)
	if !ok {
		return
	}
	if m.Group == "argoproj.io" && m.Kind == "Application" {
		childFQN := client.FQN(m.Namespace, m.Name)
		v := NewArgoManagedResources(argocd.ResourcesGVR)
		v.SetContextFn(func(ctx context.Context) context.Context {
			ctx = context.WithValue(ctx, internal.KeyFQN, childFQN)
			return context.WithValue(ctx, internal.KeyPath, childFQN)
		})
		if err := app.inject(v, false); err != nil {
			app.Flash().Err(err)
		}
		return
	}

	_, gvr, fqn, err := r.resolveSelected()
	if err != nil {
		app.Flash().Err(err)
		return
	}

	cmdStr := gvr.String()
	if m.Namespace != "" {
		cmdStr += " " + m.Namespace
	}
	app.gotoResource(cmdStr, fqn, false, true)
}

func (r *ArgoManagedResources) describeLiveCmd(evt *tcell.EventKey) *tcell.EventKey {
	_, gvr, fqn, err := r.resolveSelected()
	if err != nil {
		r.App().Flash().Err(err)
		return evt
	}
	v := NewLiveView(r.App(), describeAction, model.NewDescribe(gvr, fqn))
	if err := r.App().inject(v, false); err != nil {
		r.App().Flash().Err(err)
	}
	return nil
}

func (r *ArgoManagedResources) yamlLiveCmd(evt *tcell.EventKey) *tcell.EventKey {
	_, gvr, fqn, err := r.resolveSelected()
	if err != nil {
		r.App().Flash().Err(err)
		return evt
	}
	v := NewLiveView(r.App(), yamlAction, model.NewYAML(gvr, fqn))
	if err := r.App().inject(v, false); err != nil {
		r.App().Flash().Err(err)
	}
	return nil
}

func (r *ArgoManagedResources) editLiveCmd(evt *tcell.EventKey) *tcell.EventKey {
	_, gvr, fqn, err := r.resolveSelected()
	if err != nil {
		r.App().Flash().Err(err)
		return evt
	}
	r.Stop()
	defer r.Start()
	if err := editRes(r.App(), gvr, fqn); err != nil {
		r.App().Flash().Err(err)
	}
	return nil
}

func (r *ArgoManagedResources) deleteLiveCmd(evt *tcell.EventKey) *tcell.EventKey {
	m, gvr, fqn, err := r.resolveSelected()
	if err != nil {
		r.App().Flash().Err(err)
		return evt
	}
	styles := r.App().Styles.Dialog()
	msg := fmt.Sprintf("Delete live %s [yellow::b]%s[-::-]?", m.Kind, fqn)
	dialog.ShowDelete(&styles, r.App().Content.Pages, msg, func(prop *metav1.DeletionPropagation, force bool) {
		acc, err := dao.AccessorFor(r.App().factory, gvr)
		if err != nil {
			r.App().Flash().Err(err)
			return
		}
		nuker, ok := acc.(dao.Nuker)
		if !ok {
			r.App().Flash().Errf("Delete not supported for %s", gvr)
			return
		}
		grace := dao.DefaultGrace
		if force {
			grace = dao.ForceGrace
		}
		if err := nuker.Delete(context.Background(), fqn, prop, grace); err != nil {
			r.App().Flash().Err(err)
			return
		}
		r.App().Flash().Infof("Deleted %s %s", m.Kind, fqn)
	}, func() {})
	return nil
}

func (r *ArgoManagedResources) diffResourceCmd(evt *tcell.EventKey) *tcell.EventKey {
	id := r.GetTable().GetSelectedItem()
	m, ok := parseManagedRowID(id)
	if !ok {
		return evt
	}
	ref := m.Ref()
	v := NewArgoDiff(r.App(), r.appFQN(), &ref)
	if err := r.App().inject(v, false); err != nil {
		r.App().Flash().Err(err)
	}
	return nil
}

func (r *ArgoManagedResources) selectiveSyncCmd(evt *tcell.EventKey) *tcell.EventKey {
	ids := r.GetTable().GetSelectedItems()
	if len(ids) == 0 {
		if sel := r.GetTable().GetSelectedItem(); sel != "" {
			ids = []string{sel}
		}
	}
	if len(ids) == 0 {
		return evt
	}
	refs := make([]argocd.ResourceRef, 0, len(ids))
	for _, id := range ids {
		if m, ok := parseManagedRowID(id); ok {
			refs = append(refs, m.Ref())
		}
	}
	if len(refs) == 0 {
		return evt
	}

	appFQN := r.appFQN()
	var appObj *unstructured.Unstructured
	if o, err := r.App().factory.Get(argocd.AppGVR, appFQN, true, nil); err == nil {
		appObj, _ = o.(*unstructured.Unstructured)
	}
	defaults := argocd.ParseSyncOptions(appObj)
	defaults.Resources = refs

	showArgoSyncModal(r.App(), []string{appFQN}, defaults, refs, func(opts argocd.SyncOptions) {
		opts.Resources = refs
		patch, err := argocd.BuildSyncPatch(opts, appObj)
		if err != nil {
			r.App().Flash().Err(err)
			return
		}
		go func() {
			err := argocd.PatchApplication(context.Background(), r.App().factory, appFQN, patch)
			r.App().QueueUpdateDraw(func() {
				r.GetTable().ClearMarks()
				if err != nil {
					r.App().Flash().Err(err)
					return
				}
				r.App().Flash().Infof("Selective sync triggered for %d resource(s) on %s", len(refs), appFQN)
			})
		}()
	})
	return nil
}
