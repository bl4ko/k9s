// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/bl4ko/k9s/internal/config"
	"github.com/bl4ko/k9s/internal/ext/argocd"
	"github.com/bl4ko/k9s/internal/ui"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

const argoModalKey = "argocd-modal"

func newStyledArgoForm(styles config.Dialog) *tview.Form {
	f := tview.NewForm()
	f.SetItemPadding(0)
	f.SetButtonsAlign(tview.AlignCenter).
		SetButtonBackgroundColor(styles.ButtonBgColor.Color()).
		SetButtonTextColor(styles.ButtonFgColor.Color()).
		SetLabelColor(styles.LabelFgColor.Color()).
		SetFieldTextColor(styles.FieldFgColor.Color()).
		SetFieldBackgroundColor(styles.BgColor.Color())
	return f
}

func styleArgoFormButtons(f *tview.Form, styles config.Dialog) {
	for i := range f.GetButtonCount() {
		if b := f.GetButton(i); b != nil {
			b.SetBackgroundColorActivated(styles.ButtonFocusBgColor.Color())
			b.SetLabelColorActivated(styles.ButtonFocusFgColor.Color())
		}
	}
}

func showArgoSyncModal(app *App, targets []string, defaults argocd.SyncOptions, resources []argocd.ResourceRef, onSubmit func(argocd.SyncOptions)) {
	styles := app.Styles.Dialog()
	opts := defaults
	opts.Resources = resources

	f := newStyledArgoForm(styles)
	f.AddCheckbox("Prune:", opts.Prune, func(v bool) { opts.Prune = v })
	f.AddCheckbox("Dry-Run:", opts.DryRun, func(v bool) { opts.DryRun = v })
	f.AddCheckbox("Force:", opts.Force, func(v bool) { opts.Force = v })
	f.AddCheckbox("Replace:", opts.Replace, func(v bool) { opts.Replace = v })
	f.AddCheckbox("Apply-Only:", opts.ApplyOnly, func(v bool) { opts.ApplyOnly = v })
	f.AddCheckbox("Server-Side Apply:", opts.ServerSideApply, func(v bool) { opts.ServerSideApply = v })
	f.AddCheckbox("Auto-Create NS:", opts.CreateNamespace, func(v bool) { opts.CreateNamespace = v })
	if len(targets) == 1 && len(resources) == 0 {
		f.AddInputField("Target Revision:", opts.Revision, 36, nil, func(v string) {
			opts.Revision = v
		})
	}

	dismiss := func() {
		app.Content.Pages.RemovePage(argoModalKey)
	}
	f.AddButton("Cancel", dismiss)
	f.AddButton("Sync", func() {
		dismiss()
		onSubmit(opts)
	})
	styleArgoFormButtons(f, styles)
	// Focus Sync button so `s` -> `Enter` fires defaults immediately.
	f.SetFocus(f.GetFormItemCount() + 1)

	var msg string
	switch {
	case len(resources) > 0:
		msg = fmt.Sprintf("Selective sync [yellow::b]%d resource(s)[-::-] on [aqua::b]%s[-::-]", len(resources), targets[0])
	case len(targets) == 1:
		msg = fmt.Sprintf("Sync application [aqua::b]%s[-::-]", targets[0])
	default:
		msg = fmt.Sprintf("Sync [yellow::b]%d applications[-::-]", len(targets))
	}

	modal := ui.NewModalForm("<ArgoCD Sync>", f)
	modal.SetText(msg)
	modal.SetTextColor(styles.FgColor.Color())
	modal.SetDoneFunc(func(int, string) { dismiss() })
	app.Content.Pages.AddPage(argoModalKey, modal, false, false)
	app.Content.Pages.ShowPage(argoModalKey)
}

func showArgoAutoSyncModal(app *App, targets []string, current argocd.AutoSyncPolicy, onSubmit func(argocd.AutoSyncPolicy)) {
	styles := app.Styles.Dialog()
	policy := current

	f := newStyledArgoForm(styles)
	f.AddCheckbox("Automated Sync:", policy.Enabled, func(v bool) { policy.Enabled = v })
	f.AddCheckbox("Prune:", policy.Prune, func(v bool) { policy.Prune = v })
	f.AddCheckbox("Self-Heal:", policy.SelfHeal, func(v bool) { policy.SelfHeal = v })

	dismiss := func() {
		app.Content.Pages.RemovePage(argoModalKey)
	}
	f.AddButton("Cancel", dismiss)
	f.AddButton("Apply", func() {
		dismiss()
		onSubmit(policy)
	})
	styleArgoFormButtons(f, styles)
	f.SetFocus(0)

	var msg string
	if len(targets) == 1 {
		msg = fmt.Sprintf("Auto-Sync policy for [aqua::b]%s[-::-]", targets[0])
	} else {
		msg = fmt.Sprintf("Auto-Sync policy for [yellow::b]%d applications[-::-]", len(targets))
	}

	modal := ui.NewModalForm("<ArgoCD Auto-Sync>", f)
	modal.SetText(msg)
	modal.SetTextColor(styles.FgColor.Color())
	modal.SetDoneFunc(func(int, string) { dismiss() })
	app.Content.Pages.AddPage(argoModalKey, modal, false, false)
	app.Content.Pages.ShowPage(argoModalKey)
}

func showArgoParamsModal(app *App, fqn string, appObj *unstructured.Unstructured) {
	sources := argocd.ParseSources(appObj)
	if len(sources) == 0 {
		app.Flash().Warnf("Application %s has no editable spec.source/sources", fqn)
		return
	}
	showArgoParamsModalForSource(app, fqn, appObj, sources, 0)
}

func showArgoParamsModalForSource(app *App, fqn string, appObj *unstructured.Unstructured, sources []argocd.SourceSpec, selectedIdx int) {
	if selectedIdx < 0 || selectedIdx >= len(sources) {
		selectedIdx = 0
	}
	styles := app.Styles.Dialog()
	src := sources[selectedIdx]

	f := newStyledArgoForm(styles)
	dismiss := func() {
		app.Content.Pages.RemovePage(argoModalKey)
	}

	if len(sources) > 1 {
		labels := make([]string, len(sources))
		for i, s := range sources {
			labels[i] = s.Label()
		}
		f.AddDropDown("Source:", labels, selectedIdx, func(_ string, idx int) {
			if idx >= 0 && idx != selectedIdx {
				dismiss()
				showArgoParamsModalForSource(app, fqn, appObj, sources, idx)
			}
		})
		if dd, ok := f.GetFormItemByLabel("Source:").(*tview.DropDown); ok {
			dd.SetListStyles(
				tcell.StyleDefault.Foreground(styles.FgColor.Color()).Background(styles.BgColor.Color()),
				tcell.StyleDefault.Foreground(styles.ButtonFocusFgColor.Color()).Background(styles.ButtonFocusBgColor.Color()),
			)
		}
	}

	revVal := src.TargetRevision
	f.AddInputField("Target Revision:", revVal, 44, nil, func(v string) {
		revVal = v
	})

	helmParamsArea := tview.NewTextArea().
		SetLabel("Helm Params:").
		SetSize(4, 44).
		SetPlaceholder("key=value (key:str=value for forceString)").
		SetText(argocd.FormatHelmParamsText(src.HelmParams), false)
	f.AddFormItem(helmParamsArea)

	kustImagesArea := tview.NewTextArea().
		SetLabel("Kustomize Images:").
		SetSize(3, 44).
		SetPlaceholder("repo=repo:tag (one per line)").
		SetText(strings.Join(src.KustomizeImages, "\n"), false)
	f.AddFormItem(kustImagesArea)

	prefixVal := src.NamePrefix
	f.AddInputField("Name Prefix:", prefixVal, 30, nil, func(v string) { prefixVal = v })

	suffixVal := src.NameSuffix
	f.AddInputField("Name Suffix:", suffixVal, 30, nil, func(v string) { suffixVal = v })

	f.AddButton("Edit Values ($EDITOR)", func() {
		dismiss()
		editArgoValuesInEditor(app, fqn, appObj, src)
	})
	f.AddButton("Cancel", dismiss)
	f.AddButton("Apply", func() {
		updated := src
		updated.TargetRevision = strings.TrimSpace(revVal)
		updated.HelmParams = argocd.ParseHelmParamsText(helmParamsArea.GetText())
		updated.KustomizeImages = argocd.ParseLinesList(kustImagesArea.GetText())
		updated.NamePrefix = strings.TrimSpace(prefixVal)
		updated.NameSuffix = strings.TrimSpace(suffixVal)

		patch, err := argocd.BuildSourceUpdatePatch(appObj, updated)
		if err != nil {
			app.Flash().Err(err)
			return
		}
		dismiss()
		app.Flash().Infof("Updating parameters for %s...", fqn)
		go func() {
			err := argocd.PatchApplication(context.Background(), app.factory, fqn, patch)
			app.QueueUpdateDraw(func() {
				if err != nil {
					app.Flash().Err(err)
					return
				}
				app.Flash().Infof("Updated parameters for %s", fqn)
			})
		}()
	})
	styleArgoFormButtons(f, styles)
	f.SetFocus(0)

	msg := fmt.Sprintf("Parameters for [aqua::b]%s[-::-] (%s)", fqn, src.Label())
	if owner := argocd.OwnerApplicationSet(appObj); owner != "" {
		msg += fmt.Sprintf("\n[orange::b]Warning:[-::-] Owned by ApplicationSet [yellow::b]%s[-::-] — controller may revert spec changes.", owner)
	}

	modal := ui.NewModalForm("<ArgoCD Parameters>", f)
	modal.SetText(msg)
	modal.SetTextColor(styles.FgColor.Color())
	modal.SetDoneFunc(func(int, string) { dismiss() })
	app.Content.Pages.AddPage(argoModalKey, modal, false, false)
	app.Content.Pages.ShowPage(argoModalKey)
}

func editArgoValuesInEditor(app *App, fqn string, appObj *unstructured.Unstructured, src argocd.SourceSpec) {
	tmpFile, err := os.CreateTemp("", "k9s-argocd-values-*.yaml")
	if err != nil {
		app.Flash().Errf("failed to create temp file: %v", err)
		return
	}
	tmpPath := tmpFile.Name()
	defer func() { _ = os.Remove(tmpPath) }()

	initial := src.ValuesYAML
	if initial == "" {
		initial = "# Edit Helm valuesObject YAML for " + fqn + "\n"
	}
	if _, err := tmpFile.WriteString(initial); err != nil {
		_ = tmpFile.Close()
		app.Flash().Errf("failed to write values file: %v", err)
		return
	}
	if err := tmpFile.Close(); err != nil {
		app.Flash().Errf("failed to close values file: %v", err)
		return
	}

	if !edit(app, &shellOpts{args: []string{tmpPath}}) {
		return
	}
	editedBytes, err := os.ReadFile(tmpPath)
	if err != nil {
		app.Flash().Errf("failed to read edited values: %v", err)
		return
	}
	edited := string(editedBytes)
	if edited == initial {
		app.Flash().Info("No changes to Helm values")
		return
	}

	patch, err := argocd.BuildValuesPatch(appObj, src.Index, src.IsMulti, edited)
	if err != nil {
		app.Flash().Err(err)
		return
	}
	app.Flash().Infof("Updating Helm values for %s...", fqn)
	go func() {
		err := argocd.PatchApplication(context.Background(), app.factory, fqn, patch)
		app.QueueUpdateDraw(func() {
			if err != nil {
				app.Flash().Err(err)
				return
			}
			app.Flash().Infof("Updated Helm values for %s", fqn)
		})
	}()
}
