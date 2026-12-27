// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"regexp"
	"strings"

	"github.com/bl4ko/k9s/internal/config"
	"github.com/rivo/tview"
)

var searchRX = regexp.MustCompile(`<<<("search_\d+")>>>(.+)<<<"">>>`)

func colorizeYAML(style config.Yaml, raw string) string {
	return colorizeYAMLWithHighlight(style, "", raw)
}

func colorizeYAMLWithHighlight(style config.Yaml, matchColor config.Color, raw string) string {
	escaped := raw
	if strings.IndexByte(raw, '[') >= 0 {
		escaped = tview.Escape(raw)
	}

	keyPrefix := "[" + style.KeyColor.String() + "::b]"
	colonSep := "[" + style.ColonColor.String() + "::-]: "
	colonEnd := "[" + style.ColonColor.String() + "::-]:"
	valPrefix := "[" + style.ValueColor.String() + "::]"
	matchPrefix := ""
	if matchColor != "" {
		matchPrefix = "[" + matchColor.String() + "::bu]"
	}

	var out strings.Builder
	out.Grow(len(escaped) + len(escaped)/2)

	rest := escaped
	first := true
	for {
		if !first {
			out.WriteByte('\n')
		}
		first = false

		var line string
		nl := strings.IndexByte(rest, '\n')
		if nl < 0 {
			line = rest
		} else {
			line = rest[:nl]
		}

		writeColorizedYAMLLine(&out, line, keyPrefix, colonSep, colonEnd, valPrefix, matchPrefix)

		if nl < 0 {
			break
		}
		rest = rest[nl+1:]
	}

	return out.String()
}

func writeColorizedYAMLLine(out *strings.Builder, l, keyPrefix, colonSep, colonEnd, valPrefix, matchPrefix string) {
	hasRegion := strings.Contains(l, "<<<") && searchRX.MatchString(l)
	writeText := func(s, restore string) {
		if !hasRegion {
			out.WriteString(s)
			return
		}
		writeRegionHighlighted(out, s, matchPrefix, restore)
	}

	leadEnd := 0
	for leadEnd < len(l) && isYAMLWhitespace(l[leadEnd]) {
		leadEnd++
	}
	if colonRel := strings.IndexByte(l[leadEnd:], ':'); colonRel >= 0 {
		colon := leadEnd + colonRel
		if colonRel == 0 && leadEnd > 0 {
			leadEnd--
		}
		if colon > leadEnd && isYAMLKey(l[leadEnd:colon]) {
			after := l[colon+1:]
			if len(after) >= 2 && isYAMLWhitespace(after[0]) {
				out.WriteString(l[:leadEnd])
				out.WriteString(keyPrefix)
				writeText(l[leadEnd:colon], keyPrefix)
				out.WriteString(colonSep)
				out.WriteString(valPrefix)
				writeText(after[1:], valPrefix)
				return
			}
			if allYAMLWhitespace(after) {
				out.WriteString(l[:leadEnd])
				out.WriteString(keyPrefix)
				writeText(l[leadEnd:colon], keyPrefix)
				out.WriteString(colonEnd)
				return
			}
		}
	}

	out.WriteString(valPrefix)
	writeText(l, valPrefix)
}

func writeRegionHighlighted(out *strings.Builder, s, matchPrefix, restore string) {
	for i := 0; i < len(s); {
		if i+2 < len(s) && s[i] == '<' && s[i+1] == '<' && s[i+2] == '<' {
			end := strings.Index(s[i+3:], ">>>")
			if end >= 0 {
				tag := s[i+3 : i+3+end]
				out.WriteByte('[')
				out.WriteString(tag)
				out.WriteByte(']')
				if matchPrefix != "" {
					if tag == `""` {
						out.WriteString("[-::-]")
						out.WriteString(restore)
					} else {
						out.WriteString(matchPrefix)
					}
				}
				i += 3 + end + 3
				continue
			}
		}
		out.WriteByte(s[i])
		i++
	}
}

func isYAMLWhitespace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\r' || b == '\f'
}

func allYAMLWhitespace(s string) bool {
	for i := range len(s) {
		if !isYAMLWhitespace(s[i]) {
			return false
		}
	}
	return true
}

func isYAMLKey(s string) bool {
	for i := range len(s) {
		b := s[i]
		if (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') ||
			b == '_' || b == '-' || b == '.' || b == '/' || isYAMLWhitespace(b) {
			continue
		}
		return false
	}
	return true
}
