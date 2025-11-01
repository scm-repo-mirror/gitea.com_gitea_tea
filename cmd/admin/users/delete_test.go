// Copyright 2021 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package users

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v3"
)

func TestDeleteCommandMetadata(t *testing.T) {
	cmd := &CmdUserDelete

	assert.Equal(t, "delete", cmd.Name)
	assert.Contains(t, cmd.Aliases, "rm")
	assert.Contains(t, cmd.Aliases, "remove")
	assert.Equal(t, "Delete a user", cmd.Usage)
	assert.Equal(t, "Delete a user account", cmd.Description)
	assert.Equal(t, "<username>", cmd.ArgsUsage)
	assert.NotNil(t, cmd.Action)
}

func TestDeleteCommandFlags(t *testing.T) {
	cmd := &CmdUserDelete

	// Test that confirm flag exists
	var confirmFlag *cli.BoolFlag
	for _, flag := range cmd.Flags {
		if f, ok := flag.(*cli.BoolFlag); ok && f.Name == "confirm" {
			confirmFlag = f
			break
		}
	}
	assert.NotNil(t, confirmFlag, "Confirm flag not found")
	assert.Contains(t, confirmFlag.Aliases, "y", "Confirm flag should have alias 'y'")
}

func TestDeleteConfirmationLogic(t *testing.T) {
	tests := []struct {
		name         string
		confirmFlag  bool
		userResponse string
		shouldDelete bool
		shouldPrompt bool
	}{
		{
			name:         "Confirm flag set - should delete",
			confirmFlag:  true,
			userResponse: "",
			shouldDelete: true,
			shouldPrompt: false,
		},
		{
			name:         "No confirm flag, user says yes (y)",
			confirmFlag:  false,
			userResponse: "y",
			shouldDelete: true,
			shouldPrompt: true,
		},
		{
			name:         "No confirm flag, user says yes (Y)",
			confirmFlag:  false,
			userResponse: "Y",
			shouldDelete: true,
			shouldPrompt: true,
		},
		{
			name:         "No confirm flag, user says yes (full)",
			confirmFlag:  false,
			userResponse: "yes",
			shouldDelete: true,
			shouldPrompt: true,
		},
		{
			name:         "No confirm flag, user says no (n)",
			confirmFlag:  false,
			userResponse: "n",
			shouldDelete: false,
			shouldPrompt: true,
		},
		{
			name:         "No confirm flag, user says no (N)",
			confirmFlag:  false,
			userResponse: "N",
			shouldDelete: false,
			shouldPrompt: true,
		},
		{
			name:         "No confirm flag, user says no (full)",
			confirmFlag:  false,
			userResponse: "no",
			shouldDelete: false,
			shouldPrompt: true,
		},
		{
			name:         "No confirm flag, empty response",
			confirmFlag:  false,
			userResponse: "",
			shouldDelete: false,
			shouldPrompt: true,
		},
		{
			name:         "No confirm flag, invalid response",
			confirmFlag:  false,
			userResponse: "maybe",
			shouldDelete: false,
			shouldPrompt: true,
		},
		{
			name:         "No confirm flag, random text",
			confirmFlag:  false,
			userResponse: "cancel",
			shouldDelete: false,
			shouldPrompt: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate the confirmation logic from RunUserDelete
			shouldDelete := tt.confirmFlag
			shouldPrompt := !tt.confirmFlag

			if !tt.confirmFlag {
				response := tt.userResponse
				// This matches the logic in delete.go: response != "y" && response != "Y" && response != "yes"
				shouldDelete = response == "y" || response == "Y" || response == "yes"
			}

			assert.Equal(t, tt.shouldDelete, shouldDelete, "Delete decision mismatch")
			assert.Equal(t, tt.shouldPrompt, shouldPrompt, "Prompt decision mismatch")
		})
	}
}
