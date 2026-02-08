// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package theme

import "testing"

func TestBackgroundFromColorFGBG(t *testing.T) {
	tests := []struct {
		name     string
		value    string
		wantOk   bool
		wantDark bool
	}{
		{name: "empty", value: "", wantOk: false},
		{name: "invalid", value: "foo", wantOk: false},
		{name: "dark", value: "15;0", wantOk: true, wantDark: true},
		{name: "light", value: "0;15", wantOk: true, wantDark: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotDark, gotOk := backgroundFromColorFGBG(tt.value)
			if gotOk != tt.wantOk {
				t.Fatalf("expected ok=%v, got %v", tt.wantOk, gotOk)
			}
			if !gotOk {
				return
			}
			if gotDark != tt.wantDark {
				t.Fatalf("expected dark=%v, got %v", tt.wantDark, gotDark)
			}
		})
	}
}
