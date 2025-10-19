// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v3"
)

func TestMergeCommandMetadata(t *testing.T) {
	cmd := &CmdPullsMerge

	assert.Equal(t, "merge", cmd.Name)
	assert.Contains(t, cmd.Aliases, "m")
	assert.Equal(t, "Merge a pull request", cmd.Usage)
	assert.Equal(t, "Merge a pull request", cmd.Description)
	assert.Equal(t, "<pull index>", cmd.ArgsUsage)
	assert.NotNil(t, cmd.Action)
}

func TestMergeCommandFlags(t *testing.T) {
	cmd := &CmdPullsMerge

	expectedFlags := []string{
		"confirm",
		"style",
		"title",
		"message",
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
				assert.Equal(t, "confirm merge without prompting", boolFlag.Usage)
			}
		}
	}
}
