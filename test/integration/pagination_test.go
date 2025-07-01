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

// TestPaginationFlagsParsing tests that integer pagination flags are parsed correctly
func TestPaginationFlagsParsing(t *testing.T) {
	testCases := []struct {
		name          string
		args          []string
		expectSuccess bool
		description   string
	}{
		{
			name:          "valid page flag",
			args:          []string{"tea", "repos", "list", "-p", "2", "--help"},
			expectSuccess: true,
			description:   "Valid page flag should be accepted",
		},
		{
			name:          "valid limit flag",
			args:          []string{"tea", "repos", "list", "--lm", "10", "--help"},
			expectSuccess: true,
			description:   "Valid limit flag should be accepted",
		},
		{
			name:          "both flags",
			args:          []string{"tea", "repos", "list", "-p", "1", "--lm", "5", "--help"},
			expectSuccess: true,
			description:   "Both pagination flags should work together",
		},
		{
			name:          "zero values",
			args:          []string{"tea", "repos", "list", "-p", "0", "--lm", "0", "--help"},
			expectSuccess: true,
			description:   "Zero values should be valid",
		},
		{
			name:          "invalid page value",
			args:          []string{"tea", "repos", "list", "-p", "abc", "--help"},
			expectSuccess: false,
			description:   "Non-integer page value should be rejected",
		},
		{
			name:          "invalid limit value",
			args:          []string{"tea", "repos", "list", "--lm", "xyz", "--help"},
			expectSuccess: false,
			description:   "Non-integer limit value should be rejected",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Use the same app setup as main.go
			app := cmd.App()

			// Run the command
			err := app.Run(context.Background(), tc.args)

			if tc.expectSuccess {
				assert.NoError(t, err, tc.description)
			} else {
				assert.Error(t, err, tc.description)
			}
		})
	}
}
