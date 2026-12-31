// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"fmt"
	"strconv"

	"github.com/bl4ko/k9s/internal"
	"github.com/bl4ko/k9s/internal/client"
	"github.com/bl4ko/k9s/internal/ext/argocd"
	"github.com/bl4ko/k9s/internal/ui"
	"github.com/bl4ko/k9s/internal/ui/dialog"
	"github.com/gdamore/tcell/v2"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

type ArgoSyncHistory struct {
	ResourceViewer
}

func NewArgoSyncHistory(gvr *client.GVR) ResourceViewer {
	h := &ArgoSyncHistory{
		ResourceViewer: NewBrowser(gvr),
	}
	h.AddBindKeysFn(h.bindKeys)
	h.GetTable().SetEnterFn(h.enterRollback)
	return h
}

func (h *ArgoSyncHistory) Init(ctx context.Context) error {
	if err := h.ResourceViewer.Init(ctx); err != nil {
		return err
	}
	h.GetTable().SetSortCol("ID", false)
	return nil
}

func (h *ArgoSyncHistory) bindKeys(aa *ui.KeyActions) {
	aa.Delete(ui.KeyD, ui.KeyY, ui.KeyE, tcell.KeyCtrlD)
	if !h.App().Config.IsReadOnly() {
		aa.Add(ui.KeyR, ui.NewKeyActionWithOpts("Rollback", h.rollbackCmd, ui.ActionOpts{
			Visible:   true,
			Dangerous: true,
		}))
	}
}

func (*ArgoSyncHistory) ExtraHints() map[string]string {
	return map[string]string{
		"Rollback Revision": "enter",
	}
}

func (h *ArgoSyncHistory) appFQN() string {
	ctx := h.GetTable().GetContext()
	if ctx != nil {
		if fqn, ok := ctx.Value(internal.KeyFQN).(string); ok && fqn != "" {
			return fqn
		}
	}
	return h.GetTable().Path
}

func (h *ArgoSyncHistory) enterRollback(_ *App, _ ui.Tabular, _ *client.GVR, _ string) {
	if h.App().Config.IsReadOnly() {
		return
	}
	h.triggerRollback()
}

func (h *ArgoSyncHistory) rollbackCmd(evt *tcell.EventKey) *tcell.EventKey {
	if h.GetTable().GetSelectedItem() == "" {
		return evt
	}
	h.triggerRollback()
	return nil
}

func (h *ArgoSyncHistory) triggerRollback() {
	idStr := h.GetTable().GetSelectedItem()
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.App().Flash().Errf("invalid history ID %q", idStr)
		return
	}
	appFQN := h.appFQN()
	appObj, err := argocd.FetchApplication(context.Background(), h.App().factory, appFQN)
	if err != nil {
		h.App().Flash().Err(err)
		return
	}
	entries := argocd.ParseHistory(appFQN, appObj)
	var chosen *argocd.HistoryEntryObj
	for i := range entries {
		if entries[i].ID == id {
			chosen = &entries[i]
			break
		}
	}
	if chosen == nil {
		h.App().Flash().Errf("history entry %d not found", id)
		return
	}

	revLabel := chosen.Revision
	if len(chosen.Revisions) > 0 {
		revLabel = fmt.Sprintf("%s (+%d)", chosen.Revisions[0], len(chosen.Revisions)-1)
		if len(chosen.Revisions) == 1 {
			revLabel = chosen.Revisions[0]
		}
	}
	msg := fmt.Sprintf("Rollback [yellow::b]%s[-::-] to history #[aqua::b]%d[-::-] (%s)?", appFQN, chosen.ID, revLabel)
	if argocd.ParseAutoSync(appObj).Enabled {
		msg += "\n[orange::b]Note:[-::-] Auto-Sync is enabled and will be disabled so the rollback sticks."
	}

	styles := h.App().Styles.Dialog()
	entry := *chosen
	dialog.ShowConfirm(&styles, h.App().Content.Pages, "Confirm Rollback", msg, func() {
		patch, err := argocd.BuildRollbackPatch(entry, appObj)
		if err != nil {
			h.App().Flash().Err(err)
			return
		}
		h.App().Flash().Infof("Rolling back %s to #%d...", appFQN, entry.ID)
		go func(u *unstructured.Unstructured) {
			err := argocd.PatchApplication(context.Background(), h.App().factory, appFQN, patch)
			h.App().QueueUpdateDraw(func() {
				if err != nil {
					h.App().Flash().Err(err)
					return
				}
				h.App().Flash().Infof("Rollback to #%d triggered on %s", entry.ID, appFQN)
			})
		}(appObj)
	}, func() {})
}
