// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package integration

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestPaginationFlags tests that pagination flags work correctly across different commands
func TestPaginationFlags(t *testing.T) {
	// Skip if we don't have a working gitea instance
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Build the tea binary for testing
	teaBinary := buildTeaBinary(t)
	defer os.Remove(teaBinary)

	// Test cases for different commands that support pagination
	testCases := []struct {
		name           string
		command        []string
		expectHelpText string
	}{
		{
			name:           "repos list",
			command:        []string{"repos", "list", "--help"},
			expectHelpText: "specify page, default is 1",
		},
		{
			name:           "repos search",
			command:        []string{"repos", "search", "--help"},
			expectHelpText: "specify limit of items per page",
		},
		{
			name:           "branches list",
			command:        []string{"branches", "list", "--help"},
			expectHelpText: "--page int, -p int",
		},
		{
			name:           "labels list",
			command:        []string{"labels", "list", "--help"},
			expectHelpText: "--limit int, --lm int",
		},
		{
			name:           "milestones list",
			command:        []string{"milestones", "list", "--help"},
			expectHelpText: "specify page, default is 1",
		},
		{
			name:           "releases list",
			command:        []string{"releases", "list", "--help"},
			expectHelpText: "specify limit of items per page",
		},
		{
			name:           "organizations list",
			command:        []string{"organizations", "list", "--help"},
			expectHelpText: "--page int, -p int",
		},
		{
			name:           "issues list",
			command:        []string{"issues", "list", "--help"},
			expectHelpText: "--limit int, --lm int",
		},
		{
			name:           "pulls list",
			command:        []string{"pulls", "list", "--help"},
			expectHelpText: "specify page, default is 1",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Run the help command
			cmd := exec.Command(teaBinary, tc.command...)
			output, err := cmd.CombinedOutput()

			// We expect this to succeed (help should always work)
			assert.NoError(t, err, "Help command should succeed for %s", tc.name)

			outputStr := string(output)

			// Verify that the help text contains the expected pagination information
			assert.Contains(t, outputStr, tc.expectHelpText,
				"Help text should contain pagination info for %s", tc.name)

			// Verify that both -p and --lm flags are present as integer flags
			assert.Contains(t, outputStr, "--page int, -p int",
				"Should show page as integer flag for %s", tc.name)
			assert.Contains(t, outputStr, "--limit int, --lm int",
				"Should show limit as integer flag for %s", tc.name)
		})
	}
}

// TestPaginationFlagsIntegers tests that the pagination flags are properly parsed as integers
func TestPaginationFlagsIntegers(t *testing.T) {
	// Skip if we don't have a working gitea instance
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Build the tea binary for testing
	teaBinary := buildTeaBinary(t)
	defer os.Remove(teaBinary)

	// Test various integer values with repos list command (which we know works)
	testCases := []struct {
		name          string
		args          []string
		shouldSucceed bool
	}{
		{
			name:          "valid page and limit",
			args:          []string{"repos", "list", "-p", "1", "--lm", "5"},
			shouldSucceed: true,
		},
		{
			name:          "valid page alias",
			args:          []string{"repos", "list", "--page", "2"},
			shouldSucceed: true,
		},
		{
			name:          "valid limit alias",
			args:          []string{"repos", "list", "--limit", "10"},
			shouldSucceed: true,
		},
		{
			name:          "invalid page (non-integer)",
			args:          []string{"repos", "list", "-p", "abc"},
			shouldSucceed: false,
		},
		{
			name:          "invalid limit (non-integer)",
			args:          []string{"repos", "list", "--lm", "xyz"},
			shouldSucceed: false,
		},
		{
			name:          "zero values (should work)",
			args:          []string{"repos", "list", "-p", "0", "--lm", "0"},
			shouldSucceed: true,
		},
		{
			name:          "negative page (should work but might give empty results)",
			args:          []string{"repos", "list", "-p", "-1"},
			shouldSucceed: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(teaBinary, tc.args...)
			_, err := cmd.CombinedOutput()

			if tc.shouldSucceed {
				// For successful cases, we don't care about the exact error
				// (could be network issues, no login, etc), just that it's not a flag parsing error
				if err != nil {
					// Check if it's a flag parsing error vs other errors
					exitError, ok := err.(*exec.ExitError)
					if ok {
						// Flag parsing errors typically exit with code 2 in cli/v3
						assert.NotEqual(t, 2, exitError.ExitCode,
							"Should not be a flag parsing error for %s", tc.name)
					}
				}
			} else {
				// For invalid cases, we expect a flag parsing error
				assert.Error(t, err, "Should fail with invalid input for %s", tc.name)
			}
		})
	}
}

// buildTeaBinary builds the tea binary for testing
func buildTeaBinary(t *testing.T) string {
	// Create a temporary file for the binary
	tmpDir := t.TempDir()
	binaryPath := filepath.Join(tmpDir, "tea")

	// Build the binary
	cmd := exec.CommandContext(context.Background(), "go", "build", "-mod=readonly", "-o", binaryPath, ".")
	cmd.Dir = getTeaRootDir(t)

	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "Failed to build tea binary: %s", string(output))

	return binaryPath
}

// getTeaRootDir finds the root directory of the tea project
func getTeaRootDir(t *testing.T) string {
	// Start from current directory and walk up to find go.mod
	dir, err := os.Getwd()
	require.NoError(t, err)

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			// Check if this is the tea project by looking for main.go
			if _, err := os.Stat(filepath.Join(dir, "main.go")); err == nil {
				return dir
			}
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("Could not find tea project root directory")
		}
		dir = parent
	}
}
