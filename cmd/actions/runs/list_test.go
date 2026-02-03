// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package runs

import (
	"testing"
)

func TestRunsListFlags(t *testing.T) {
	cmd := CmdRunsList

	expectedFlags := []string{"output", "remote", "login", "repo", "page", "limit", "status", "branch", "event", "actor", "since", "until"}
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

	if cmd.Name != "list" {
		t.Errorf("Expected command name 'list', got %s", cmd.Name)
	}

	if len(cmd.Aliases) == 0 || cmd.Aliases[0] != "ls" {
		t.Errorf("Expected alias 'ls'")
	}
}
