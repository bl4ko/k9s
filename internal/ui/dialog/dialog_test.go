// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dialog

import (
	"testing"

	"github.com/bl4ko/k9s/internal/config"
	"github.com/bl4ko/k9s/internal/ui"
	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestDialogsShowAndDismiss(t *testing.T) {
	uu := map[string]func(p *ui.Pages){
		"confirm": func(p *ui.Pages) {
			a := tview.NewApplication()
			a.SetRoot(p, false)
			ShowConfirm(new(config.Dialog), p, "Blee", "Yo", func() {}, func() {})
		},
		"delete": func(p *ui.Pages) {
			ShowDelete(new(config.Dialog), p, "Yo", func(*metav1.DeletionPropagation, bool) {}, func() {})
		},
		"error": func(p *ui.Pages) {
			ShowError(new(config.Dialog), p, "Yo")
		},
	}

	for k, show := range uu {
		t.Run(k, func(t *testing.T) {
			p := ui.NewPages()
			show(p)

			d, ok := p.GetPage(dialogKey).(*ui.ModalForm)
			assert.True(t, ok)
			assert.NotNil(t, d)

			dismiss(p)
			assert.Nil(t, p.GetPage(dialogKey))
		})
	}
}
