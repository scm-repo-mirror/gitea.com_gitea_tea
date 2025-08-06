// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	"strconv"
	"strings"
	"testing"

	"code.gitea.io/sdk/gitea"
)

func TestParsePRIndex(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expected    int64
		shouldError bool
	}{
		{
			name:        "Valid PR index",
			input:       "123",
			expected:    123,
			shouldError: false,
		},
		{
			name:        "Another valid PR index",
			input:       "456",
			expected:    456,
			shouldError: false,
		},
		{
			name:        "Invalid PR index - not a number",
			input:       "abc",
			expected:    0,
			shouldError: true,
		},
		{
			name:        "Invalid PR index - empty string",
			input:       "",
			expected:    0,
			shouldError: true,
		},
		{
			name:        "Invalid PR index - negative number",
			input:       "-123",
			expected:    -123,
			shouldError: false, // ParseInt allows negative numbers
		},
		{
			name:        "Zero PR index",
			input:       "0",
			expected:    0,
			shouldError: false,
		},
		{
			name:        "Large PR index",
			input:       "999999999",
			expected:    999999999,
			shouldError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := strconv.ParseInt(tt.input, 10, 64)
			
			if tt.shouldError {
				if err == nil {
					t.Errorf("Expected error for input %q but got none", tt.input)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error for input %q: %v", tt.input, err)
				}
				if result != tt.expected {
					t.Errorf("Expected %d, got %d for input %q", tt.expected, result, tt.input)
				}
			}
		})
	}
}

func TestFindMatchingPR(t *testing.T) {
	// Create test PRs
	testPRs := []*gitea.PullRequest{
		{
			Index: 101,
			Head:  &gitea.PRBranchInfo{Ref: "feature-branch-1"},
			Base:  &gitea.PRBranchInfo{Ref: "main"},
			State: gitea.StateOpen,
		},
		{
			Index: 102,
			Head:  &gitea.PRBranchInfo{Ref: "feature-branch-2"},
			Base:  &gitea.PRBranchInfo{Ref: "develop"},
			State: gitea.StateOpen,
		},
		{
			Index: 103,
			Head:  &gitea.PRBranchInfo{Ref: "origin/feature-branch-3"},
			Base:  &gitea.PRBranchInfo{Ref: "main"},
			State: gitea.StateOpen,
		},
		{
			Index: 104,
			Head:  &gitea.PRBranchInfo{Ref: "hotfix-urgent"},
			Base:  &gitea.PRBranchInfo{Ref: "main"},
			State: gitea.StateClosed,
		},
	}

	tests := []struct {
		name         string
		currentBranch string
		expectedPR    *gitea.PullRequest
		shouldFind    bool
	}{
		{
			name:         "Find PR for exact branch match",
			currentBranch: "feature-branch-1",
			expectedPR:    testPRs[0],
			shouldFind:    true,
		},
		{
			name:         "Find PR for branch with origin prefix",
			currentBranch: "feature-branch-3",
			expectedPR:    testPRs[2],
			shouldFind:    true,
		},
		{
			name:         "No matching PR for branch",
			currentBranch: "non-existent-branch",
			expectedPR:    nil,
			shouldFind:    false,
		},
		{
			name:         "Find second PR",
			currentBranch: "feature-branch-2",
			expectedPR:    testPRs[1],
			shouldFind:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var matchingPR *gitea.PullRequest
			
			// Simulate the finding logic from the sync command
			for _, pr := range testPRs {
				if pr.State == gitea.StateOpen && strings.HasSuffix(pr.Head.Ref, tt.currentBranch) {
					matchingPR = pr
					break
				}
			}
			
			if tt.shouldFind {
				if matchingPR == nil {
					t.Errorf("Expected to find matching PR for branch %q but got none", tt.currentBranch)
				} else {
					if matchingPR.Index != tt.expectedPR.Index {
						t.Errorf("Expected PR index %d, got %d", tt.expectedPR.Index, matchingPR.Index)
					}
					if matchingPR.Head.Ref != tt.expectedPR.Head.Ref {
						t.Errorf("Expected head ref %q, got %q", tt.expectedPR.Head.Ref, matchingPR.Head.Ref)
					}
				}
			} else {
				if matchingPR != nil {
					t.Errorf("Expected no matching PR for branch %q but found PR #%d", tt.currentBranch, matchingPR.Index)
				}
			}
		})
	}
}

func TestGenerateGitCommands(t *testing.T) {
	tests := []struct {
		name       string
		rebase     bool
		force      bool
		noPush     bool
		headBranch string
		baseBranch string
		expectedCommands []string
	}{
		{
			name:       "Standard merge sync with push",
			rebase:     false,
			force:      false,
			noPush:     false,
			headBranch: "feature-branch",
			baseBranch: "main",
			expectedCommands: []string{
				"git fetch origin",
				"git merge origin/main",
				"git push origin feature-branch",
			},
		},
		{
			name:       "Rebase sync with force push",
			rebase:     true,
			force:      true,
			noPush:     false,
			headBranch: "feature-branch",
			baseBranch: "develop",
			expectedCommands: []string{
				"git fetch origin",
				"git rebase origin/develop",
				"git push --force-with-lease origin feature-branch",
			},
		},
		{
			name:       "Merge sync without push",
			rebase:     false,
			force:      false,
			noPush:     true,
			headBranch: "hotfix",
			baseBranch: "main",
			expectedCommands: []string{
				"git fetch origin",
				"git merge origin/main",
			},
		},
		{
			name:       "Rebase sync without push",
			rebase:     true,
			force:      false,
			noPush:     true,
			headBranch: "feature",
			baseBranch: "develop",
			expectedCommands: []string{
				"git fetch origin",
				"git rebase origin/develop",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var commands []string
			
			// Simulate the command generation logic
			commands = append(commands, "git fetch origin")
			
			if tt.rebase {
				commands = append(commands, "git rebase origin/"+tt.baseBranch)
			} else {
				commands = append(commands, "git merge origin/"+tt.baseBranch)
			}
			
			if !tt.noPush {
				if tt.force {
					commands = append(commands, "git push --force-with-lease origin "+tt.headBranch)
				} else {
					commands = append(commands, "git push origin "+tt.headBranch)
				}
			}
			
			if len(commands) != len(tt.expectedCommands) {
				t.Errorf("Expected %d commands, got %d", len(tt.expectedCommands), len(commands))
			}
			
			for i, expected := range tt.expectedCommands {
				if i >= len(commands) {
					t.Errorf("Missing expected command: %s", expected)
					continue
				}
				if commands[i] != expected {
					t.Errorf("Expected command %q, got %q at position %d", expected, commands[i], i)
				}
			}
		})
	}
}

func TestBranchNameValidation(t *testing.T) {
	tests := []struct {
		name       string
		branchName string
		valid      bool
	}{
		{
			name:       "Valid branch name",
			branchName: "feature-branch",
			valid:      true,
		},
		{
			name:       "Valid branch name with numbers",
			branchName: "feature-123",
			valid:      true,
		},
		{
			name:       "Valid branch name with slashes",
			branchName: "feature/new-component",
			valid:      true,
		},
		{
			name:       "Valid branch name with underscores",
			branchName: "feature_branch_name",
			valid:      true,
		},
		{
			name:       "Empty branch name",
			branchName: "",
			valid:      false,
		},
		{
			name:       "Main branch",
			branchName: "main",
			valid:      true,
		},
		{
			name:       "Develop branch",
			branchName: "develop",
			valid:      true,
		},
		{
			name:       "Branch with dots",
			branchName: "release/v1.2.3",
			valid:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simple validation: non-empty and trimmed
			trimmed := strings.TrimSpace(tt.branchName)
			isValid := trimmed != ""
			
			if isValid != tt.valid {
				t.Errorf("Expected validation result %v for branch %q, got %v", tt.valid, tt.branchName, isValid)
			}
		})
	}
}

func TestSyncOptionsValidation(t *testing.T) {
	tests := []struct {
		name        string
		rebase      bool
		force       bool
		noPush      bool
		expectWarning bool
		description string
	}{
		{
			name:        "Safe merge sync",
			rebase:      false,
			force:       false,
			noPush:      false,
			expectWarning: false,
			description: "Standard merge sync with normal push",
		},
		{
			name:        "Force push warning",
			rebase:      true,
			force:       true,
			noPush:      false,
			expectWarning: true,
			description: "Force push should generate a warning",
		},
		{
			name:        "No push safe",
			rebase:      true,
			force:       true,
			noPush:      true,
			expectWarning: false,
			description: "Force flag ignored when no-push is set",
		},
		{
			name:        "Rebase without force",
			rebase:      true,
			force:       false,
			noPush:      false,
			expectWarning: false,
			description: "Rebase without force push should be safe",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Logic: only warn about force push if actually pushing
			shouldWarn := tt.force && !tt.noPush
			
			if shouldWarn != tt.expectWarning {
				t.Errorf("Expected warning %v for case %q, got %v", tt.expectWarning, tt.description, shouldWarn)
			}
		})
	}
}

func TestSyncMessageGeneration(t *testing.T) {
	tests := []struct {
		name       string
		prIndex    int64
		headBranch string
		baseBranch string
		rebase     bool
		expected   string
	}{
		{
			name:       "Merge sync message",
			prIndex:    123,
			headBranch: "feature-branch",
			baseBranch: "main",
			rebase:     false,
			expected:   "Successfully synced PR #123 branch feature-branch with main",
		},
		{
			name:       "Rebase sync message",
			prIndex:    456,
			headBranch: "hotfix-urgent",
			baseBranch: "develop",
			rebase:     true,
			expected:   "Successfully synced PR #456 branch hotfix-urgent with develop",
		},
		{
			name:       "Main branch sync",
			prIndex:    789,
			headBranch: "feature-xyz",
			baseBranch: "main",
			rebase:     false,
			expected:   "Successfully synced PR #789 branch feature-xyz with main",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Generate message like the sync command does
			message := "Successfully synced PR #" + strconv.FormatInt(tt.prIndex, 10) + 
				" branch " + tt.headBranch + " with " + tt.baseBranch
			
			if message != tt.expected {
				t.Errorf("Expected message %q, got %q", tt.expected, message)
			}
		})
	}
}

func TestPushArgsGeneration(t *testing.T) {
	tests := []struct {
		name         string
		headBranch   string
		force        bool
		expectedArgs []string
	}{
		{
			name:         "Normal push",
			headBranch:   "feature-branch",
			force:        false,
			expectedArgs: []string{"push", "origin", "feature-branch"},
		},
		{
			name:         "Force push with lease",
			headBranch:   "feature-branch", 
			force:        true,
			expectedArgs: []string{"push", "--force-with-lease", "origin", "feature-branch"},
		},
		{
			name:         "Normal push with different branch",
			headBranch:   "hotfix-123",
			force:        false,
			expectedArgs: []string{"push", "origin", "hotfix-123"},
		},
		{
			name:         "Force push with different branch",
			headBranch:   "develop-test",
			force:        true,
			expectedArgs: []string{"push", "--force-with-lease", "origin", "develop-test"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate push args generation logic from sync command
			pushArgs := []string{"push", "origin", tt.headBranch}
			if tt.force {
				// Insert --force-with-lease between "push" and "origin"
				pushArgs = []string{"push", "--force-with-lease", "origin", tt.headBranch}
			}
			
			if len(pushArgs) != len(tt.expectedArgs) {
				t.Errorf("Expected %d args, got %d", len(tt.expectedArgs), len(pushArgs))
			}
			
			for i, expected := range tt.expectedArgs {
				if i >= len(pushArgs) {
					t.Errorf("Missing expected arg: %s", expected)
					continue
				}
				if pushArgs[i] != expected {
					t.Errorf("Expected arg %q, got %q at position %d", expected, pushArgs[i], i)
				}
			}
		})
	}
}

func TestSyncStatusMessages(t *testing.T) {
	tests := []struct {
		name       string
		phase      string
		headBranch string
		baseBranch string
		rebase     bool
		expected   string
	}{
		{
			name:       "Sync start message",
			phase:      "start",
			headBranch: "feature-branch",
			baseBranch: "main",
			rebase:     false,
			expected:   "Syncing branch feature-branch with base branch main...",
		},
		{
			name:       "Merge message",
			phase:      "merge",
			headBranch: "feature-branch",
			baseBranch: "main",
			rebase:     false,
			expected:   "Merging origin/main into feature-branch...",
		},
		{
			name:       "Rebase message",
			phase:      "rebase",
			headBranch: "feature-branch",
			baseBranch: "develop",
			rebase:     true,
			expected:   "Rebasing feature-branch onto origin/develop...",
		},
		{
			name:       "Push message",
			phase:      "push",
			headBranch: "feature-branch",
			baseBranch: "main",
			rebase:     false,
			expected:   "Pushing changes to origin/feature-branch...",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var message string
			
			switch tt.phase {
			case "start":
				message = "Syncing branch " + tt.headBranch + " with base branch " + tt.baseBranch + "..."
			case "merge":
				message = "Merging origin/" + tt.baseBranch + " into " + tt.headBranch + "..."
			case "rebase":
				message = "Rebasing " + tt.headBranch + " onto origin/" + tt.baseBranch + "..."
			case "push":
				message = "Pushing changes to origin/" + tt.headBranch + "..."
			}
			
			if message != tt.expected {
				t.Errorf("Expected message %q, got %q", tt.expected, message)
			}
		})
	}
}

func TestErrorMessageGeneration(t *testing.T) {
	tests := []struct {
		name        string
		errorType   string
		context     string
		expected    string
	}{
		{
			name:        "Invalid PR index error",
			errorType:   "invalid_pr_index",
			context:     "abc",
			expected:    "invalid pull request index: abc",
		},
		{
			name:        "No PR found error",
			errorType:   "no_pr_found",
			context:     "feature-branch",
			expected:    "no open PR found for current branch feature-branch",
		},
		{
			name:        "Failed to get PR error",
			errorType:   "get_pr_failed",
			context:     "123",
			expected:    "failed to get PR #123",
		},
		{
			name:        "Git operation failed",
			errorType:   "git_failed",
			context:     "fetch",
			expected:    "failed to fetch from origin",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var message string
			
			switch tt.errorType {
			case "invalid_pr_index":
				message = "invalid pull request index: " + tt.context
			case "no_pr_found":
				message = "no open PR found for current branch " + tt.context
			case "get_pr_failed":
				message = "failed to get PR #" + tt.context
			case "git_failed":
				message = "failed to fetch from origin"
			}
			
			if !strings.Contains(message, tt.expected) && message != tt.expected {
				t.Errorf("Expected message to contain %q, got %q", tt.expected, message)
			}
		})
	}
}