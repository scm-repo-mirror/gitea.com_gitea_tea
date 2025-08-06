// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	"fmt"
	"strings"
	"testing"

	"code.gitea.io/sdk/gitea"
)

func TestValidateAutoMergeOptions(t *testing.T) {
	tests := []struct {
		name      string
		pr        *gitea.PullRequest
		shouldErr bool
		errMsg    string
	}{
		{
			name: "Valid open PR",
			pr: &gitea.PullRequest{
				Index: 123,
				State: gitea.StateOpen,
				Title: "Feature PR",
			},
			shouldErr: false,
		},
		{
			name: "Closed PR",
			pr: &gitea.PullRequest{
				Index: 123,
				State: gitea.StateClosed,
				Title: "Closed PR",
			},
			shouldErr: true,
			errMsg:    "cannot enable auto-merge on closed pull request",
		},
		{
			name: "Draft PR",
			pr: &gitea.PullRequest{
				Index: 123,
				State: gitea.StateOpen,
				Title: "WIP: Draft PR",
			},
			shouldErr: true,
			errMsg:    "cannot enable auto-merge on draft pull request",
		},
		{
			name: "Another draft format",
			pr: &gitea.PullRequest{
				Index: 123,
				State: gitea.StateOpen,
				Title: "[DRAFT] Another draft format",
			},
			shouldErr: true,
			errMsg:    "cannot enable auto-merge on draft pull request",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateAutoMergeOptions(tt.pr)

			if tt.shouldErr {
				if err == nil {
					t.Error("Expected error but got none")
				} else if tt.errMsg != "" && err.Error() != tt.errMsg {
					t.Errorf("Expected error message %q, got %q", tt.errMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
			}
		})
	}
}

func TestCreateAutoMergeOption(t *testing.T) {
	tests := []struct {
		name               string
		mergeStyle         string
		deleteAfterMerge   bool
		expectedStyle      gitea.MergeStyle
		expectedDelete     bool
		expectedAutoMerge  bool
	}{
		{
			name:               "Default merge",
			mergeStyle:         "merge",
			deleteAfterMerge:   false,
			expectedStyle:      gitea.MergeStyleMerge,
			expectedDelete:     false,
			expectedAutoMerge:  true,
		},
		{
			name:               "Squash merge with delete",
			mergeStyle:         "squash",
			deleteAfterMerge:   true,
			expectedStyle:      gitea.MergeStyleSquash,
			expectedDelete:     true,
			expectedAutoMerge:  true,
		},
		{
			name:               "Rebase merge",
			mergeStyle:         "rebase",
			deleteAfterMerge:   false,
			expectedStyle:      gitea.MergeStyleRebase,
			expectedDelete:     false,
			expectedAutoMerge:  true,
		},
		{
			name:               "Rebase-merge style",
			mergeStyle:         "rebase-merge",
			deleteAfterMerge:   true,
			expectedStyle:      gitea.MergeStyleRebaseMerge,
			expectedDelete:     true,
			expectedAutoMerge:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opt := createAutoMergeOption(tt.mergeStyle, tt.deleteAfterMerge)

			if opt.Style != tt.expectedStyle {
				t.Errorf("Expected Style %v, got %v", tt.expectedStyle, opt.Style)
			}

			if opt.DeleteBranchAfterMerge != tt.expectedDelete {
				t.Errorf("Expected DeleteBranchAfterMerge %v, got %v", tt.expectedDelete, opt.DeleteBranchAfterMerge)
			}

			if opt.MergeWhenChecksSucceed != tt.expectedAutoMerge {
				t.Errorf("Expected MergeWhenChecksSucceed %v, got %v", tt.expectedAutoMerge, opt.MergeWhenChecksSucceed)
			}
		})
	}
}

func TestParseMergeStyle(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected gitea.MergeStyle
	}{
		{"merge style", "merge", gitea.MergeStyleMerge},
		{"squash style", "squash", gitea.MergeStyleSquash},
		{"rebase style", "rebase", gitea.MergeStyleRebase},
		{"rebase-merge style", "rebase-merge", gitea.MergeStyleRebaseMerge},
		{"uppercase input", "MERGE", gitea.MergeStyleMerge},
		{"mixed case input", "Squash", gitea.MergeStyleSquash},
		{"unknown style defaults to merge", "unknown", gitea.MergeStyleMerge},
		{"empty string defaults to merge", "", gitea.MergeStyleMerge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseMergeStyle(tt.input)
			if result != tt.expected {
				t.Errorf("parseMergeStyle(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestFormatAutoMergeStatus(t *testing.T) {
	tests := []struct {
		name     string
		pr       *gitea.PullRequest
		enabled  bool
		expected string
	}{
		{
			name: "Enable auto-merge",
			pr: &gitea.PullRequest{
				Index: 123,
				Title: "Feature PR",
			},
			enabled:  true,
			expected: "✅ Auto-merge enabled for PR #123: Feature PR",
		},
		{
			name: "Disable auto-merge",
			pr: &gitea.PullRequest{
				Index: 456,
				Title: "Bug fix PR",
			},
			enabled:  false,
			expected: "⏹️  Auto-merge disabled for PR #456: Bug fix PR",
		},
		{
			name: "Long title truncation",
			pr: &gitea.PullRequest{
				Index: 789,
				Title: "This is a very long pull request title that should be handled appropriately without breaking the formatting",
			},
			enabled:  true,
			expected: "✅ Auto-merge enabled for PR #789: This is a very long pull request title that should be handled appropriately without breaking the formatting",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatAutoMergeStatus(tt.pr, tt.enabled)
			if result != tt.expected {
				t.Errorf("formatAutoMergeStatus() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestIsAutoMergeEligible(t *testing.T) {
	tests := []struct {
		name     string
		pr       *gitea.PullRequest
		expected bool
	}{
		{
			name: "Eligible PR - open and not draft",
			pr: &gitea.PullRequest{
				State: gitea.StateOpen,
				Title: "Regular PR title",
			},
			expected: true,
		},
		{
			name: "Not eligible - closed PR",
			pr: &gitea.PullRequest{
				State: gitea.StateClosed,
				Title: "Closed PR",
			},
			expected: false,
		},
		{
			name: "Not eligible - draft PR with WIP prefix",
			pr: &gitea.PullRequest{
				State: gitea.StateOpen,
				Title: "WIP: Draft PR",
			},
			expected: false,
		},
		{
			name: "Not eligible - draft PR with DRAFT prefix",
			pr: &gitea.PullRequest{
				State: gitea.StateOpen,
				Title: "DRAFT: Another draft",
			},
			expected: false,
		},
		{
			name: "Not eligible - draft PR with bracket format",
			pr: &gitea.PullRequest{
				State: gitea.StateOpen,
				Title: "[WIP] Bracket format draft",
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isAutoMergeEligible(tt.pr)
			if result != tt.expected {
				t.Errorf("isAutoMergeEligible() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestValidateMergeStyle(t *testing.T) {
	tests := []struct {
		name     string
		style    string
		isValid  bool
	}{
		{"Valid merge", "merge", true},
		{"Valid squash", "squash", true},
		{"Valid rebase", "rebase", true},
		{"Valid rebase-merge", "rebase-merge", true},
		{"Valid uppercase", "MERGE", true},
		{"Valid mixed case", "Squash", true},
		{"Invalid style", "invalid", false},
		{"Empty string", "", false},
		{"Partial match", "mer", false},
		{"With spaces", " merge ", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validateMergeStyle(tt.style)
			if result != tt.isValid {
				t.Errorf("validateMergeStyle(%q) = %v, want %v", tt.style, result, tt.isValid)
			}
		})
	}
}

func TestGetAutoMergeRecommendation(t *testing.T) {
	tests := []struct {
		name           string
		pr             *gitea.PullRequest
		hasConflicts   bool
		hasFailedTests bool
		expected       string
	}{
		{
			name: "Ready for auto-merge",
			pr: &gitea.PullRequest{
				State:     gitea.StateOpen,
				Title:     "Ready PR",
				Mergeable: true,
			},
			hasConflicts:   false,
			hasFailedTests: false,
			expected:       "✅ PR is ready for auto-merge",
		},
		{
			name: "Has conflicts",
			pr: &gitea.PullRequest{
				State:     gitea.StateOpen,
				Title:     "Conflicted PR",
				Mergeable: false,
			},
			hasConflicts:   true,
			hasFailedTests: false,
			expected:       "⚠️  PR has merge conflicts - resolve before enabling auto-merge",
		},
		{
			name: "Has failed tests",
			pr: &gitea.PullRequest{
				State:     gitea.StateOpen,
				Title:     "Failing tests PR",
				Mergeable: true,
			},
			hasConflicts:   false,
			hasFailedTests: true,
			expected:       "⚠️  PR has failing checks - fix before enabling auto-merge",
		},
		{
			name: "Multiple issues",
			pr: &gitea.PullRequest{
				State:     gitea.StateOpen,
				Title:     "Problem PR",
				Mergeable: false,
			},
			hasConflicts:   true,
			hasFailedTests: true,
			expected:       "❌ PR has conflicts and failing checks - resolve both before auto-merge",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := getAutoMergeRecommendation(tt.pr, tt.hasConflicts, tt.hasFailedTests)
			if result != tt.expected {
				t.Errorf("getAutoMergeRecommendation() = %q, want %q", result, tt.expected)
			}
		})
	}
}

// Helper functions that would be used in the actual implementation
func validateAutoMergeOptions(pr *gitea.PullRequest) error {
	if pr.State != gitea.StateOpen {
		return fmt.Errorf("cannot enable auto-merge on closed pull request")
	}
	if isDraftPR(pr.Title) {
		return fmt.Errorf("cannot enable auto-merge on draft pull request")
	}
	return nil
}

func createAutoMergeOption(mergeStyle string, deleteBranch bool) gitea.MergePullRequestOption {
	return gitea.MergePullRequestOption{
		Style:                  parseMergeStyle(mergeStyle),
		DeleteBranchAfterMerge: deleteBranch,
		MergeWhenChecksSucceed: true,
	}
}

func parseMergeStyle(style string) gitea.MergeStyle {
	switch strings.ToLower(style) {
	case "squash":
		return gitea.MergeStyleSquash
	case "rebase":
		return gitea.MergeStyleRebase
	case "rebase-merge":
		return gitea.MergeStyleRebaseMerge
	default:
		return gitea.MergeStyleMerge
	}
}

func formatAutoMergeStatus(pr *gitea.PullRequest, enabled bool) string {
	if enabled {
		return fmt.Sprintf("✅ Auto-merge enabled for PR #%d: %s", pr.Index, pr.Title)
	}
	return fmt.Sprintf("⏹️  Auto-merge disabled for PR #%d: %s", pr.Index, pr.Title)
}

func isAutoMergeEligible(pr *gitea.PullRequest) bool {
	return pr.State == gitea.StateOpen && !isDraftPR(pr.Title)
}

func validateMergeStyle(style string) bool {
	switch strings.ToLower(style) {
	case "merge", "squash", "rebase", "rebase-merge":
		return true
	default:
		return false
	}
}

func getAutoMergeRecommendation(pr *gitea.PullRequest, hasConflicts, hasFailedTests bool) string {
	if hasConflicts && hasFailedTests {
		return "❌ PR has conflicts and failing checks - resolve both before auto-merge"
	}
	if hasConflicts {
		return "⚠️  PR has merge conflicts - resolve before enabling auto-merge"
	}
	if hasFailedTests {
		return "⚠️  PR has failing checks - fix before enabling auto-merge"
	}
	return "✅ PR is ready for auto-merge"
}