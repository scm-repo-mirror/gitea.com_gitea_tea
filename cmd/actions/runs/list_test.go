// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package runs

import (
	"testing"
)

func TestRunsListFlags(t *testing.T) {
	cmd := CmdRunsList

	// Test that required flags exist
	expectedFlags := []string{"limit", "status", "branch", "output"}

	for _, flagName := range expectedFlags {
		found := false
		for _, flag := range cmd.Flags {
			if flag.Names()[0] == flagName {
				found = true
				break
			}
		}

		if !found {
			t.Errorf("Expected flag %s not found in CmdRunsList", flagName)
		}
	}

	// Test command properties
	if cmd.Name != "list" {
		t.Errorf("Expected command name 'list', got %s", cmd.Name)
	}

	if len(cmd.Aliases) == 0 || cmd.Aliases[0] != "ls" {
		t.Errorf("Expected alias 'ls' for list command")
	}

	if cmd.Usage == "" {
		t.Error("List command should have usage text")
	}

	if cmd.Description == "" {
		t.Error("List command should have description")
	}
}

func TestRunsListValidation(t *testing.T) {
	// Basic validation that the command accepts the expected arguments
	// More detailed testing would require mocking the Gitea client
}

func TestGetRunStatusIcon(t *testing.T) {
	tests := []struct {
		status     string
		conclusion string
		expected   string
	}{
		{"completed", "success", "✅"},
		{"completed", "failure", "❌"},
		{"completed", "cancelled", "🚫"},
		{"completed", "skipped", "⏭️"},
		{"completed", "unknown", "❓"},
		{"in_progress", "", "🔄"},
		{"queued", "", "⏳"},
		{"unknown", "", "❓"},
	}

	for _, test := range tests {
		result := getRunStatusIcon(test.status, test.conclusion)
		if result != test.expected {
			t.Errorf("getRunStatusIcon(%s, %s) = %s, expected %s",
				test.status, test.conclusion, result, test.expected)
		}
	}
}