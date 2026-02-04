// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package runs

import (
	"testing"
)

func TestRunsViewFlags(t *testing.T) {
	cmd := CmdRunsView

	expectedFlags := []string{"output", "remote", "login", "repo", "jobs"}
	for _, flagName := range expectedFlags {
		found := false
		for _, flag := range cmd.Flags {
			if flag.Names()[0] == flagName {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected flag %s not found", flagName)
		}
	}

	if cmd.Name != "view" {
		t.Errorf("Expected command name 'view', got %s", cmd.Name)
	}

	expectedAliases := []string{"show", "get"}
	for _, alias := range expectedAliases {
		found := false
		for _, cmdAlias := range cmd.Aliases {
			if cmdAlias == alias {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected alias %s not found", alias)
		}
	}
}

func TestRunsViewArgsUsage(t *testing.T) {
	cmd := CmdRunsView
	if cmd.ArgsUsage != "<run-id>" {
		t.Errorf("Expected ArgsUsage '<run-id>', got %s", cmd.ArgsUsage)
	}
}
