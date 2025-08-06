// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	"fmt"
	"strings"
	"testing"

	"code.gitea.io/tea/modules/utils"
)

// Test helper functions for bulk operations
func TestParsePRIndexes(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		expected []int64
		hasError bool
	}{
		{
			name:     "Valid single index",
			args:     []string{"123"},
			expected: []int64{123},
			hasError: false,
		},
		{
			name:     "Valid multiple indexes",
			args:     []string{"123", "456", "789"},
			expected: []int64{123, 456, 789},
			hasError: false,
		},
		{
			name:     "Invalid index",
			args:     []string{"123", "abc"},
			expected: nil,
			hasError: true,
		},
		{
			name:     "Empty args",
			args:     []string{},
			expected: []int64{},
			hasError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result []int64
			var err error

			// Parse each argument using the existing utils.ArgToIndex function
			for _, arg := range tt.args {
				idx, parseErr := utils.ArgToIndex(arg)
				if parseErr != nil {
					err = parseErr
					break
				}
				result = append(result, idx)
			}

			if tt.hasError {
				if err == nil {
					t.Errorf("Expected error but got none for input %v", tt.args)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error for input %v: %v", tt.args, err)
				}
				
				if len(result) != len(tt.expected) {
					t.Errorf("Expected %d indexes, got %d", len(tt.expected), len(result))
					return
				}
				
				for i, expected := range tt.expected {
					if result[i] != expected {
						t.Errorf("Expected index %d, got %d at position %d", expected, result[i], i)
					}
				}
			}
		})
	}
}

func TestParseLabelsString(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "Single label",
			input:    "bug",
			expected: []string{"bug"},
		},
		{
			name:     "Multiple labels",
			input:    "bug,enhancement,help-wanted",
			expected: []string{"bug", "enhancement", "help-wanted"},
		},
		{
			name:     "Labels with spaces",
			input:    "bug, enhancement, help wanted",
			expected: []string{"bug", "enhancement", "help wanted"},
		},
		{
			name:     "Empty string",
			input:    "",
			expected: []string{},
		},
		{
			name:     "Single label with spaces",
			input:    "  bug  ",
			expected: []string{"bug"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseLabelsString(tt.input)
			
			if len(result) != len(tt.expected) {
				t.Errorf("Expected %d labels, got %d", len(tt.expected), len(result))
				return
			}
			
			for i, expected := range tt.expected {
				if result[i] != expected {
					t.Errorf("Expected label %q, got %q at position %d", expected, result[i], i)
				}
			}
		})
	}
}

func TestFormatBulkResult(t *testing.T) {
	tests := []struct {
		name          string
		operation     string
		successCount  int
		failureCount  int
		expectedParts []string
	}{
		{
			name:          "All succeeded",
			operation:     "closed",
			successCount:  3,
			failureCount:  0,
			expectedParts: []string{"✅", "Successfully closed 3"},
		},
		{
			name:          "Some failed",
			operation:     "reopened",
			successCount:  2,
			failureCount:  1,
			expectedParts: []string{"✅", "Successfully reopened 2", "❌", "Failed"},
		},
		{
			name:          "All failed",
			operation:     "labeled",
			successCount:  0,
			failureCount:  2,
			expectedParts: []string{"❌", "Failed"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatBulkResult(tt.operation, tt.successCount, tt.failureCount)
			
			for _, part := range tt.expectedParts {
				if !strings.Contains(result, part) {
					t.Errorf("Expected result to contain %q, got %q", part, result)
				}
			}
		})
	}
}

// Helper functions that would be used in the actual bulk operations
func parseLabelsString(labelsStr string) []string {
	if labelsStr == "" {
		return []string{}
	}
	
	labels := strings.Split(labelsStr, ",")
	var result []string
	for _, label := range labels {
		trimmed := strings.TrimSpace(label)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func formatBulkResult(operation string, successCount, failureCount int) string {
	var parts []string
	
	if successCount > 0 {
		parts = append(parts, fmt.Sprintf("✅ Successfully %s %d pull request(s)", operation, successCount))
	}
	
	if failureCount > 0 {
		parts = append(parts, fmt.Sprintf("❌ Failed to %s %d pull request(s)", operation, failureCount))
	}
	
	return strings.Join(parts, "\n")
}

func TestValidateBulkIndexes(t *testing.T) {
	tests := []struct {
		name     string
		indexes  []int64
		hasError bool
	}{
		{
			name:     "Valid indexes",
			indexes:  []int64{1, 2, 3},
			hasError: false,
		},
		{
			name:     "Empty list",
			indexes:  []int64{},
			hasError: true,
		},
		{
			name:     "Single index",
			indexes:  []int64{123},
			hasError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateBulkIndexes(tt.indexes)
			
			if tt.hasError && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.hasError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

func validateBulkIndexes(indexes []int64) error {
	if len(indexes) == 0 {
		return fmt.Errorf("no pull request indexes provided")
	}
	return nil
}