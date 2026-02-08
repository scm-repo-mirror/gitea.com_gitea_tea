// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package theme

import (
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// ConfigureLipglossBackground avoids terminal status report queries by
// pre-configuring the background color when we can infer it from the
// environment.
func ConfigureLipglossBackground() {
	if dark, ok := backgroundFromColorFGBG(os.Getenv("COLORFGBG")); ok {
		lipgloss.SetHasDarkBackground(dark)
		return
	}

	term := strings.ToLower(os.Getenv("TERM"))
	if strings.Contains(term, "rxvt") {
		// Assume dark background on rxvt to avoid OSC/DSR probes that
		// can leak into the shell prompt.
		lipgloss.SetHasDarkBackground(true)
	}
}

func backgroundFromColorFGBG(value string) (bool, bool) {
	if !strings.Contains(value, ";") {
		return false, false
	}

	parts := strings.Split(value, ";")
	idx, err := strconv.Atoi(parts[len(parts)-1])
	if err != nil {
		return false, false
	}

	c := termenv.ConvertToRGB(termenv.ANSIColor(idx))
	_, _, l := c.Hsl()
	return l < 0.5, true
}
