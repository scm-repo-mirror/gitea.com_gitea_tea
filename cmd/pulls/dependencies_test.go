// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	"testing"
	"time"

	"code.gitea.io/sdk/gitea"
)

func TestParseDependencyComment(t *testing.T) {
	tests := []struct {
		name     string
		comment  string
		expected *PRDependency
	}{
		{
			name:    "Valid dependency comment",
			comment: "<!-- DEPENDENCY: 123 -> 456 | Bug fix dependency | alice -->",
			expected: &PRDependency{
				FromPR:    123,
				ToPR:      456,
				Reason:    "Bug fix dependency",
				CreatedBy: "alice",
				Status:    DependencyStatusPending,
			},
		},
		{
			name:    "Dependency without reason",
			comment: "<!-- DEPENDENCY: 789 -> 101 |  | bob -->",
			expected: &PRDependency{
				FromPR:    789,
				ToPR:      101,
				Reason:    "",
				CreatedBy: "bob",
				Status:    DependencyStatusPending,
			},
		},
		{
			name:    "Minimal dependency",
			comment: "<!-- DEPENDENCY: 111 -> 222 -->",
			expected: &PRDependency{
				FromPR: 111,
				ToPR:   222,
				Status: DependencyStatusPending,
			},
		},
		{
			name:     "Invalid comment format",
			comment:  "This is not a dependency comment",
			expected: nil,
		},
		{
			name:     "Invalid PR numbers",
			comment:  "<!-- DEPENDENCY: abc -> def -->",
			expected: nil,
		},
		{
			name:     "Missing arrow",
			comment:  "<!-- DEPENDENCY: 123 456 -->",
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseDependencyComment(tt.comment)
			
			if tt.expected == nil {
				if result != nil {
					t.Errorf("Expected nil but got %+v", result)
				}
				return
			}

			if result == nil {
				t.Fatalf("Expected dependency but got nil")
			}

			if result.FromPR != tt.expected.FromPR {
				t.Errorf("Expected FromPR %d, got %d", tt.expected.FromPR, result.FromPR)
			}
			if result.ToPR != tt.expected.ToPR {
				t.Errorf("Expected ToPR %d, got %d", tt.expected.ToPR, result.ToPR)
			}
			if result.Reason != tt.expected.Reason {
				t.Errorf("Expected Reason '%s', got '%s'", tt.expected.Reason, result.Reason)
			}
			if result.CreatedBy != tt.expected.CreatedBy {
				t.Errorf("Expected CreatedBy '%s', got '%s'", tt.expected.CreatedBy, result.CreatedBy)
			}
			if result.Status != tt.expected.Status {
				t.Errorf("Expected Status %s, got %s", tt.expected.Status, result.Status)
			}
		})
	}
}

func TestFormatPRList(t *testing.T) {
	tests := []struct {
		name     string
		prs      []int64
		expected string
	}{
		{
			name:     "Empty list",
			prs:      []int64{},
			expected: "-",
		},
		{
			name:     "Single PR",
			prs:      []int64{123},
			expected: "#123",
		},
		{
			name:     "Multiple PRs (under limit)",
			prs:      []int64{123, 456, 789},
			expected: "#123, #456, #789",
		},
		{
			name:     "Multiple PRs (over limit)",
			prs:      []int64{123, 456, 789, 101, 202},
			expected: "#123, #456, #789, +2 more",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatPRList(tt.prs)
			if result != tt.expected {
				t.Errorf("Expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

func TestTruncateDependencyString(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		maxLen   int
		expected string
	}{
		{
			name:     "Short string",
			input:    "Hello",
			maxLen:   10,
			expected: "Hello",
		},
		{
			name:     "Exact length",
			input:    "Hello World",
			maxLen:   11,
			expected: "Hello World",
		},
		{
			name:     "Long string",
			input:    "This is a very long string that needs truncation",
			maxLen:   20,
			expected: "This is a very lo...",
		},
		{
			name:     "Very short limit",
			input:    "Hello",
			maxLen:   3,
			expected: "Hel",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := truncateDependencyString(tt.input, tt.maxLen)
			if result != tt.expected {
				t.Errorf("Expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

func TestWouldCreateCircular(t *testing.T) {
	// Create a test graph: PR1 -> PR2 -> PR3
	graph := &PRDependencyGraph{
		Dependencies: map[int64]*PRDependencyNode{
			1: {
				PR:        &gitea.PullRequest{Index: 1},
				DependsOn: []int64{2},
				Blocking:  []int64{},
			},
			2: {
				PR:        &gitea.PullRequest{Index: 2},
				DependsOn: []int64{3},
				Blocking:  []int64{1},
			},
			3: {
				PR:        &gitea.PullRequest{Index: 3},
				DependsOn: []int64{},
				Blocking:  []int64{2},
			},
		},
	}

	tests := []struct {
		name     string
		fromPR   int64
		toPR     int64
		expected bool
	}{
		{
			name:     "Non-circular dependency",
			fromPR:   4,
			toPR:     1,
			expected: false,
		},
		{
			name:     "Would create circular - direct",
			fromPR:   3,
			toPR:     1,
			expected: true,
		},
		{
			name:     "Would create circular - indirect",
			fromPR:   2,
			toPR:     1,
			expected: true,
		},
		{
			name:     "Self dependency",
			fromPR:   1,
			toPR:     1,
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := wouldCreateCircular(graph, tt.fromPR, tt.toPR)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestHasPath(t *testing.T) {
	// Create a test graph: PR1 depends on PR2, PR2 depends on PR3, PR4 (independent)
	graph := &PRDependencyGraph{
		Dependencies: map[int64]*PRDependencyNode{
			1: {
				PR:        &gitea.PullRequest{Index: 1},
				DependsOn: []int64{2},
				Blocking:  []int64{},
			},
			2: {
				PR:        &gitea.PullRequest{Index: 2},
				DependsOn: []int64{3},
				Blocking:  []int64{1},
			},
			3: {
				PR:        &gitea.PullRequest{Index: 3},
				DependsOn: []int64{},
				Blocking:  []int64{2},
			},
			4: {
				PR:        &gitea.PullRequest{Index: 4},
				DependsOn: []int64{},
				Blocking:  []int64{},
			},
		},
	}

	tests := []struct {
		name     string
		from     int64
		to       int64
		expected bool
	}{
		{
			name:     "Direct path exists",
			from:     1,
			to:       2,
			expected: true,
		},
		{
			name:     "Indirect path exists",
			from:     1,
			to:       3,
			expected: true,
		},
		{
			name:     "No path exists",
			from:     1,
			to:       4,
			expected: false,
		},
		{
			name:     "Reverse path doesn't exist",
			from:     3,
			to:       1,
			expected: false,
		},
		{
			name:     "Self path",
			from:     1,
			to:       1,
			expected: false, // No cycle in this graph, so PR1 cannot reach itself
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			visited := make(map[int64]bool)
			result := hasPath(graph, tt.from, tt.to, visited)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestValidateDependencyGraph(t *testing.T) {
	// Create a test graph with various issues
	now := time.Now()
	graph := &PRDependencyGraph{
		Dependencies: map[int64]*PRDependencyNode{
			1: {
				PR: &gitea.PullRequest{
					Index: 1,
					State: gitea.StateOpen,
					Title: "PR 1",
				},
				DependsOn:    []int64{2},
				Blocking:     []int64{},
				ReadyToMerge: false,
			},
			2: {
				PR: &gitea.PullRequest{
					Index: 2,
					State: gitea.StateOpen,
					Title: "PR 2",
				},
				DependsOn:    []int64{1}, // Creates circular dependency
				Blocking:     []int64{1},
				ReadyToMerge: false,
			},
			3: {
				PR: &gitea.PullRequest{
					Index: 3,
					State: gitea.StateOpen,
					Title: "PR 3",
				},
				DependsOn:    []int64{999}, // Invalid dependency (PR doesn't exist)
				Blocking:     []int64{},
				ReadyToMerge: false,
			},
			4: {
				PR: &gitea.PullRequest{
					Index:  4,
					State:  gitea.StateClosed,
					Title:  "PR 4",
					Closed: &now,
				},
				DependsOn:    []int64{},
				Blocking:     []int64{},
				ReadyToMerge: true,
			},
		},
	}

	issues := validateDependencyGraph(graph, -1)

	// Check that we found the expected issues
	expectedIssueTypes := map[string]bool{
		"circular": false,
		"invalid":  false,
	}

	for _, issue := range issues {
		expectedIssueTypes[issue.Type] = true
	}

	for issueType, found := range expectedIssueTypes {
		if !found {
			t.Errorf("Expected to find issue type '%s' but didn't", issueType)
		}
	}

	// Test validation for specific PR
	pr1Issues := validateDependencyGraph(graph, 1)
	found := false
	for _, issue := range pr1Issues {
		if issue.FromPR == 1 && issue.Type == "circular" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Expected to find circular dependency issue for PR 1")
	}
}

func TestHasCircularDependency(t *testing.T) {
	// Create a graph with circular dependency: PR1 -> PR2 -> PR1
	graph := &PRDependencyGraph{
		Dependencies: map[int64]*PRDependencyNode{
			1: {
				DependsOn: []int64{2},
			},
			2: {
				DependsOn: []int64{1},
			},
			3: {
				DependsOn: []int64{}, // Independent PR
			},
		},
	}

	tests := []struct {
		name     string
		prNum    int64
		expected bool
	}{
		{
			name:     "PR with circular dependency",
			prNum:    1,
			expected: true,
		},
		{
			name:     "Another PR in circular chain",
			prNum:    2,
			expected: true,
		},
		{
			name:     "PR without circular dependency",
			prNum:    3,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			visited := make(map[int64]bool)
			result := hasCircularDependency(graph, tt.prNum, tt.prNum, visited)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestEscapeForDot(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Simple string",
			input:    "Hello World",
			expected: "Hello World",
		},
		{
			name:     "String with quotes",
			input:    `He said "Hello"`,
			expected: `He said \"Hello\"`,
		},
		{
			name:     "String with newlines",
			input:    "Line 1\nLine 2",
			expected: "Line 1\\nLine 2",
		},
		{
			name:     "Long string gets truncated",
			input:    "This is a very long string that should be truncated because it exceeds the limit",
			expected: "This is a very long string that should...",
		},
		{
			name:     "String with both quotes and newlines",
			input:    "He said \"Hello\"\nAnd then left",
			expected: "He said \\\"Hello\\\"\\nAnd then left",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := escapeForDot(tt.input)
			if result != tt.expected {
				t.Errorf("Expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

func TestPRDependencyStatus(t *testing.T) {
	tests := []struct {
		name     string
		status   DependencyStatus
		expected string
	}{
		{
			name:     "Pending status",
			status:   DependencyStatusPending,
			expected: "pending",
		},
		{
			name:     "Satisfied status",
			status:   DependencyStatusSatisfied,
			expected: "satisfied",
		},
		{
			name:     "Conflict status",
			status:   DependencyStatusConflict,
			expected: "conflict",
		},
		{
			name:     "Circular status",
			status:   DependencyStatusCircular,
			expected: "circular",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.status) != tt.expected {
				t.Errorf("Expected '%s', got '%s'", tt.expected, string(tt.status))
			}
		})
	}
}

func TestPRDependencyGraph(t *testing.T) {
	// Test creating and manipulating a dependency graph
	graph := &PRDependencyGraph{
		Dependencies: make(map[int64]*PRDependencyNode),
	}

	// Add a node
	pr1 := &gitea.PullRequest{
		Index: 1,
		Title: "Test PR 1",
		State: gitea.StateOpen,
	}

	node1 := &PRDependencyNode{
		PR:           pr1,
		DependsOn:    []int64{},
		Blocking:     []int64{},
		Status:       DependencyStatusPending,
		ReadyToMerge: true,
	}

	graph.Dependencies[1] = node1

	// Verify the node was added
	if len(graph.Dependencies) != 1 {
		t.Errorf("Expected 1 dependency, got %d", len(graph.Dependencies))
	}

	retrievedNode := graph.Dependencies[1]
	if retrievedNode.PR.Index != 1 {
		t.Errorf("Expected PR index 1, got %d", retrievedNode.PR.Index)
	}

	if retrievedNode.PR.Title != "Test PR 1" {
		t.Errorf("Expected title 'Test PR 1', got '%s'", retrievedNode.PR.Title)
	}

	if !retrievedNode.ReadyToMerge {
		t.Errorf("Expected ReadyToMerge to be true")
	}

	// Add dependency relationship
	node1.DependsOn = append(node1.DependsOn, 2)
	node1.ReadyToMerge = false

	if len(node1.DependsOn) != 1 {
		t.Errorf("Expected 1 dependency, got %d", len(node1.DependsOn))
	}

	if node1.DependsOn[0] != 2 {
		t.Errorf("Expected dependency on PR 2, got PR %d", node1.DependsOn[0])
	}

	if node1.ReadyToMerge {
		t.Errorf("Expected ReadyToMerge to be false after adding dependency")
	}
}

func TestDependencyIssue(t *testing.T) {
	issue := DependencyIssue{
		Type:        "circular",
		Description: "PR #1 is part of a circular dependency",
		Details:     "Chain: PR #1 -> PR #2 -> PR #1",
		FromPR:      1,
		ToPR:        2,
	}

	if issue.Type != "circular" {
		t.Errorf("Expected type 'circular', got '%s'", issue.Type)
	}

	if issue.FromPR != 1 {
		t.Errorf("Expected FromPR 1, got %d", issue.FromPR)
	}

	if issue.ToPR != 2 {
		t.Errorf("Expected ToPR 2, got %d", issue.ToPR)
	}

	if issue.Description == "" {
		t.Error("Expected non-empty description")
	}
}

// Test helper functions

func createTestPR(index int64, title string, state gitea.StateType) *gitea.PullRequest {
	return &gitea.PullRequest{
		Index: index,
		Title: title,
		State: state,
	}
}

func createTestDependencyNode(pr *gitea.PullRequest, dependsOn []int64, blocking []int64, ready bool) *PRDependencyNode {
	return &PRDependencyNode{
		PR:           pr,
		DependsOn:    dependsOn,
		BlockedBy:    dependsOn, // Same as DependsOn for simplicity
		Blocking:     blocking,
		Status:       DependencyStatusPending,
		ReadyToMerge: ready,
	}
}

func TestCreateTestHelpers(t *testing.T) {
	// Test the test helper functions
	pr := createTestPR(123, "Test PR", gitea.StateOpen)
	
	if pr.Index != 123 {
		t.Errorf("Expected index 123, got %d", pr.Index)
	}
	
	if pr.Title != "Test PR" {
		t.Errorf("Expected title 'Test PR', got '%s'", pr.Title)
	}
	
	if pr.State != gitea.StateOpen {
		t.Errorf("Expected state Open, got %s", pr.State)
	}

	node := createTestDependencyNode(pr, []int64{456}, []int64{789}, false)
	
	if node.PR.Index != 123 {
		t.Errorf("Expected PR index 123, got %d", node.PR.Index)
	}
	
	if len(node.DependsOn) != 1 || node.DependsOn[0] != 456 {
		t.Errorf("Expected DependsOn [456], got %v", node.DependsOn)
	}
	
	if len(node.Blocking) != 1 || node.Blocking[0] != 789 {
		t.Errorf("Expected Blocking [789], got %v", node.Blocking)
	}
	
	if node.ReadyToMerge {
		t.Error("Expected ReadyToMerge to be false")
	}
}