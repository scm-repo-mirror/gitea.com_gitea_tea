// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package theme

import (
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/compat"
)

// MyTheme implements the Theme interface for huh v2
type MyTheme struct{}

// Theme composes a custom theme for huh as defined by the huh v2 Theme interface
func (t MyTheme) Theme(isDark bool) *huh.Styles {
	theme := huh.ThemeCharm(isDark)

	title := compat.AdaptiveColor{Light: lipgloss.Color("#02BA84"), Dark: lipgloss.Color("#02BF87")}
	theme.Focused.Title = theme.Focused.Title.Foreground(title).Bold(true)
	theme.Blurred = theme.Focused
	return theme
}

// GetTheme returns an object that implements the huh v2 Theme interface
func GetTheme() MyTheme {
	var t MyTheme
	return t
}
