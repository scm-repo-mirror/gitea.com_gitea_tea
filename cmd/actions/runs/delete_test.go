// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package runs

import (
	"testing"
)

func TestRunsDeleteFlags(t *testing.T) {
	cmd := CmdRunsDelete

	expectedFlags := []string{"output", "remote", "login", "repo", "confirm"}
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

	if cmd.Name != "delete" {
		t.Errorf("Expected command name 'delete', got %s", cmd.Name)
	}

	expectedAliases := []string{"remove", "rm", "cancel"}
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

func TestRunsDeleteArgsUsage(t *testing.T) {
	cmd := CmdRunsDelete
	if cmd.ArgsUsage != "<run-id>" {
		t.Errorf("Expected ArgsUsage '<run-id>', got %s", cmd.ArgsUsage)
	}
}
