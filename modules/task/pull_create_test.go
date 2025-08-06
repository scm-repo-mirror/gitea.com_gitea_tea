// Copyright 2023 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package task

import "testing"

func TestGetDefaultPRTitle(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "Add new feature", want: "Add New Feature"},
		{input: "update-docs: Fix typo", want: "Fix Typo"},
		{input: "remove_long-string", want: "Remove Long String"},
		{input: "Replace_Underscores_With_Spaces", want: "Replace Underscores With Spaces"},
		{input: "  leading-and-trailing-spaces ", want: "Leading And Trailing Spaces"},
		{input: "-----No--Upper--Case-----", want: "No Upper Case"},
		{input: "", want: ""},
	}
	for _, test := range tests {
		got := GetDefaultPRTitle(test.input)
		if got != test.want {
			t.Errorf("GetDefaultPRTitle(%q) = %q, want %q", test.input, got, test.want)
		}
	}
}

func TestIsWIPTitle(t *testing.T) {
	tests := []struct {
		title string
		want  bool
	}{
		{title: "WIP: Add new feature", want: true},
		{title: "[WIP] Fix bug", want: true},
		{title: "WIP Update docs", want: true},
		{title: "DRAFT: New component", want: true},
		{title: "[DRAFT] Refactor code", want: true},
		{title: "wip: lowercase test", want: true},
		{title: "[wip] Mixed case", want: true},
		{title: "draft: Another test", want: true},
		{title: "Regular PR title", want: false},
		{title: "This has WIP in middle", want: false},
		{title: "WIPX: Not a real prefix", want: false},
		{title: "", want: false},
		{title: "  WIP: With spaces  ", want: true},
	}
	for _, test := range tests {
		got := IsWIPTitle(test.title)
		if got != test.want {
			t.Errorf("IsWIPTitle(%q) = %v, want %v", test.title, got, test.want)
		}
	}
}

func TestAddWIPPrefix(t *testing.T) {
	tests := []struct {
		title string
		want  string
	}{
		{title: "Regular title", want: "WIP: Regular title"},
		{title: "WIP: Already has prefix", want: "WIP: Already has prefix"},
		{title: "[WIP] Already has prefix", want: "[WIP] Already has prefix"},
		{title: "DRAFT: Already has prefix", want: "DRAFT: Already has prefix"},
		{title: "", want: "WIP: "},
	}
	for _, test := range tests {
		got := AddWIPPrefix(test.title)
		if got != test.want {
			t.Errorf("AddWIPPrefix(%q) = %q, want %q", test.title, got, test.want)
		}
	}
}

func TestRemoveWIPPrefix(t *testing.T) {
	tests := []struct {
		title string
		want  string
	}{
		{title: "WIP: Test title", want: "Test title"},
		{title: "[WIP] Test title", want: "Test title"},
		{title: "WIP Test title", want: "Test title"},
		{title: "DRAFT: Test title", want: "Test title"},
		{title: "[DRAFT] Test title", want: "Test title"},
		{title: "Draft: Test title", want: "Test title"},
		{title: "wip: lowercase", want: "lowercase"},
		{title: "[wip] Mixed case", want: "Mixed case"},
		{title: "Regular title", want: "Regular title"},
		{title: "This has WIP in middle", want: "This has WIP in middle"},
		{title: "", want: ""},
		{title: "  WIP: With spaces  ", want: "With spaces"},
	}
	for _, test := range tests {
		got := RemoveWIPPrefix(test.title)
		if got != test.want {
			t.Errorf("RemoveWIPPrefix(%q) = %q, want %q", test.title, got, test.want)
		}
	}
}
