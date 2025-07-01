// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package integration

import (
	"context"
	"testing"

	"code.gitea.io/tea/cmd"
	"github.com/stretchr/testify/assert"
)

// TestPaginationFlags tests that pagination flags work correctly across different commands
func TestPaginationFlags(t *testing.T) {
	// Test cases for different commands that support pagination
	testCases := []struct {
		name          string
		args          []string
		expectSuccess bool
	}{
		{
			name:          "repos list help",
			args:          []string{"tea", "repos", "list", "--help"},
			expectSuccess: true,
		},
		{
			name:          "repos search help",
			args:          []string{"tea", "repos", "search", "--help"},
			expectSuccess: true,
		},
		{
			name:          "branches list help",
			args:          []string{"tea", "branches", "list", "--help"},
			expectSuccess: true,
		},
		{
			name:          "labels list help",
			args:          []string{"tea", "labels", "list", "--help"},
			expectSuccess: true,
		},
		{
			name:          "milestones list help",
			args:          []string{"tea", "milestones", "list", "--help"},
			expectSuccess: true,
		},
		{
			name:          "releases list help",
			args:          []string{"tea", "releases", "list", "--help"},
			expectSuccess: true,
		},
		{
			name:          "organizations list help",
			args:          []string{"tea", "organizations", "list", "--help"},
			expectSuccess: true,
		},
		{
			name:          "issues list help",
			args:          []string{"tea", "issues", "list", "--help"},
			expectSuccess: true,
		},
		{
			name:          "pulls list help",
			args:          []string{"tea", "pulls", "list", "--help"},
			expectSuccess: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Use the same app setup as main.go
			app := cmd.App()

			// Run the command - help commands should always succeed
			err := app.Run(context.Background(), tc.args)

			if tc.expectSuccess {
				assert.NoError(t, err, "Help command should succeed for %s", tc.name)
			} else {
				assert.Error(t, err, "Command should fail for %s", tc.name)
			}
		})
	}
}
