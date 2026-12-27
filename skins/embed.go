// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package skins

import "embed"

// FS embeds all built-in skin YAML files.
//
//go:embed *.yaml
var FS embed.FS
