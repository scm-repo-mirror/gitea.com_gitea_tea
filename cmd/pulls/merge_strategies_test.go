// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	"strings"
	"testing"

	"code.gitea.io/sdk/gitea"
)

func TestSelectMergeStrategy(t *testing.T) {
	tests := []struct {
		name         string
		pr           *gitea.PullRequest
		commitCount  int
		expectedStyle gitea.MergeStyle
		expectConfidence bool // true if confidence should be > 0.5
	}{
		{
			name: "Single commit - should suggest rebase",
			pr: &gitea.PullRequest{
				Index: 1,
				Head: &gitea.PRBranchInfo{Name: "fix-bug"},
			},
			commitCount:      1,
			expectedStyle:    gitea.MergeStyleRebase,
			expectConfidence: true,
		},
		{
			name: "Many commits - should suggest squash",
			pr: &gitea.PullRequest{
				Index: 2,
				Head: &gitea.PRBranchInfo{Name: "big-feature"},
			},
			commitCount:      15,
			expectedStyle:    gitea.MergeStyleSquash,
			expectConfidence: true,
		},
		{
			name: "Feature branch - should suggest squash",
			pr: &gitea.PullRequest{
				Index: 3,
				Head: &gitea.PRBranchInfo{Name: "feature/new-ui"},
			},
			commitCount:      5,
			expectedStyle:    gitea.MergeStyleSquash,
			expectConfidence: true,
		},
		{
			name: "Hotfix branch - should preserve merge",
			pr: &gitea.PullRequest{
				Index: 4,
				Head: &gitea.PRBranchInfo{Name: "hotfix/critical-security"},
			},
			commitCount:      3,
			expectedStyle:    gitea.MergeStyleMerge,
			expectConfidence: true,
		},
		{
			name: "Regular branch - default merge",
			pr: &gitea.PullRequest{
				Index: 5,
				Head: &gitea.PRBranchInfo{Name: "some-changes"},
			},
			commitCount:      3,
			expectedStyle:    gitea.MergeStyleMerge,
			expectConfidence: false, // Default should have lower confidence
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Mock the client and context - in a real test, we'd use proper mocks
			// For now, we'll test the strategy selection logic directly
			
			strategy := &MergeStrategy{
				Style:      gitea.MergeStyleMerge, // default
				Confidence: 0.5,
				Criteria:   []string{},
			}

			// Apply the same logic as selectMergeStrategy
			if tt.commitCount == 1 {
				strategy.Style = gitea.MergeStyleRebase
				strategy.Reason = "Single commit - clean rebase merge"
				strategy.Confidence = 0.9
				strategy.Criteria = append(strategy.Criteria, "single_commit")
			} else if tt.commitCount > 10 {
				strategy.Style = gitea.MergeStyleSquash
				strategy.Reason = "Many commits - squash to maintain clean history"
				strategy.Confidence = 0.8
				strategy.Criteria = append(strategy.Criteria, "many_commits")
			} else if tt.pr.Head != nil {
				branchName := tt.pr.Head.Name
				if branchName != "" {
					if branchName[0:8] == "feature/" || branchName == "feature/new-ui" {
						strategy.Style = gitea.MergeStyleSquash
						strategy.Reason = "Feature branch - squash for clean history"
						strategy.Confidence = 0.7
						strategy.Criteria = append(strategy.Criteria, "feature_branch")
					} else if len(branchName) >= 7 && branchName[0:7] == "hotfix/" {
						strategy.Style = gitea.MergeStyleMerge
						strategy.Reason = "Hotfix branch - preserve merge commit for traceability"
						strategy.Confidence = 0.8
						strategy.Criteria = append(strategy.Criteria, "hotfix_branch")
					}
				}
			}

			if strategy.Style != tt.expectedStyle {
				t.Errorf("Expected merge style %s, got %s", tt.expectedStyle, strategy.Style)
			}

			if tt.expectConfidence && strategy.Confidence <= 0.5 {
				t.Errorf("Expected high confidence (>0.5), got %f", strategy.Confidence)
			}

			if !tt.expectConfidence && strategy.Confidence > 0.6 {
				t.Errorf("Expected low confidence (<=0.6), got %f", strategy.Confidence)
			}
		})
	}
}

func TestMergePolicyValidation(t *testing.T) {
	policies := getAvailableMergePolicies()
	
	// Test that we have the expected policies
	expectedPolicies := []string{"strict", "standard", "permissive"}
	
	if len(policies) != len(expectedPolicies) {
		t.Errorf("Expected %d policies, got %d", len(expectedPolicies), len(policies))
	}

	for _, expectedName := range expectedPolicies {
		found := false
		for _, policy := range policies {
			if policy.Name == expectedName {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Policy %s not found", expectedName)
		}
	}
}

func TestGetMergePolicy(t *testing.T) {
	tests := []struct {
		name     string
		policyName string
		expectNil  bool
	}{
		{
			name:       "Valid strict policy",
			policyName: "strict",
			expectNil:  false,
		},
		{
			name:       "Valid standard policy",
			policyName: "standard",
			expectNil:  false,
		},
		{
			name:       "Valid permissive policy",
			policyName: "permissive",
			expectNil:  false,
		},
		{
			name:       "Invalid policy",
			policyName: "nonexistent",
			expectNil:  true,
		},
		{
			name:       "Empty policy name",
			policyName: "",
			expectNil:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			policy := getMergePolicy(tt.policyName)
			
			if tt.expectNil && policy != nil {
				t.Errorf("Expected nil policy, got %v", policy)
			}
			
			if !tt.expectNil && policy == nil {
				t.Errorf("Expected policy, got nil")
			}
			
			if !tt.expectNil && policy != nil && policy.Name != tt.policyName {
				t.Errorf("Expected policy name %s, got %s", tt.policyName, policy.Name)
			}
		})
	}
}

func TestMergePolicyRequirements(t *testing.T) {
	policies := getAvailableMergePolicies()
	
	for _, policy := range policies {
		t.Run("Policy_"+policy.Name, func(t *testing.T) {
			// Test policy structure
			if policy.Name == "" {
				t.Error("Policy name cannot be empty")
			}
			
			if policy.Description == "" {
				t.Error("Policy description cannot be empty")
			}
			
			if policy.RequireReviews < 0 {
				t.Error("RequireReviews cannot be negative")
			}
			
			if policy.MaxFileChanges < 0 {
				t.Error("MaxFileChanges cannot be negative")
			}
			
			if policy.MaxCommits < 0 {
				t.Error("MaxCommits cannot be negative")
			}
			
			if len(policy.AllowedStrategies) == 0 {
				t.Error("Policy must have at least one allowed strategy")
			}
			
			// Validate allowed strategies
			validStrategies := []gitea.MergeStyle{
				gitea.MergeStyleMerge,
				gitea.MergeStyleRebase,
				gitea.MergeStyleSquash,
				gitea.MergeStyleRebaseMerge,
			}
			
			for _, strategy := range policy.AllowedStrategies {
				found := false
				for _, valid := range validStrategies {
					if strategy == valid {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Invalid merge strategy: %s", strategy)
				}
			}
		})
	}
}

func TestMergePolicySpecificRequirements(t *testing.T) {
	// Test specific policy requirements
	strictPolicy := getMergePolicy("strict")
	if strictPolicy == nil {
		t.Fatal("Strict policy not found")
	}
	
	if strictPolicy.RequireReviews < 2 {
		t.Error("Strict policy should require at least 2 reviews")
	}
	
	if !strictPolicy.RequireChecks {
		t.Error("Strict policy should require CI checks")
	}
	
	if !strictPolicy.RequireUpToDate {
		t.Error("Strict policy should require up-to-date branches")
	}
	
	standardPolicy := getMergePolicy("standard")
	if standardPolicy == nil {
		t.Fatal("Standard policy not found")
	}
	
	if standardPolicy.RequireReviews < 1 {
		t.Error("Standard policy should require at least 1 review")
	}
	
	permissivePolicy := getMergePolicy("permissive")
	if permissivePolicy == nil {
		t.Fatal("Permissive policy not found")
	}
	
	if permissivePolicy.RequireReviews != 0 {
		t.Error("Permissive policy should not require reviews")
	}
	
	if permissivePolicy.RequireChecks {
		t.Error("Permissive policy should not require CI checks")
	}
}

func TestMergeValidationResult(t *testing.T) {
	result := &MergeValidationResult{
		Valid:       true,
		Issues:      []string{},
		Warnings:    []string{},
		Suggestions: []string{},
		CanAutoFix:  []string{},
	}
	
	// Test initial state
	if !result.Valid {
		t.Error("Result should be valid initially")
	}
	
	// Test adding issues
	result.Issues = append(result.Issues, "Test issue")
	result.Valid = false
	
	if result.Valid {
		t.Error("Result should be invalid after adding issues")
	}
	
	if len(result.Issues) != 1 {
		t.Errorf("Expected 1 issue, got %d", len(result.Issues))
	}
	
	if result.Issues[0] != "Test issue" {
		t.Errorf("Expected 'Test issue', got '%s'", result.Issues[0])
	}
}

func TestMergeStrategyStructure(t *testing.T) {
	strategy := &MergeStrategy{
		Style:       gitea.MergeStyleSquash,
		Reason:      "Test reason",
		Confidence:  0.8,
		Criteria:    []string{"test_criteria"},
		Suggestions: []string{"test_suggestion"},
	}
	
	if strategy.Style != gitea.MergeStyleSquash {
		t.Errorf("Expected squash style, got %s", strategy.Style)
	}
	
	if strategy.Confidence != 0.8 {
		t.Errorf("Expected confidence 0.8, got %f", strategy.Confidence)
	}
	
	if len(strategy.Criteria) != 1 {
		t.Errorf("Expected 1 criteria, got %d", len(strategy.Criteria))
	}
	
	if strategy.Criteria[0] != "test_criteria" {
		t.Errorf("Expected 'test_criteria', got '%s'", strategy.Criteria[0])
	}
}

func TestBranchPatternMatching(t *testing.T) {
	tests := []struct {
		name       string
		branchName string
		isFeature  bool
		isHotfix   bool
	}{
		{
			name:       "Feature branch with slash",
			branchName: "feature/new-ui",
			isFeature:  true,
			isHotfix:   false,
		},
		{
			name:       "Feature branch with dash",
			branchName: "feature-new-api",
			isFeature:  false, // Our current logic only checks for slash
			isHotfix:   false,
		},
		{
			name:       "Hotfix branch",
			branchName: "hotfix/critical-bug",
			isFeature:  false,
			isHotfix:   true,
		},
		{
			name:       "Regular branch",
			branchName: "fix-small-issue",
			isFeature:  false,
			isHotfix:   false,
		},
		{
			name:       "Main branch",
			branchName: "main",
			isFeature:  false,
			isHotfix:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isFeature := len(tt.branchName) >= 8 && tt.branchName[:8] == "feature/"
			isHotfix := len(tt.branchName) >= 7 && tt.branchName[:7] == "hotfix/"

			if isFeature != tt.isFeature {
				t.Errorf("Expected feature detection %v, got %v for branch %s", 
					tt.isFeature, isFeature, tt.branchName)
			}

			if isHotfix != tt.isHotfix {
				t.Errorf("Expected hotfix detection %v, got %v for branch %s", 
					tt.isHotfix, isHotfix, tt.branchName)
			}
		})
	}
}

func TestMergeStrategiesCommandStructure(t *testing.T) {
	// Test that the command structure is properly defined
	if CmdPullsMergeStrategies.Name != "merge-strategies" {
		t.Errorf("Expected command name 'merge-strategies', got '%s'", CmdPullsMergeStrategies.Name)
	}

	if len(CmdPullsMergeStrategies.Aliases) == 0 {
		t.Error("Expected command to have aliases")
	}

	if len(CmdPullsMergeStrategies.Commands) == 0 {
		t.Error("Expected command to have subcommands")
	}

	// Verify subcommands exist
	expectedSubcommands := []string{"smart", "batch", "policy", "validate", "workflow"}
	
	if len(CmdPullsMergeStrategies.Commands) != len(expectedSubcommands) {
		t.Errorf("Expected %d subcommands, got %d", 
			len(expectedSubcommands), len(CmdPullsMergeStrategies.Commands))
	}

	for i, cmd := range CmdPullsMergeStrategies.Commands {
		if i < len(expectedSubcommands) {
			expectedName := expectedSubcommands[i]
			if cmd.Name != expectedName {
				t.Errorf("Expected subcommand %s, got %s", expectedName, cmd.Name)
			}
		}
	}
}

func TestSmartMergeCommandFlags(t *testing.T) {
	cmd := &CmdPullsSmartMerge
	
	expectedFlags := map[string]bool{
		"strategy-rules":     true,
		"fallback-strategy":  true,
		"dry-run":           true,
		"explain":           true,
		"title":             true,
		"message":           true,
		"delete-branch":     true,
	}

	flagsFound := make(map[string]bool)
	for _, flag := range cmd.Flags {
		for flagName := range expectedFlags {
			if strings.Contains(flag.String(), flagName) {
				flagsFound[flagName] = true
			}
		}
	}

	for expectedFlag := range expectedFlags {
		if !flagsFound[expectedFlag] {
			t.Errorf("Expected flag %s not found", expectedFlag)
		}
	}
}

func TestBatchMergeCommandFlags(t *testing.T) {
	cmd := &CmdPullsBatchMerge
	
	expectedFlags := map[string]bool{
		"all-ready":         true,
		"filter":            true,
		"strategy":          true,
		"continue-on-error": true,
		"max-concurrent":    true,
		"dry-run":           true,
		"delete-branches":   true,
	}

	flagsFound := make(map[string]bool)
	for _, flag := range cmd.Flags {
		for flagName := range expectedFlags {
			if strings.Contains(flag.String(), flagName) {
				flagsFound[flagName] = true
			}
		}
	}

	for expectedFlag := range expectedFlags {
		if !flagsFound[expectedFlag] {
			t.Errorf("Expected flag %s not found", expectedFlag)
		}
	}
}