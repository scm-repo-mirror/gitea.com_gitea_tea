// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v3"
)

func TestCloseCommandMetadata(t *testing.T) {
	cmd := &CmdPullsClose

	assert.Equal(t, "close", cmd.Name)
	assert.Equal(t, "Change state of one or more pull requests to 'closed'", cmd.Usage)
	assert.Equal(t, `Change state of one or more pull requests to 'closed'`, cmd.Description)
	assert.Equal(t, "<pull index> [<pull index>...]", cmd.ArgsUsage)
	assert.NotNil(t, cmd.Action)
}

func TestCloseCommandFlags(t *testing.T) {
	cmd := &CmdPullsClose

	expectedFlags := []string{
		"confirm",
	}

	for _, flagName := range expectedFlags {
		found := false
		for _, flag := range cmd.Flags {
			if flag.Names()[0] == flagName {
				found = true
				break
			}
		}
		assert.True(t, found, "Expected flag %s not found", flagName)
	}

	// Check that confirm flag has correct aliases
	for _, flag := range cmd.Flags {
		if flag.Names()[0] == "confirm" {
			if boolFlag, ok := flag.(*cli.BoolFlag); ok {
				assert.Contains(t, boolFlag.Aliases, "y")
				assert.Equal(t, "confirm close without prompting", boolFlag.Usage)
			}
		}
	}
}
