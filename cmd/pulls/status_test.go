// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	"testing"

	"code.gitea.io/sdk/gitea"
)

func TestGetStatusIcon(t *testing.T) {
	tests := []struct {
		name     string
		state    gitea.StatusState
		expected string
	}{
		{"Success status", gitea.StatusSuccess, "✅"},
		{"Error status", gitea.StatusError, "❌"},
		{"Failure status", gitea.StatusFailure, "❌"},
		{"Warning status", gitea.StatusWarning, "⚠️"},
		{"Pending status", gitea.StatusPending, "🔄"},
		{"Unknown status", gitea.StatusState("unknown"), "❓"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := getStatusIcon(tt.state)
			if result != tt.expected {
				t.Errorf("getStatusIcon(%v) = %v, want %v", tt.state, result, tt.expected)
			}
		})
	}
}

func TestTruncateString(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		maxLen   int
		expected string
	}{
		{"Short string", "hello", 10, "hello"},
		{"Exact length", "hello", 5, "hello"},
		{"Long string", "hello world this is long", 10, "hello w..."},
		{"Very short limit", "hello", 3, "hel"},
		{"Empty string", "", 5, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := truncateString(tt.input, tt.maxLen)
			if result != tt.expected {
				t.Errorf("truncateString(%q, %d) = %q, want %q", tt.input, tt.maxLen, result, tt.expected)
			}
		})
	}
}

func TestCategorizeCheck(t *testing.T) {
	tests := []struct {
		name     string
		context  string
		expected string
	}{
		{"Build context", "continuous-integration/build", "build"},
		{"Test context", "continuous-integration/unit-tests", "test"},
		{"Lint context", "continuous-integration/lint", "quality"},
		{"Security scan", "security/vulnerability-scan", "security"},
		{"Deploy context", "continuous-integration/deploy", "deploy"},
		{"Unknown context", "some/random/context", "other"},
		{"Compile context", "continuous-integration/compile", "build"},
		{"Spec context", "continuous-integration/rspec", "test"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := categorizeCheck(tt.context)
			if result != tt.expected {
				t.Errorf("categorizeCheck(%q) = %q, want %q", tt.context, result, tt.expected)
			}
		})
	}
}

func TestShouldIncludeInFilter(t *testing.T) {
	tests := []struct {
		name     string
		context  string
		filter   string
		expected bool
	}{
		{"All filter includes everything", "any-context", "all", true},
		{"Build filter includes build", "continuous-integration/build", "build", true},
		{"Build filter excludes test", "continuous-integration/test", "build", false},
		{"Test filter includes unit tests", "continuous-integration/unit-tests", "test", true},
		{"Deploy filter includes deploy", "continuous-integration/deploy", "deploy", true},
		{"Custom filter matches substring", "custom/my-check", "custom", true},
		{"Custom filter doesn't match", "other/check", "custom", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := shouldIncludeInFilter(tt.context, tt.filter)
			if result != tt.expected {
				t.Errorf("shouldIncludeInFilter(%q, %q) = %v, want %v", tt.context, tt.filter, result, tt.expected)
			}
		})
	}
}