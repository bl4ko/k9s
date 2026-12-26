// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dialog

import (
	"testing"

	"github.com/bl4ko/k9s/internal/config"
	"github.com/bl4ko/k9s/internal/ui"
	"github.com/stretchr/testify/assert"
)

func TestErrorDialog(t *testing.T) {
	p := ui.NewPages()

	ShowError(new(config.Dialog), p, "Yo")

	d := p.GetPage(dialogKey).(*ui.ModalForm)
	assert.NotNil(t, d)
	dismiss(p)
	assert.Nil(t, p.GetPage(dialogKey))
}
