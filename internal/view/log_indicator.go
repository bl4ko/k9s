// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"sync/atomic"

	"github.com/bl4ko/k9s/internal/config"
	"github.com/rivo/tview"
)

const spacer = "     "

// LogIndicator represents a log view indicator.
type LogIndicator struct {
	*tview.TextView

	styles                     *config.Styles
	scrollStatus               int32
	indicator                  []byte
	fullScreen                 bool
	textWrap                   bool
	showTime                   bool
	allContainers              bool
	shouldDisplayAllContainers bool
	columnLock                 bool
}

// NewLogIndicator returns a new indicator.
func NewLogIndicator(cfg *config.Config, styles *config.Styles, allContainers bool) *LogIndicator {
	l := LogIndicator{
		styles:                     styles,
		TextView:                   tview.NewTextView(),
		indicator:                  make([]byte, 0, 100),
		scrollStatus:               1,
		fullScreen:                 cfg.K9s.UI.DefaultsToFullScreen,
		textWrap:                   cfg.K9s.Logger.TextWrap,
		showTime:                   cfg.K9s.Logger.ShowTime,
		shouldDisplayAllContainers: allContainers,
		columnLock:                 cfg.K9s.Logger.ColumnLock,
	}

	if cfg.K9s.Logger.DisableAutoscroll {
		l.scrollStatus = 0
	}

	l.StylesChanged(styles)
	styles.AddListener(&l)
	l.SetTextAlign(tview.AlignCenter)
	l.SetDynamicColors(true)

	return &l
}

// StylesChanged notifies listener the skin changed.
func (l *LogIndicator) StylesChanged(styles *config.Styles) {
	l.SetBackgroundColor(styles.K9s.Views.Log.Indicator.BgColor.Color())
	l.SetTextColor(styles.K9s.Views.Log.Indicator.FgColor.Color())
	l.Refresh()
}

// AutoScroll reports the current scrolling status.
func (l *LogIndicator) AutoScroll() bool {
	return atomic.LoadInt32(&l.scrollStatus) == 1
}

// ColumnLock reports the current column lock mode.
func (l *LogIndicator) ColumnLock() bool {
	return l.columnLock
}

// Timestamp reports the current timestamp mode.
func (l *LogIndicator) Timestamp() bool {
	return l.showTime
}

// TextWrap reports the current wrap mode.
func (l *LogIndicator) TextWrap() bool {
	return l.textWrap
}

// FullScreen reports the current screen mode.
func (l *LogIndicator) FullScreen() bool {
	return l.fullScreen
}

// ToggleColumnLock toggles the current column lock mode.
func (l *LogIndicator) ToggleColumnLock() {
	l.columnLock = !l.columnLock
}

// ToggleTimestamp toggles the current timestamp mode.
func (l *LogIndicator) ToggleTimestamp() {
	l.showTime = !l.showTime
}

// ToggleFullScreen toggles the screen mode.
func (l *LogIndicator) ToggleFullScreen() {
	l.fullScreen = !l.fullScreen
	l.Refresh()
}

// ToggleTextWrap toggles the wrap mode.
func (l *LogIndicator) ToggleTextWrap() {
	l.textWrap = !l.textWrap
	l.Refresh()
}

// ToggleAutoScroll toggles the scroll mode.
func (l *LogIndicator) ToggleAutoScroll() {
	var val int32 = 1
	if l.AutoScroll() {
		val = 0
	}
	atomic.StoreInt32(&l.scrollStatus, val)
	l.Refresh()
}

// ToggleAllContainers toggles the all-containers mode.
func (l *LogIndicator) ToggleAllContainers() {
	l.allContainers = !l.allContainers
	l.Refresh()
}

func (l *LogIndicator) reset() {
	l.Clear()
	l.indicator = l.indicator[:0]
}

func (l *LogIndicator) appendToggle(label string, on bool, onColor, offColor, tail string) {
	l.indicator = append(l.indicator, "[::b]"...)
	l.indicator = append(l.indicator, label...)
	l.indicator = append(l.indicator, ":["...)
	if on {
		l.indicator = append(l.indicator, onColor...)
		l.indicator = append(l.indicator, "::b]On[-::] "...)
	} else {
		l.indicator = append(l.indicator, offColor...)
		l.indicator = append(l.indicator, "::d]Off[-::]"...)
	}
	l.indicator = append(l.indicator, tail...)
}

// Refresh updates the view.
func (l *LogIndicator) Refresh() {
	l.reset()

	onColor := string(l.styles.K9s.Views.Log.Indicator.ToggleOnColor)
	offColor := string(l.styles.K9s.Views.Log.Indicator.ToggleOffColor)

	if l.shouldDisplayAllContainers {
		l.appendToggle("AllContainers", l.allContainers, onColor, offColor, spacer)
	}
	l.appendToggle("Autoscroll", l.AutoScroll(), onColor, offColor, spacer)
	l.appendToggle("ColumnLock", l.ColumnLock(), onColor, offColor, spacer)
	l.appendToggle("FullScreen", l.FullScreen(), onColor, offColor, spacer)
	l.appendToggle("Timestamps", l.Timestamp(), onColor, offColor, spacer)
	l.appendToggle("Wrap", l.TextWrap(), onColor, offColor, "")

	_, _ = l.Write(l.indicator)
}
