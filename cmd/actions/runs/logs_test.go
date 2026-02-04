// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package runs

import (
	"testing"
)

func TestRunsLogsFlags(t *testing.T) {
	cmd := CmdRunsLogs

	expectedFlags := []string{"output", "remote", "login", "repo", "job", "follow"}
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

	if cmd.Name != "logs" {
		t.Errorf("Expected command name 'logs', got %s", cmd.Name)
	}

	expectedAliases := []string{"log"}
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

func TestRunsLogsArgsUsage(t *testing.T) {
	cmd := CmdRunsLogs
	if cmd.ArgsUsage != "<run-id>" {
		t.Errorf("Expected ArgsUsage '<run-id>', got %s", cmd.ArgsUsage)
	}
}
