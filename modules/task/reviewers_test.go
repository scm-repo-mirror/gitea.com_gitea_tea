// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package task

import (
	"regexp"
	"testing"
)

func TestMatchesPattern(t *testing.T) {
	tests := []struct {
		name     string
		pattern  string
		file     string
		expected bool
	}{
		{"Wildcard all", "*", "any-file.txt", true},
		{"Extension match", "*.go", "main.go", true},
		{"Extension no match", "*.go", "main.js", false},
		{"Exact match", "Dockerfile", "Dockerfile", true},
		{"Exact no match", "Dockerfile", "dockerfile", false},
		{"Path with wildcard", "src/*.go", "src/main.go", true},
		{"Path no match", "src/*.go", "lib/main.go", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := matchesPattern(tt.pattern, tt.file)
			if result != tt.expected {
				t.Errorf("matchesPattern(%q, %q) = %v, want %v", tt.pattern, tt.file, result, tt.expected)
			}
		})
	}
}

func TestFindCodeOwnersForFiles(t *testing.T) {
	codeOwners := []*CodeOwner{
		{Pattern: "*.go", Owners: []string{"go-team"}},
		{Pattern: "*.js", Owners: []string{"js-team"}},
		{Pattern: "frontend/*", Owners: []string{"frontend-team"}},
		{Pattern: "docs/*", Owners: []string{"docs-team"}},
		{Pattern: "*", Owners: []string{"global-owner"}}, // Put global pattern last
	}

	tests := []struct {
		name               string
		files              []string
		expectedContains   []string
		minExpectedOwners  int
	}{
		{
			name:               "Go files",
			files:              []string{"main.go", "server.go"},
			expectedContains:   []string{"go-team"},
			minExpectedOwners:  1,
		},
		{
			name:               "Mixed files",
			files:              []string{"main.go", "app.js"},
			expectedContains:   []string{"go-team", "js-team"},
			minExpectedOwners:  2,
		},
		{
			name:               "Unknown files",
			files:              []string{"unknown.txt"},
			expectedContains:   []string{"global-owner"},
			minExpectedOwners:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FindCodeOwnersForFiles(codeOwners, tt.files)
			
			if len(result) < tt.minExpectedOwners {
				t.Errorf("Expected at least %d owners, got %d: %v", tt.minExpectedOwners, len(result), result)
			}
			
			// Check that expected owners are present
			resultMap := make(map[string]bool)
			for _, owner := range result {
				resultMap[owner] = true
			}
			
			for _, expectedOwner := range tt.expectedContains {
				if !resultMap[expectedOwner] {
					t.Errorf("Expected to find owner %q in result %v", expectedOwner, result)
				}
			}
		})
	}
}

func TestCodeownersPatternToRegex(t *testing.T) {
	tests := []struct {
		name     string
		pattern  string
		file     string
		expected bool
	}{
		{"Simple wildcard", "*.go", "main.go", true},
		{"Simple wildcard no match", "*.go", "main.js", false},
		{"Path wildcard", "src/*.go", "src/main.go", true},
		{"Path wildcard no match", "src/*.go", "lib/main.go", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			regexPattern := codeownersPatternToRegex(tt.pattern)
			result := matchRegexPattern(regexPattern, tt.file)
			if result != tt.expected {
				t.Errorf("Pattern %q converted to %q, matching %q = %v, want %v", 
					tt.pattern, regexPattern, tt.file, result, tt.expected)
			}
		})
	}
}

// Helper function for testing regex matching
func matchRegexPattern(pattern, file string) bool {
	matched, err := regexp.MatchString(pattern, file)
	if err != nil {
		return false
	}
	return matched
}

func TestGetDefaultReviewAssignmentConfig(t *testing.T) {
	config := GetDefaultReviewAssignmentConfig()
	
	if config == nil {
		t.Error("GetDefaultReviewAssignmentConfig() returned nil")
		return
	}
	
	if !config.EnableAutoAssignment {
		t.Error("Expected EnableAutoAssignment to be true")
	}
	
	if config.RequiredReviewers != 1 {
		t.Errorf("Expected RequiredReviewers to be 1, got %d", config.RequiredReviewers)
	}
	
	if !config.UseCodeOwners {
		t.Error("Expected UseCodeOwners to be true")
	}
}