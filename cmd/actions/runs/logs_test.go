// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package runs

import (
	"testing"
)

func TestRunsLogsFlags(t *testing.T) {
	cmd := CmdRunsLogs

	// Test that required flags exist
	expectedFlags := []string{"follow", "job"}

	for _, flagName := range expectedFlags {
		found := false
		for _, flag := range cmd.Flags {
			if flag.Names()[0] == flagName {
				found = true
				break
			}
		}

		if !found {
			t.Errorf("Expected flag %s not found in CmdRunsLogs", flagName)
		}
	}

	// Test command properties
	if cmd.Name != "logs" {
		t.Errorf("Expected command name 'logs', got %s", cmd.Name)
	}

	if cmd.Usage == "" {
		t.Error("Logs command should have usage text")
	}

	if cmd.Description == "" {
		t.Error("Logs command should have description")
	}

	if cmd.ArgsUsage != "<run-id>" {
		t.Errorf("Expected ArgsUsage '<run-id>', got %s", cmd.ArgsUsage)
	}
}

func TestRunsShowFlags(t *testing.T) {
	cmd := CmdRunsShow

	// Test that required flags exist
	expectedFlags := []string{"output"}

	for _, flagName := range expectedFlags {
		found := false
		for _, flag := range cmd.Flags {
			if flag.Names()[0] == flagName {
				found = true
				break
			}
		}

		if !found {
			t.Errorf("Expected flag %s not found in CmdRunsShow", flagName)
		}
	}

	// Test command properties
	if cmd.Name != "show" {
		t.Errorf("Expected command name 'show', got %s", cmd.Name)
	}

	if cmd.Usage == "" {
		t.Error("Show command should have usage text")
	}

	if cmd.Description == "" {
		t.Error("Show command should have description")
	}

	if cmd.ArgsUsage != "<run-id>" {
		t.Errorf("Expected ArgsUsage '<run-id>', got %s", cmd.ArgsUsage)
	}
}