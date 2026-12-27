// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"strconv"
	"strings"

	"github.com/bl4ko/k9s/internal/config"
	"github.com/rivo/tview"
	"github.com/sahilm/fuzzy"
)

type describePalette struct {
	section string
	subKey  string
	colon   string
	val     string
	header  string
	muted   string
	good    string
	warn    string
	bad     string
	match   string
}

func newDescribePalette(s *config.Styles) describePalette {
	y := s.Views().Yaml
	st := s.Frame().Status
	return describePalette{
		section: "[" + s.Frame().Title.FgColor.String() + "::b]",
		subKey:  "[" + y.KeyColor.String() + "::-]",
		colon:   "[" + y.ColonColor.String() + "::-]",
		val:     "[" + y.ValueColor.String() + "::-]",
		header:  "[" + s.Table().Header.FgColor.String() + "::b]",
		muted:   "[" + y.ColonColor.String() + "::d]",
		good:    "[" + st.AddColor.String() + "::-]",
		warn:    "[" + st.PendingColor.String() + "::-]",
		bad:     "[" + st.ErrorColor.String() + "::b]",
		match:   "[" + st.HighlightColor.String() + "::b]",
	}
}

func colorizeDescribe(styles *config.Styles, lines []string, matches fuzzy.Matches) (string, []string) {
	if len(lines) == 0 {
		return "", nil
	}
	pal := newDescribePalette(styles)
	if len(matches) > 0 {
		lines = linesWithRegions(lines, matches)
	}

	var (
		out      strings.Builder
		sections []string
		totalLen int
	)
	for _, l := range lines {
		totalLen += len(l) + 1
	}
	out.Grow(totalLen + totalLen/2)

	for i, rawLine := range lines {
		if i > 0 {
			out.WriteByte('\n')
		}
		line := rawLine
		if strings.IndexByte(line, '[') >= 0 {
			line = tview.Escape(line)
		}
		nextIndented := i+1 < len(lines) && len(lines[i+1]) > 0 && isYAMLWhitespace(lines[i+1][0])
		nextIsDash := i+1 < len(lines) && isDashRule(lines[i+1])
		nextIsEq := i+1 < len(lines) && isEqRule(lines[i+1])

		if sec := writeDescribeLine(&out, line, nextIndented, nextIsDash, nextIsEq, len(sections), pal); sec != "" {
			sections = append(sections, sec)
		}
	}

	return out.String(), sections
}

func writeDescribeLine(out *strings.Builder, line string, nextIndented, nextIsDash, nextIsEq bool, secIdx int, pal describePalette) string {
	if line == "" {
		return ""
	}
	hasRegion := strings.Contains(line, "<<<") && searchRX.MatchString(line)
	writeSeg := func(s, style string) {
		out.WriteString(style)
		if !hasRegion {
			out.WriteString(s)
			return
		}
		writeRegionHighlighted(out, s, pal.match, style)
	}

	if isDashRule(line) || isEqRule(line) {
		writeSeg(line, pal.muted)
		return ""
	}

	leadEnd := 0
	for leadEnd < len(line) && isYAMLWhitespace(line[leadEnd]) {
		leadEnd++
	}
	trimmed := line[leadEnd:]

	if nextIsDash && !strings.HasSuffix(strings.TrimSpace(trimmed), ":") {
		writeSeg(line, pal.header)
		return ""
	}

	if colonRel := strings.IndexByte(trimmed, ':'); colonRel > 0 && isYAMLKey(trimmed[:colonRel]) {
		after := trimmed[colonRel+1:]
		if len(after) == 0 || isYAMLWhitespace(after[0]) {
			key := trimmed[:colonRel]
			isTopSection := leadEnd == 0 && (nextIndented || allYAMLWhitespace(after) || isCountSummary(after) || strings.TrimSpace(after) == "<none>" || isMajorDescribeSection(key))
			var secID string
			out.WriteString(line[:leadEnd])
			keyStyle := pal.subKey
			if leadEnd == 0 {
				keyStyle = pal.section
			}
			if isTopSection && !hasRegion {
				secID = "section_" + strconv.Itoa(secIdx)
				out.WriteString(`["` + secID + `"]`)
			}
			writeSeg(key, keyStyle)
			if secID != "" {
				out.WriteString(`[""]`)
			}
			out.WriteString(pal.colon)
			out.WriteByte(':')
			if len(after) > 0 {
				valLead := 0
				for valLead < len(after) && isYAMLWhitespace(after[valLead]) {
					valLead++
				}
				out.WriteString(after[:valLead])
				valPart := after[valLead:]
				if valPart != "" {
					writeDescribeValue(out, valPart, hasRegion, pal)
				}
			}
			return secID
		}
	}

	if leadEnd == 0 && (nextIndented || nextIsEq) && isYAMLKey(trimmed) {
		var secID string
		if !hasRegion {
			secID = "section_" + strconv.Itoa(secIdx)
			out.WriteString(`["` + secID + `"]`)
		}
		writeSeg(trimmed, pal.section)
		if secID != "" {
			out.WriteString(`[""]`)
		}
		return secID
	}

	out.WriteString(line[:leadEnd])
	if writeDescribeTaint(out, trimmed, hasRegion, pal) {
		return ""
	}
	if eqRel := findLabelEquals(trimmed); eqRel > 0 {
		writeSeg(trimmed[:eqRel], pal.subKey)
		out.WriteString(pal.colon)
		out.WriteByte('=')
		if eqRel+1 < len(trimmed) {
			writeDescribeTokens(out, trimmed[eqRel+1:], hasRegion, false, false, pal)
		}
		return ""
	}

	pressureRow := isNegativeConditionRow(trimmed)
	readinessRow := isPositiveConditionRow(trimmed)
	writeDescribeTokens(out, trimmed, hasRegion, pressureRow, readinessRow, pal)
	return ""
}

func writeDescribeValue(out *strings.Builder, val string, hasRegion bool, pal describePalette) {
	writeSeg := func(s, style string) {
		out.WriteString(style)
		if !hasRegion {
			out.WriteString(s)
			return
		}
		writeRegionHighlighted(out, s, pal.match, style)
	}

	if val == "<none>" || val == "<unset>" {
		writeSeg(val, pal.muted)
		return
	}
	if writeDescribeTaint(out, val, hasRegion, pal) {
		return
	}
	if eqRel := findLabelEquals(val); eqRel > 0 {
		writeSeg(val[:eqRel], pal.subKey)
		out.WriteString(pal.colon)
		out.WriteByte('=')
		if eqRel+1 < len(val) {
			writeDescribeTokens(out, val[eqRel+1:], hasRegion, false, false, pal)
		}
		return
	}
	if colonRel := strings.IndexByte(val, ':'); colonRel > 0 && isAnnotationKey(val[:colonRel]) {
		after := val[colonRel+1:]
		if len(after) > 0 && isYAMLWhitespace(after[0]) {
			writeSeg(val[:colonRel], pal.subKey)
			out.WriteString(pal.colon)
			out.WriteByte(':')
			writeDescribeTokens(out, after, hasRegion, false, false, pal)
			return
		}
	}
	writeDescribeTokens(out, val, hasRegion, false, false, pal)
}

func writeDescribeTaint(out *strings.Builder, s string, hasRegion bool, pal describePalette) bool {
	if strings.ContainsAny(s, " \t") {
		return false
	}
	colon := strings.LastIndexByte(s, ':')
	if colon <= 0 || colon+1 >= len(s) {
		return false
	}
	effect := s[colon+1:]
	cleanEffect := effect
	if hasRegion {
		cleanEffect = stripRegionMarkers(effect)
	}
	switch cleanEffect {
	case "NoSchedule", "NoExecute", "PreferNoSchedule":
	default:
		return false
	}

	writeSeg := func(seg, style string) {
		out.WriteString(style)
		if !hasRegion {
			out.WriteString(seg)
			return
		}
		writeRegionHighlighted(out, seg, pal.match, style)
	}

	head := s[:colon]
	if eq := strings.IndexByte(head, '='); eq > 0 {
		writeSeg(head[:eq], pal.subKey)
		out.WriteString(pal.colon)
		out.WriteByte('=')
		if eq+1 < len(head) {
			writeSeg(head[eq+1:], pal.val)
		}
	} else {
		writeSeg(head, pal.subKey)
	}
	out.WriteString(pal.colon)
	out.WriteByte(':')
	writeSeg(effect, pal.warn)
	return true
}

func writeDescribeTokens(out *strings.Builder, s string, hasRegion, pressureRow, readinessRow bool, pal describePalette) {
	inMatch := false
	writeSeg := func(seg, style string) {
		if !inMatch {
			out.WriteString(style)
		}
		if !hasRegion {
			out.WriteString(seg)
			return
		}
		inMatch = writeRegionHighlightedState(out, seg, pal.match, style, inMatch)
	}

	pos := 0
	n := len(s)
	tokIdx := 0
	for pos < n {
		if isYAMLWhitespace(s[pos]) {
			wsStart := pos
			for pos < n && isYAMLWhitespace(s[pos]) {
				pos++
			}
			out.WriteString(s[wsStart:pos])
			continue
		}
		tokStart := pos
		for pos < n && !isYAMLWhitespace(s[pos]) {
			pos++
		}
		tok := s[tokStart:pos]
		style := pal.val
		if !((pressureRow || readinessRow) && tokIdx == 0) {
			style = semanticTokenStyle(tok, pressureRow, readinessRow, pal)
		}
		writeSeg(tok, style)
		tokIdx++
	}
}

func writeRegionHighlightedState(out *strings.Builder, s, matchPrefix, restore string, inMatch bool) bool {
	for i := 0; i < len(s); {
		if i+2 < len(s) && s[i] == '<' && s[i+1] == '<' && s[i+2] == '<' {
			if end := strings.Index(s[i+3:], ">>>"); end >= 0 {
				tag := s[i+3 : i+3+end]
				out.WriteByte('[')
				out.WriteString(tag)
				out.WriteByte(']')
				if matchPrefix != "" {
					if tag == `""` {
						inMatch = false
						out.WriteString("[-::-]")
						out.WriteString(restore)
					} else {
						inMatch = true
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
	return inMatch
}

func semanticTokenStyle(tok string, pressureRow, readinessRow bool, pal describePalette) string {
	clean := tok
	if strings.Contains(clean, "<<<") {
		clean = stripRegionMarkers(clean)
	}
	switch clean {
	case "<none>", "<unset>":
		return pal.muted
	case "True":
		if pressureRow {
			return pal.bad
		}
		return pal.good
	case "False":
		if pressureRow {
			return pal.good
		}
		if readinessRow {
			return pal.bad
		}
		return pal.muted
	case "Normal", "Running", "Ready", "Succeeded", "Active", "Bound", "Healthy",
		"Pulled", "Created", "Started", "Scheduled":
		return pal.good
	case "Pending", "Terminating", "ContainerCreating", "Unknown",
		"NoSchedule", "NoExecute", "PreferNoSchedule":
		return pal.warn
	case "Warning", "Error", "Failed", "CrashLoopBackOff", "OOMKilled",
		"BackOff", "Evicted", "Unhealthy", "ImagePullBackOff", "ErrImagePull",
		"CreateContainerConfigError", "NodeNotReady", "FailedScheduling",
		"FailedMount", "Killing":
		return pal.bad
	default:
		return pal.val
	}
}

func stripRegionMarkers(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		if i+2 < len(s) && s[i] == '<' && s[i+1] == '<' && s[i+2] == '<' {
			if end := strings.Index(s[i+3:], ">>>"); end >= 0 {
				i += 3 + end + 3
				continue
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

func isDashRule(line string) bool {
	return isCharRule(line, '-')
}

func isEqRule(line string) bool {
	return isCharRule(line, '=')
}

func isCharRule(line string, ch byte) bool {
	count := 0
	for i := range len(line) {
		switch line[i] {
		case ch:
			count++
		case ' ', '\t':
		default:
			return false
		}
	}
	return count >= 3
}

func isCountSummary(after string) bool {
	t := strings.TrimSpace(after)
	return strings.HasPrefix(t, "(") && strings.HasSuffix(t, ")")
}

func isMajorDescribeSection(key string) bool {
	switch key {
	case "Labels", "Annotations", "Taints", "Selector", "Conditions", "Addresses",
		"Capacity", "Allocatable", "System Info", "Non-terminated Pods",
		"Allocated resources", "Init Containers", "Containers", "Volumes", "Events":
		return true
	}
	return false
}

func isNegativeConditionRow(trimmed string) bool {
	return strings.HasPrefix(trimmed, "NetworkUnavailable") ||
		strings.HasPrefix(trimmed, "MemoryPressure") ||
		strings.HasPrefix(trimmed, "DiskPressure") ||
		strings.HasPrefix(trimmed, "PIDPressure")
}

func isPositiveConditionRow(trimmed string) bool {
	return strings.HasPrefix(trimmed, "Ready ") ||
		strings.HasPrefix(trimmed, "Initialized ") ||
		strings.HasPrefix(trimmed, "ContainersReady ") ||
		strings.HasPrefix(trimmed, "PodScheduled ")
}

func findLabelEquals(s string) int {
	eq := strings.IndexByte(s, '=')
	if eq <= 0 {
		return -1
	}
	key := s[:eq]
	if strings.ContainsAny(key, " \t{}\"") {
		return -1
	}
	for i := range len(key) {
		b := key[i]
		if (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') ||
			b == '.' || b == '/' || b == '-' || b == '_' {
			continue
		}
		return -1
	}
	return eq
}

func isAnnotationKey(s string) bool {
	if s == "" || strings.ContainsAny(s, " \t{}\"") {
		return false
	}
	hasSep := false
	for i := range len(s) {
		b := s[i]
		if b == '/' || b == '.' {
			hasSep = true
			continue
		}
		if (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') ||
			b == '-' || b == '_' {
			continue
		}
		return false
	}
	return hasSep
}
