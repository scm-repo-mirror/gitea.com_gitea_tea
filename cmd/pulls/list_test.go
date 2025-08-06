// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	"testing"

	"code.gitea.io/sdk/gitea"
)

func TestIsDraftPRFunction(t *testing.T) {
	tests := []struct {
		name  string
		title string
		want  bool
	}{
		{"WIP prefix", "WIP: Add new feature", true},
		{"WIP bracket", "[WIP] Fix bug", true},
		{"WIP space", "WIP Update documentation", true},
		{"DRAFT prefix", "DRAFT: New component", true},
		{"DRAFT bracket", "[DRAFT] Refactor code", true},
		{"Draft prefix lowercase", "draft: small change", true},
		{"wip prefix lowercase", "wip: another change", true},
		{"Mixed case WIP bracket", "[wip] Mixed case", true},
		{"With leading spaces", "  WIP: Spaced prefix  ", true},
		{"Regular title", "Regular PR title", false},
		{"WIP in middle", "This has WIP in the middle", false},
		{"WIPX not valid", "WIPX: Not a real prefix", false},
		{"Empty title", "", false},
		{"Only WIP", "WIP", false},
		{"Only DRAFT", "DRAFT", false},
		{"Draft in middle", "Update DRAFT specification", false},
		{"Case sensitive similar", "WIPR: Not valid", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isDraftPR(tt.title); got != tt.want {
				t.Errorf("isDraftPR(%q) = %v, want %v", tt.title, got, tt.want)
			}
		})
	}
}

func TestBasicPRFiltering(t *testing.T) {
	// Create test PRs with different properties
	testPRs := []*gitea.PullRequest{
		{
			ID:        1,
			Index:     101,
			Title:     "WIP: Feature A",
			State:     gitea.StateOpen,
			Mergeable: true,
			Base:      &gitea.PRBranchInfo{Ref: "main"},
			Head:      &gitea.PRBranchInfo{Ref: "feature-a"},
		},
		{
			ID:        2,
			Index:     102,
			Title:     "Feature B",
			State:     gitea.StateOpen,
			Mergeable: false,
			Base:      &gitea.PRBranchInfo{Ref: "main"},
			Head:      &gitea.PRBranchInfo{Ref: "feature-b"},
		},
		{
			ID:        3,
			Index:     103,
			Title:     "DRAFT: Feature C",
			State:     gitea.StateOpen,
			Mergeable: true,
			Base:      &gitea.PRBranchInfo{Ref: "develop"},
			Head:      &gitea.PRBranchInfo{Ref: "feature-c"},
		},
		{
			ID:        4,
			Index:     104,
			Title:     "Bug fix D",
			State:     gitea.StateClosed,
			Mergeable: false,
			Base:      &gitea.PRBranchInfo{Ref: "main"},
			Head:      &gitea.PRBranchInfo{Ref: "bugfix-d"},
		},
		{
			ID:        5,
			Index:     105,
			Title:     "Feature E",
			State:     gitea.StateOpen,
			Mergeable: true,
			Base:      &gitea.PRBranchInfo{Ref: "main"},
			Head:      &gitea.PRBranchInfo{Ref: "hotfix-e"},
		},
	}

	// Test basic filtering logic
	t.Run("Find draft PRs", func(t *testing.T) {
		var draftPRs []*gitea.PullRequest
		for _, pr := range testPRs {
			if isDraftPR(pr.Title) {
				draftPRs = append(draftPRs, pr)
			}
		}
		
		expectedCount := 2 // WIP: Feature A and DRAFT: Feature C
		if len(draftPRs) != expectedCount {
			t.Errorf("Expected %d draft PRs, got %d", expectedCount, len(draftPRs))
		}
	})

	t.Run("Find mergeable PRs", func(t *testing.T) {
		var mergeablePRs []*gitea.PullRequest
		for _, pr := range testPRs {
			if pr.Mergeable && pr.State == gitea.StateOpen {
				mergeablePRs = append(mergeablePRs, pr)
			}
		}
		
		expectedCount := 3 // Feature A, Feature C, Feature E
		if len(mergeablePRs) != expectedCount {
			t.Errorf("Expected %d mergeable PRs, got %d", expectedCount, len(mergeablePRs))
		}
	})

	t.Run("Find PRs by base branch", func(t *testing.T) {
		var mainPRs []*gitea.PullRequest
		for _, pr := range testPRs {
			if pr.Base != nil && pr.Base.Ref == "main" {
				mainPRs = append(mainPRs, pr)
			}
		}
		
		expectedCount := 4 // All except Feature C which targets develop
		if len(mainPRs) != expectedCount {
			t.Errorf("Expected %d PRs targeting main, got %d", expectedCount, len(mainPRs))
		}
	})

	t.Run("Find open PRs", func(t *testing.T) {
		var openPRs []*gitea.PullRequest
		for _, pr := range testPRs {
			if pr.State == gitea.StateOpen {
				openPRs = append(openPRs, pr)
			}
		}
		
		expectedCount := 4 // All except Bug fix D which is closed
		if len(openPRs) != expectedCount {
			t.Errorf("Expected %d open PRs, got %d", expectedCount, len(openPRs))
		}
	})
}

func TestPRFilteringEdgeCases(t *testing.T) {
	t.Run("Empty PR list", func(t *testing.T) {
		emptyPRs := []*gitea.PullRequest{}
		
		var result []*gitea.PullRequest
		for _, pr := range emptyPRs {
			if isDraftPR(pr.Title) {
				result = append(result, pr)
			}
		}
		
		if len(result) != 0 {
			t.Errorf("Expected 0 PRs from empty list, got %d", len(result))
		}
	})

	t.Run("PR with nil branches", func(t *testing.T) {
		prWithNilBase := &gitea.PullRequest{
			ID:        1,
			Title:     "PR with nil base",
			State:     gitea.StateOpen,
			Mergeable: true,
			Base:      nil,
			Head:      &gitea.PRBranchInfo{Ref: "feature"},
		}
		
		// Should handle nil base gracefully
		if prWithNilBase.Base != nil {
			t.Error("Expected nil base for test PR")
		}
		
		// Test that filtering doesn't crash with nil branches
		result := isDraftPR(prWithNilBase.Title)
		if result {
			t.Error("Expected false for non-draft PR title")
		}
	})
}