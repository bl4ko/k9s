// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dialog

import (
	"context"
	"testing"
	"time"

	"github.com/bl4ko/k9s/internal/config"
	"github.com/bl4ko/k9s/internal/ui"
	"github.com/derailed/tcell/v2"
	"github.com/derailed/tview"
	"github.com/stretchr/testify/assert"
)

func TestShowPrompt(t *testing.T) {
	t.Run("waiting done", func(t *testing.T) {
		a := tview.NewApplication()
		p := ui.NewPages()
		a.SetRoot(p, false)

		done := make(chan struct{})
		ShowPrompt(new(config.Dialog), p, "Running", "Pod", func(context.Context) {
			close(done)
		}, func() {
			t.Errorf("unexpected cancellations")
		})
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for prompt action")
		}
	})

	t.Run("canceled", func(t *testing.T) {
		a := tview.NewApplication()
		p := ui.NewPages()
		a.SetRoot(p, false)

		canceled := make(chan struct{})
		actionDone := make(chan struct{})
		ShowPrompt(new(config.Dialog), p, "Running", "Pod", func(ctx context.Context) {
			defer close(actionDone)
			select {
			case <-time.After(time.Second):
				t.Errorf("expected cancellations")
			case <-ctx.Done():
			}
		}, func() {
			close(canceled)
		})

		d := p.GetPrimitive(dialogKey).(*tview.ModalForm)
		if assert.NotNil(t, d) {
			var focused tview.Primitive
			var focus func(tview.Primitive)
			focus = func(pr tview.Primitive) {
				focused = pr
				pr.Focus(focus)
			}
			d.Focus(focus)
			focused.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, '\n', 0), func(tview.Primitive) {})
		}
		select {
		case <-canceled:
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for cancel callback")
		}
		select {
		case <-actionDone:
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for action goroutine exit")
		}
	})
}
