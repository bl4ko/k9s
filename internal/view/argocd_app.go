// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/bl4ko/k9s/internal"
	"github.com/bl4ko/k9s/internal/client"
	"github.com/bl4ko/k9s/internal/ext/argocd"
	"github.com/bl4ko/k9s/internal/model1"
	"github.com/bl4ko/k9s/internal/ui"
	"github.com/bl4ko/k9s/internal/ui/dialog"
	"github.com/gdamore/tcell/v2"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/util/sets"
)

type ArgoApplication struct {
	ResourceViewer

	problemsOnly bool
	ownerSet     string
	projectName  string
}

func NewArgoApplication(gvr *client.GVR) ResourceViewer {
	a := &ArgoApplication{
		ResourceViewer: NewBrowser(gvr),
	}
	a.AddBindKeysFn(a.bindKeys)
	a.GetTable().SetEnterFn(a.showResources)
	a.GetTable().SetDecorateFn(a.decorateData)

	return a
}

func (a *ArgoApplication) Init(ctx context.Context) error {
	if err := a.ResourceViewer.Init(ctx); err != nil {
		return err
	}
	applyDefaultAllNS(a.ResourceViewer)
	return nil
}

func applyDefaultAllNS(rv ResourceViewer) {
	b, ok := rv.(*Browser)
	if !ok {
		return
	}
	ns := client.NamespaceAll
	if b.GetTable().command != nil {
		if cmdNS, ok := b.GetTable().command.NSArg(); ok && cmdNS != "" {
			ns = cmdNS
		}
	}
	b.setNamespace(ns)
}

func (a *ArgoApplication) bindKeys(aa *ui.KeyActions) {
	aa.Bulk(ui.KeyMap{
		ui.KeyShiftD: ui.NewKeyAction("Diff", a.diffCmd, true),
		ui.KeyH:      ui.NewKeyAction("History", a.historyCmd, true),
		ui.KeyShiftU: ui.NewKeyAction("Problems Only", a.toggleProblemsCmd, true),
	})
	if !a.App().Config.IsReadOnly() {
		aa.Bulk(ui.KeyMap{
			ui.KeyS:      ui.NewKeyAction("Sync", a.syncCmd, true),
			ui.KeyR:      ui.NewKeyAction("Refresh", a.refreshCmd(false), true),
			ui.KeyShiftR: ui.NewKeyAction("Hard Refresh", a.refreshCmd(true), true),
			ui.KeyA:      ui.NewKeyAction("Auto-Sync", a.autoSyncCmd, true),
			ui.KeyP:      ui.NewKeyAction("Parameters", a.paramsCmd, true),
			ui.KeyShiftT: ui.NewKeyActionWithOpts("Terminate Sync", a.terminateCmd, ui.ActionOpts{
				Visible:   true,
				Dangerous: true,
			}),
		})
	}
}

func (*ArgoApplication) ExtraHints() map[string]string {
	return map[string]string{
		"Managed Resources": "enter",
	}
}

func (a *ArgoApplication) decorateData(data *model1.TableData) {
	if data == nil {
		return
	}
	if a.ownerSet != "" || a.projectName != "" {
		a.filterScopedApps(data)
	}
	var outOfSync, degraded, progressing, errored int
	h := data.Header()
	syncIdx, hasSync := h.IndexOf("SYNC", true)
	healthIdx, hasHealth := h.IndexOf("HEALTH", true)
	condIdx, hasCond := h.IndexOf("CONDITIONS", true)

	data.RowsRange(func(_ int, re model1.RowEvent) bool {
		if hasSync && syncIdx < len(re.Row.Fields) {
			if strings.HasPrefix(strings.TrimSpace(re.Row.Fields[syncIdx]), "OutOfSync") {
				outOfSync++
			}
		}
		if hasHealth && healthIdx < len(re.Row.Fields) {
			switch strings.TrimSpace(re.Row.Fields[healthIdx]) {
			case "Degraded", "Missing":
				degraded++
			case "Progressing":
				progressing++
			}
		}
		if hasCond && condIdx < len(re.Row.Fields) {
			if strings.TrimSpace(re.Row.Fields[condIdx]) != "" {
				errored++
			}
		}
		return true
	})

	var parts []string
	if outOfSync > 0 {
		parts = append(parts, fmt.Sprintf("%d OutOfSync", outOfSync))
	}
	if degraded > 0 {
		parts = append(parts, fmt.Sprintf("%d Degraded", degraded))
	}
	if progressing > 0 {
		parts = append(parts, fmt.Sprintf("%d Progressing", progressing))
	}
	if errored > 0 {
		parts = append(parts, fmt.Sprintf("%d Warn", errored))
	}
	if a.problemsOnly {
		parts = append(parts, "PROBLEMS")
	}
	if len(parts) > 0 {
		a.GetTable().SetTitleSuffix(" | " + strings.Join(parts, " | "))
	} else {
		a.GetTable().SetTitleSuffix("")
	}
}

func (a *ArgoApplication) filterScopedApps(data *model1.TableData) {
	projIdx, hasProj := data.Header().IndexOf("PROJECT", true)
	keep := sets.New[string]()
	data.RowsRange(func(_ int, re model1.RowEvent) bool {
		if a.projectName != "" && hasProj {
			if projIdx >= len(re.Row.Fields) || strings.TrimSpace(re.Row.Fields[projIdx]) != a.projectName {
				return true
			}
		}
		if a.ownerSet != "" {
			o, err := a.App().factory.Get(argocd.AppGVR, re.Row.ID, true, nil)
			if err != nil {
				return true
			}
			u, ok := o.(*unstructured.Unstructured)
			if !ok || argocd.OwnerApplicationSet(u) != a.ownerSet {
				return true
			}
		}
		keep.Insert(re.Row.ID)
		return true
	})
	// TableData.Delete retains the given set and removes everything else.
	data.Delete(keep)
}

func (a *ArgoApplication) selectedTargets() []string {
	sels := a.GetTable().GetSelectedItems()
	if len(sels) > 0 {
		return sels
	}
	if sel := a.GetTable().GetSelectedItem(); sel != "" {
		return []string{sel}
	}
	return nil
}

func (a *ArgoApplication) toggleProblemsCmd(*tcell.EventKey) *tcell.EventKey {
	a.problemsOnly = !a.problemsOnly
	a.GetTable().ToggleToast()
	a.GetTable().Refresh()
	if a.problemsOnly {
		a.App().Flash().Info("Showing problem Applications only")
	} else {
		a.App().Flash().Info("Showing all Applications")
	}
	return nil
}

func (a *ArgoApplication) showResources(app *App, _ ui.Tabular, _ *client.GVR, path string) {
	if path == "" {
		return
	}
	v := NewArgoManagedResources(argocd.ResourcesGVR)
	v.SetContextFn(func(ctx context.Context) context.Context {
		ctx = context.WithValue(ctx, internal.KeyFQN, path)
		return context.WithValue(ctx, internal.KeyPath, path)
	})
	if err := app.inject(v, false); err != nil {
		app.Flash().Err(err)
	}
}

func (a *ArgoApplication) historyCmd(evt *tcell.EventKey) *tcell.EventKey {
	path := a.GetTable().GetSelectedItem()
	if path == "" {
		return evt
	}
	v := NewArgoSyncHistory(argocd.HistoryGVR)
	v.SetContextFn(func(ctx context.Context) context.Context {
		ctx = context.WithValue(ctx, internal.KeyFQN, path)
		return context.WithValue(ctx, internal.KeyPath, path)
	})
	if err := a.App().inject(v, false); err != nil {
		a.App().Flash().Err(err)
	}
	return nil
}

func (a *ArgoApplication) diffCmd(evt *tcell.EventKey) *tcell.EventKey {
	path := a.GetTable().GetSelectedItem()
	if path == "" {
		return evt
	}
	v := NewArgoDiff(a.App(), path, nil)
	if err := a.App().inject(v, false); err != nil {
		a.App().Flash().Err(err)
	}
	return nil
}

func (a *ArgoApplication) syncCmd(evt *tcell.EventKey) *tcell.EventKey {
	targets := a.selectedTargets()
	if len(targets) == 0 {
		return evt
	}
	var firstApp *unstructured.Unstructured
	if o, err := a.App().factory.Get(argocd.AppGVR, targets[0], true, nil); err == nil {
		firstApp, _ = o.(*unstructured.Unstructured)
	}
	defaults := argocd.ParseSyncOptions(firstApp)
	showArgoSyncModal(a.App(), targets, defaults, nil, func(opts argocd.SyncOptions) {
		a.runBulkPatch(targets, "Syncing", func(ctx context.Context, fqn string) error {
			var appObj *unstructured.Unstructured
			if o, err := a.App().factory.Get(argocd.AppGVR, fqn, true, nil); err == nil {
				appObj, _ = o.(*unstructured.Unstructured)
			}
			patch, err := argocd.BuildSyncPatch(opts, appObj)
			if err != nil {
				return err
			}
			return argocd.PatchApplication(ctx, a.App().factory, fqn, patch)
		})
	})
	return nil
}

func (a *ArgoApplication) refreshCmd(hard bool) func(*tcell.EventKey) *tcell.EventKey {
	return func(evt *tcell.EventKey) *tcell.EventKey {
		targets := a.selectedTargets()
		if len(targets) == 0 {
			return evt
		}
		verb := "Refreshing"
		if hard {
			verb = "Hard refreshing"
		}
		patch, err := argocd.BuildRefreshPatch(hard)
		if err != nil {
			a.App().Flash().Err(err)
			return nil
		}
		a.runBulkPatch(targets, verb, func(ctx context.Context, fqn string) error {
			return argocd.PatchApplication(ctx, a.App().factory, fqn, patch)
		})
		return nil
	}
}

func (a *ArgoApplication) autoSyncCmd(evt *tcell.EventKey) *tcell.EventKey {
	targets := a.selectedTargets()
	if len(targets) == 0 {
		return evt
	}
	var current argocd.AutoSyncPolicy
	if o, err := a.App().factory.Get(argocd.AppGVR, targets[0], true, nil); err == nil {
		if u, ok := o.(*unstructured.Unstructured); ok {
			current = argocd.ParseAutoSync(u)
		}
	}
	showArgoAutoSyncModal(a.App(), targets, current, func(policy argocd.AutoSyncPolicy) {
		patch, err := argocd.BuildAutoSyncPatch(policy)
		if err != nil {
			a.App().Flash().Err(err)
			return
		}
		a.runBulkPatch(targets, "Updating Auto-Sync for", func(ctx context.Context, fqn string) error {
			return argocd.PatchApplication(ctx, a.App().factory, fqn, patch)
		})
	})
	return nil
}

func (a *ArgoApplication) terminateCmd(evt *tcell.EventKey) *tcell.EventKey {
	path := a.GetTable().GetSelectedItem()
	if path == "" {
		return evt
	}
	styles := a.App().Styles.Dialog()
	msg := fmt.Sprintf("Terminate active sync operation on [yellow::b]%s[-::-]?", path)
	dialog.ShowConfirm(&styles, a.App().Content.Pages, "Terminate Sync", msg, func() {
		patch, err := argocd.BuildTerminatePatch()
		if err != nil {
			a.App().Flash().Err(err)
			return
		}
		a.runBulkPatch([]string{path}, "Terminating sync on", func(ctx context.Context, fqn string) error {
			return argocd.PatchApplication(ctx, a.App().factory, fqn, patch)
		})
	}, func() {})
	return nil
}

func (a *ArgoApplication) paramsCmd(evt *tcell.EventKey) *tcell.EventKey {
	path := a.GetTable().GetSelectedItem()
	if path == "" {
		return evt
	}
	ctx := context.Background()
	appObj, err := argocd.FetchApplication(ctx, a.App().factory, path)
	if err != nil {
		a.App().Flash().Err(err)
		return nil
	}
	showArgoParamsModal(a.App(), path, appObj)
	return nil
}

func (a *ArgoApplication) runBulkPatch(targets []string, verb string, fn func(context.Context, string) error) {
	if len(targets) == 1 {
		a.App().Flash().Infof("%s %s...", verb, targets[0])
	} else {
		a.App().Flash().Infof("%s %d applications...", verb, len(targets))
	}

	go func() {
		var (
			wg      sync.WaitGroup
			mu      sync.Mutex
			errs    []string
			success int
		)
		sem := make(chan struct{}, 8)
		for _, fqn := range targets {
			wg.Add(1)
			go func(target string) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				if err := fn(context.Background(), target); err != nil {
					mu.Lock()
					errs = append(errs, fmt.Sprintf("%s: %v", target, err))
					mu.Unlock()
					return
				}
				mu.Lock()
				success++
				mu.Unlock()
			}(fqn)
		}
		wg.Wait()

		a.App().QueueUpdateDraw(func() {
			a.GetTable().ClearMarks()
			if len(errs) > 0 {
				a.App().Flash().Errf("%s failed (%d ok, %d err): %s", verb, success, len(errs), errs[0])
				return
			}
			if len(targets) == 1 {
				a.App().Flash().Infof("%s %s done", verb, targets[0])
			} else {
				a.App().Flash().Infof("%s %d applications done", verb, success)
			}
		})
	}()
}
