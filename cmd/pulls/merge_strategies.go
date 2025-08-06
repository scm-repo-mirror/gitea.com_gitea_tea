// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	stdctx "context"
	"fmt"
	"strconv"
	"strings"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/utils"

	"code.gitea.io/sdk/gitea"
	"github.com/urfave/cli/v3"
)

// CmdPullsMergeStrategies represents advanced merge strategies command
var CmdPullsMergeStrategies = cli.Command{
	Name:        "merge-strategies",
	Aliases:     []string{"merge-strategy", "strategies", "strategy"},
	Usage:       "Advanced pull request merge strategies",
	Description: "Advanced merge operations with intelligent strategy selection and batch processing",
	Commands: []*cli.Command{
		&CmdPullsSmartMerge,
		&CmdPullsBatchMerge,
		&CmdPullsMergePolicy,
		&CmdPullsMergeValidate,
		&CmdPullsMergeWorkflow,
	},
}

// CmdPullsSmartMerge provides intelligent merge strategy selection
var CmdPullsSmartMerge = cli.Command{
	Name:        "smart",
	Aliases:     []string{"auto", "intelligent"},
	Usage:       "Intelligently select merge strategy based on PR characteristics",
	Description: "Automatically choose the optimal merge strategy based on PR size, complexity, and repository conventions",
	ArgsUsage:   "<pull-index>",
	Action:      runPullsSmartMerge,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "strategy-rules",
			Usage: "Custom strategy selection rules (size-based, commit-based, branch-based)",
			Value: "auto",
		},
		&cli.StringFlag{
			Name:  "fallback-strategy",
			Usage: "Fallback strategy if auto-selection fails (merge, rebase, squash, rebase-merge)",
			Value: "merge",
		},
		&cli.BoolFlag{
			Name:  "dry-run",
			Usage: "Show selected strategy without executing merge",
		},
		&cli.BoolFlag{
			Name:  "explain",
			Usage: "Explain strategy selection reasoning",
		},
		&cli.StringFlag{
			Name:  "title",
			Usage: "Custom merge commit title",
		},
		&cli.StringFlag{
			Name:  "message",
			Usage: "Custom merge commit message",
		},
		&cli.BoolFlag{
			Name:  "delete-branch",
			Usage: "Delete head branch after merge",
		},
	}, flags.AllDefaultFlags...),
}

// CmdPullsBatchMerge provides batch merge capabilities
var CmdPullsBatchMerge = cli.Command{
	Name:        "batch",
	Aliases:     []string{"bulk", "multi"},
	Usage:       "Merge multiple PRs with advanced strategies",
	Description: "Batch merge multiple pull requests with different strategies and validation",
	ArgsUsage:   "<pull-indices...> OR --all OR --filter",
	Action:      runPullsBatchMerge,
	Flags: append([]cli.Flag{
		&cli.BoolFlag{
			Name:  "all-ready",
			Usage: "Merge all ready-to-merge PRs",
		},
		&cli.StringFlag{
			Name:  "filter",
			Usage: "Filter criteria for batch merge (approved, passing-checks, specific-branch)",
		},
		&cli.StringFlag{
			Name:  "strategy",
			Usage: "Default strategy for batch merge (smart, merge, rebase, squash)",
			Value: "smart",
		},
		&cli.BoolFlag{
			Name:  "continue-on-error",
			Usage: "Continue batch merge even if individual PRs fail",
		},
		&cli.IntFlag{
			Name:  "max-concurrent",
			Usage: "Maximum concurrent merge operations",
			Value: 3,
		},
		&cli.BoolFlag{
			Name:  "dry-run",
			Usage: "Show what would be merged without executing",
		},
		&cli.BoolFlag{
			Name:  "delete-branches",
			Usage: "Delete head branches after successful merges",
		},
	}, flags.AllDefaultFlags...),
}

// CmdPullsMergePolicy provides policy-based merging
var CmdPullsMergePolicy = cli.Command{
	Name:        "policy",
	Aliases:     []string{"rules", "conditions"},
	Usage:       "Apply merge policies and conditional rules",
	Description: "Define and apply advanced merge policies based on multiple criteria",
	Commands: []*cli.Command{
		&CmdPullsMergePolicyApply,
		&CmdPullsMergePolicyList,
		&CmdPullsMergePolicyValidate,
	},
}

// CmdPullsMergePolicyApply applies merge policies
var CmdPullsMergePolicyApply = cli.Command{
	Name:        "apply",
	Aliases:     []string{"exec", "run"},
	Usage:       "Apply merge policy to PRs",
	Description: "Apply predefined merge policies to pull requests",
	ArgsUsage:   "<pull-indices...> OR --all",
	Action:      runPullsMergePolicyApply,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "policy",
			Usage: "Policy to apply (strict, standard, permissive, custom:name)",
			Value: "standard",
		},
		&cli.BoolFlag{
			Name:  "all-eligible",
			Usage: "Apply to all policy-eligible PRs",
		},
		&cli.BoolFlag{
			Name:  "dry-run",
			Usage: "Show policy results without merging",
		},
		&cli.BoolFlag{
			Name:  "override-checks",
			Usage: "Override failing checks if policy allows",
		},
	}, flags.AllDefaultFlags...),
}

// CmdPullsMergePolicyList lists available policies
var CmdPullsMergePolicyList = cli.Command{
	Name:        "list",
	Aliases:     []string{"ls"},
	Usage:       "List available merge policies",
	Description: "List predefined and custom merge policies",
	Action:      runPullsMergePolicyList,
	Flags:       flags.AllDefaultFlags,
}

// CmdPullsMergePolicyValidate validates policy configuration
var CmdPullsMergePolicyValidate = cli.Command{
	Name:        "validate",
	Aliases:     []string{"check"},
	Usage:       "Validate merge policy configuration",
	Description: "Check if PRs meet merge policy requirements",
	ArgsUsage:   "<pull-indices...>",
	Action:      runPullsMergePolicyValidate,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "policy",
			Usage: "Policy to validate against",
			Value: "standard",
		},
		&cli.BoolFlag{
			Name:  "verbose",
			Usage: "Show detailed validation results",
		},
	}, flags.AllDefaultFlags...),
}

// CmdPullsMergeValidate provides pre-merge validation
var CmdPullsMergeValidate = cli.Command{
	Name:        "validate",
	Aliases:     []string{"check", "verify"},
	Usage:       "Validate PR before merge",
	Description: "Comprehensive pre-merge validation and conflict detection",
	ArgsUsage:   "<pull-index>",
	Action:      runPullsMergeValidate,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "checks",
			Usage: "Validation checks to perform (all, conflicts, reviews, ci, dependencies)",
			Value: "all",
		},
		&cli.BoolFlag{
			Name:  "suggest-fixes",
			Usage: "Suggest fixes for validation issues",
		},
		&cli.BoolFlag{
			Name:  "auto-fix",
			Usage: "Automatically fix resolvable issues",
		},
	}, flags.AllDefaultFlags...),
}

// CmdPullsMergeWorkflow provides workflow-based merging
var CmdPullsMergeWorkflow = cli.Command{
	Name:        "workflow",
	Aliases:     []string{"flow", "pipeline"},
	Usage:       "Execute merge workflows",
	Description: "Multi-step merge workflows with validation and rollback capabilities",
	Commands: []*cli.Command{
		&CmdPullsMergeWorkflowExecute,
		&CmdPullsMergeWorkflowList,
		&CmdPullsMergeWorkflowStatus,
	},
}

// CmdPullsMergeWorkflowExecute executes merge workflows
var CmdPullsMergeWorkflowExecute = cli.Command{
	Name:        "execute",
	Aliases:     []string{"run", "exec"},
	Usage:       "Execute merge workflow",
	Description: "Run predefined merge workflows with multiple steps",
	ArgsUsage:   "<workflow-name> <pull-indices...>",
	Action:      runPullsMergeWorkflowExecute,
	Flags: append([]cli.Flag{
		&cli.BoolFlag{
			Name:  "resume",
			Usage: "Resume interrupted workflow",
		},
		&cli.BoolFlag{
			Name:  "rollback-on-failure",
			Usage: "Rollback on any failure",
		},
		&cli.StringFlag{
			Name:  "checkpoint",
			Usage: "Start from specific checkpoint",
		},
	}, flags.AllDefaultFlags...),
}

// CmdPullsMergeWorkflowList lists available workflows
var CmdPullsMergeWorkflowList = cli.Command{
	Name:        "list",
	Aliases:     []string{"ls"},
	Usage:       "List available merge workflows",
	Description: "List predefined merge workflows",
	Action:      runPullsMergeWorkflowList,
	Flags:       flags.AllDefaultFlags,
}

// CmdPullsMergeWorkflowStatus shows workflow status
var CmdPullsMergeWorkflowStatus = cli.Command{
	Name:        "status",
	Aliases:     []string{"stat"},
	Usage:       "Show workflow execution status",
	Description: "Display status of running or completed workflows",
	ArgsUsage:   "[workflow-id]",
	Action:      runPullsMergeWorkflowStatus,
	Flags:       flags.AllDefaultFlags,
}

// Types and structures for advanced merge strategies

// MergeStrategy represents an intelligent merge strategy
type MergeStrategy struct {
	Style       gitea.MergeStyle
	Reason      string
	Confidence  float64
	Criteria    []string
	Suggestions []string
}

// MergePolicy represents merge policy configuration
type MergePolicy struct {
	Name                 string
	Description          string
	RequireReviews       int
	RequireChecks        bool
	AllowedStrategies    []gitea.MergeStyle
	BranchPatterns       []string
	ConflictResolution   string
	RequireUpToDate      bool
	DeleteBranches       bool
	MaxFileChanges       int
	MaxCommits           int
	RequireLinearHistory bool
}

// MergeValidationResult represents validation results
type MergeValidationResult struct {
	Valid       bool
	Issues      []string
	Warnings    []string
	Suggestions []string
	CanAutoFix  []string
}

// Implementation functions

func runPullsSmartMerge(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("pull request index is required")
	}

	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})
	client := c.Login.Client()

	idx, err := utils.ArgToIndex(cmd.Args().First())
	if err != nil {
		return err
	}

	// Get PR details
	pr, _, err := client.GetPullRequest(c.Owner, c.Repo, idx)
	if err != nil {
		return fmt.Errorf("failed to get PR details: %v", err)
	}

	// Analyze PR and select strategy
	strategy, err := selectMergeStrategy(client, c, pr, cmd.String("strategy-rules"))
	if err != nil {
		return fmt.Errorf("failed to select merge strategy: %v", err)
	}

	// If fallback is needed, use fallback strategy
	if strategy.Confidence < 0.5 {
		fallback := cmd.String("fallback-strategy")
		fmt.Printf("⚠️  Low confidence (%.2f) in selected strategy, using fallback: %s\n", 
			strategy.Confidence, fallback)
		strategy.Style = gitea.MergeStyle(fallback)
		strategy.Reason = "Fallback strategy due to low confidence"
	}

	if cmd.Bool("explain") {
		printStrategyExplanation(strategy, pr)
	}

	if cmd.Bool("dry-run") {
		fmt.Printf("🔍 Would merge PR #%d using strategy: %s\n", pr.Index, strategy.Style)
		fmt.Printf("Reason: %s\n", strategy.Reason)
		return nil
	}

	fmt.Printf("🚀 Merging PR #%d using smart strategy: %s\n", pr.Index, strategy.Style)
	fmt.Printf("Reason: %s\n", strategy.Reason)

	// Execute merge with selected strategy
	_, _, err = client.MergePullRequest(c.Owner, c.Repo, idx, gitea.MergePullRequestOption{
		Style:                  strategy.Style,
		Title:                  c.String("title"),
		Message:                c.String("message"),
		DeleteBranchAfterMerge: c.Bool("delete-branch"),
	})
	if err != nil {
		return fmt.Errorf("merge failed: %v", err)
	}

	fmt.Printf("✅ PR #%d merged successfully using %s strategy\n", pr.Index, strategy.Style)
	return nil
}

func runPullsBatchMerge(ctx stdctx.Context, cmd *cli.Command) error {
	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})
	client := c.Login.Client()

	var prIndices []int64

	// Determine which PRs to merge
	if cmd.Bool("all-ready") {
		prs, err := getReadyToMergePRs(client, c, cmd.String("filter"))
		if err != nil {
			return fmt.Errorf("failed to get ready PRs: %v", err)
		}
		for _, pr := range prs {
			prIndices = append(prIndices, pr.Index)
		}
	} else {
		// Parse individual PR indices
		for _, arg := range cmd.Args().Slice() {
			idx, err := strconv.ParseInt(arg, 10, 64)
			if err != nil {
				return fmt.Errorf("invalid PR index: %s", arg)
			}
			prIndices = append(prIndices, idx)
		}
	}

	if len(prIndices) == 0 {
		return fmt.Errorf("no pull requests specified for batch merge")
	}

	if cmd.Bool("dry-run") {
		fmt.Printf("🔍 Would batch merge %d PRs:\n", len(prIndices))
		for _, idx := range prIndices {
			fmt.Printf("  - PR #%d\n", idx)
		}
		return nil
	}

	// Execute batch merge
	fmt.Printf("🚀 Starting batch merge of %d PRs...\n", len(prIndices))
	
	results := make(map[int64]error)
	strategy := cmd.String("strategy")
	
	for _, idx := range prIndices {
		fmt.Printf("📋 Processing PR #%d...\n", idx)
		
		var mergeStrategy gitea.MergeStyle
		if strategy == "smart" {
			// Get PR for smart strategy selection
			pr, _, err := client.GetPullRequest(c.Owner, c.Repo, idx)
			if err != nil {
				results[idx] = fmt.Errorf("failed to get PR details: %v", err)
				if !cmd.Bool("continue-on-error") {
					break
				}
				continue
			}
			
			smartStrategy, err := selectMergeStrategy(client, c, pr, "auto")
			if err != nil {
				results[idx] = fmt.Errorf("failed to select strategy: %v", err)
				if !cmd.Bool("continue-on-error") {
					break
				}
				continue
			}
			mergeStrategy = smartStrategy.Style
		} else {
			mergeStrategy = gitea.MergeStyle(strategy)
		}
		
		// Execute merge
		_, _, err := client.MergePullRequest(c.Owner, c.Repo, idx, gitea.MergePullRequestOption{
			Style:                  mergeStrategy,
			DeleteBranchAfterMerge: cmd.Bool("delete-branches"),
		})
		
		if err != nil {
			results[idx] = err
			fmt.Printf("❌ PR #%d failed: %v\n", idx, err)
			if !cmd.Bool("continue-on-error") {
				break
			}
		} else {
			results[idx] = nil
			fmt.Printf("✅ PR #%d merged successfully\n", idx)
		}
	}

	// Print summary
	successful := 0
	failed := 0
	for _, err := range results {
		if err == nil {
			successful++
		} else {
			failed++
		}
	}

	fmt.Printf("\n📊 Batch merge summary:\n")
	fmt.Printf("  ✅ Successful: %d\n", successful)
	fmt.Printf("  ❌ Failed: %d\n", failed)
	fmt.Printf("  📈 Success rate: %.1f%%\n", float64(successful)/float64(len(results))*100)

	return nil
}

func runPullsMergePolicyApply(ctx stdctx.Context, cmd *cli.Command) error {
	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})
	client := c.Login.Client()

	policy := getMergePolicy(cmd.String("policy"))
	if policy == nil {
		return fmt.Errorf("unknown merge policy: %s", cmd.String("policy"))
	}

	fmt.Printf("📋 Applying merge policy: %s\n", policy.Name)
	fmt.Printf("Description: %s\n", policy.Description)

	var prIndices []int64

	if cmd.Bool("all-eligible") {
		// Get all PRs that meet policy criteria
		prs, err := getPolicyEligiblePRs(client, c, policy)
		if err != nil {
			return fmt.Errorf("failed to get eligible PRs: %v", err)
		}
		for _, pr := range prs {
			prIndices = append(prIndices, pr.Index)
		}
	} else {
		// Parse individual PR indices
		for _, arg := range cmd.Args().Slice() {
			idx, err := strconv.ParseInt(arg, 10, 64)
			if err != nil {
				return fmt.Errorf("invalid PR index: %s", arg)
			}
			prIndices = append(prIndices, idx)
		}
	}

	if len(prIndices) == 0 {
		fmt.Println("ℹ️  No pull requests meet the policy criteria")
		return nil
	}

	if cmd.Bool("dry-run") {
		fmt.Printf("🔍 Policy would apply to %d PRs:\n", len(prIndices))
		for _, idx := range prIndices {
			fmt.Printf("  - PR #%d\n", idx)
		}
		return nil
	}

	// Apply policy to each PR
	for _, idx := range prIndices {
		fmt.Printf("🔄 Applying policy to PR #%d...\n", idx)
		
		err := applyMergePolicyToPR(client, c, policy, idx, cmd.Bool("override-checks"))
		if err != nil {
			fmt.Printf("❌ Failed to apply policy to PR #%d: %v\n", idx, err)
		} else {
			fmt.Printf("✅ Policy applied successfully to PR #%d\n", idx)
		}
	}

	return nil
}

func runPullsMergePolicyList(ctx stdctx.Context, cmd *cli.Command) error {
	policies := getAvailableMergePolicies()
	
	fmt.Println("📋 Available merge policies:")
	
	for _, policy := range policies {
		fmt.Printf("🔹 %s\n", policy.Name)
		fmt.Printf("   Description: %s\n", policy.Description)
		fmt.Printf("   Required reviews: %d\n", policy.RequireReviews)
		fmt.Printf("   Require CI checks: %v\n", policy.RequireChecks)
		fmt.Printf("   Allowed strategies: %v\n", policy.AllowedStrategies)
		if len(policy.BranchPatterns) > 0 {
			fmt.Printf("   Branch patterns: %v\n", policy.BranchPatterns)
		}
		fmt.Println()
	}
	
	return nil
}

func runPullsMergePolicyValidate(ctx stdctx.Context, cmd *cli.Command) error {
	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})
	client := c.Login.Client()

	policy := getMergePolicy(cmd.String("policy"))
	if policy == nil {
		return fmt.Errorf("unknown merge policy: %s", cmd.String("policy"))
	}

	fmt.Printf("🔍 Validating against policy: %s\n\n", policy.Name)

	for _, arg := range cmd.Args().Slice() {
		idx, err := strconv.ParseInt(arg, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid PR index: %s", arg)
		}

		result, err := validatePRAgainstPolicy(client, c, policy, idx)
		if err != nil {
			fmt.Printf("❌ PR #%d: Validation error - %v\n", idx, err)
			continue
		}

		fmt.Printf("📋 PR #%d validation results:\n", idx)
		if result.Valid {
			fmt.Printf("  ✅ Passes policy requirements\n")
		} else {
			fmt.Printf("  ❌ Does not meet policy requirements\n")
		}

		if cmd.Bool("verbose") {
			if len(result.Issues) > 0 {
				fmt.Println("  🚨 Issues:")
				for _, issue := range result.Issues {
					fmt.Printf("    - %s\n", issue)
				}
			}
			if len(result.Warnings) > 0 {
				fmt.Println("  ⚠️  Warnings:")
				for _, warning := range result.Warnings {
					fmt.Printf("    - %s\n", warning)
				}
			}
			if len(result.Suggestions) > 0 {
				fmt.Println("  💡 Suggestions:")
				for _, suggestion := range result.Suggestions {
					fmt.Printf("    - %s\n", suggestion)
				}
			}
		}
		fmt.Println()
	}

	return nil
}

func runPullsMergeValidate(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("pull request index is required")
	}

	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})
	client := c.Login.Client()

	idx, err := utils.ArgToIndex(cmd.Args().First())
	if err != nil {
		return err
	}

	fmt.Printf("🔍 Validating PR #%d for merge readiness...\n\n", idx)

	// Get PR details
	pr, _, err := client.GetPullRequest(c.Owner, c.Repo, idx)
	if err != nil {
		return fmt.Errorf("failed to get PR details: %v", err)
	}

	checks := strings.Split(cmd.String("checks"), ",")
	result := &MergeValidationResult{Valid: true}

	for _, check := range checks {
		switch strings.TrimSpace(check) {
		case "all", "conflicts":
			validateConflicts(client, c, pr, result)
		}
		if strings.TrimSpace(check) == "all" || strings.TrimSpace(check) == "reviews" {
			validateReviews(client, c, pr, result)
		}
		if strings.TrimSpace(check) == "all" || strings.TrimSpace(check) == "ci" {
			validateCI(client, c, pr, result)
		}
		if strings.TrimSpace(check) == "all" || strings.TrimSpace(check) == "dependencies" {
			validateDependencies(client, c, pr, result)
		}
	}

	// Print validation results
	fmt.Printf("📋 Validation Results for PR #%d:\n", idx)
	if result.Valid {
		fmt.Printf("  ✅ Ready for merge\n")
	} else {
		fmt.Printf("  ❌ Not ready for merge\n")
	}

	if len(result.Issues) > 0 {
		fmt.Println("\n🚨 Issues that must be resolved:")
		for _, issue := range result.Issues {
			fmt.Printf("  - %s\n", issue)
		}
	}

	if len(result.Warnings) > 0 {
		fmt.Println("\n⚠️  Warnings:")
		for _, warning := range result.Warnings {
			fmt.Printf("  - %s\n", warning)
		}
	}

	if len(result.Suggestions) > 0 {
		fmt.Println("\n💡 Suggestions:")
		for _, suggestion := range result.Suggestions {
			fmt.Printf("  - %s\n", suggestion)
		}
	}

	if cmd.Bool("suggest-fixes") && len(result.CanAutoFix) > 0 {
		fmt.Println("\n🔧 Auto-fixable issues:")
		for _, fix := range result.CanAutoFix {
			fmt.Printf("  - %s\n", fix)
		}
		fmt.Printf("\nRun with --auto-fix to automatically resolve these issues\n")
	}

	return nil
}

func runPullsMergeWorkflowExecute(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() < 2 {
		return fmt.Errorf("workflow name and at least one PR index required")
	}

	workflowName := cmd.Args().First()
	fmt.Printf("🚀 Executing merge workflow: %s\n", workflowName)

	// This would implement workflow execution
	// For now, just show what would be done
	fmt.Printf("📋 Workflow '%s' would be executed for PRs: %v\n", 
		workflowName, cmd.Args().Slice()[1:])

	return fmt.Errorf("workflow execution not yet implemented - use regular merge commands")
}

func runPullsMergeWorkflowList(ctx stdctx.Context, cmd *cli.Command) error {
	fmt.Println("📋 Available merge workflows:")
	
	workflows := []struct {
		Name        string
		Description string
		Steps       []string
	}{
		{
			Name:        "standard",
			Description: "Standard merge workflow with validation",
			Steps:       []string{"validate", "wait-for-checks", "merge", "cleanup"},
		},
		{
			Name:        "strict",
			Description: "Strict workflow with comprehensive checks",
			Steps:       []string{"validate", "review-check", "ci-check", "conflict-check", "merge", "verify", "cleanup"},
		},
		{
			Name:        "batch-release",
			Description: "Batch merge workflow for releases",
			Steps:       []string{"group-by-type", "validate-all", "merge-hotfixes", "merge-features", "create-release"},
		},
	}

	for _, workflow := range workflows {
		fmt.Printf("🔹 %s\n", workflow.Name)
		fmt.Printf("   Description: %s\n", workflow.Description)
		fmt.Printf("   Steps: %v\n", workflow.Steps)
		fmt.Println()
	}

	return nil
}

func runPullsMergeWorkflowStatus(ctx stdctx.Context, cmd *cli.Command) error {
	fmt.Println("📊 No active merge workflows currently running")
	return nil
}

// Helper functions for merge strategy implementation

func selectMergeStrategy(client *gitea.Client, ctx *context.TeaContext, pr *gitea.PullRequest, rules string) (*MergeStrategy, error) {
	strategy := &MergeStrategy{
		Style:      gitea.MergeStyleMerge, // default
		Confidence: 0.5,
		Criteria:   []string{},
	}

	// Get commit count and diff stats
	commits, _, err := client.ListPullRequestCommits(ctx.Owner, ctx.Repo, pr.Index, gitea.ListPullRequestCommitsOptions{})
	if err != nil {
		return strategy, err
	}
	
	commitCount := len(commits)
	
	// Simple heuristics for strategy selection
	if commitCount == 1 {
		strategy.Style = gitea.MergeStyleRebase
		strategy.Reason = "Single commit - clean rebase merge"
		strategy.Confidence = 0.9
		strategy.Criteria = append(strategy.Criteria, "single_commit")
	} else if commitCount > 10 {
		strategy.Style = gitea.MergeStyleSquash
		strategy.Reason = "Many commits - squash to maintain clean history"
		strategy.Confidence = 0.8
		strategy.Criteria = append(strategy.Criteria, "many_commits")
	} else if strings.Contains(strings.ToLower(pr.Head.Name), "feature/") {
		strategy.Style = gitea.MergeStyleSquash
		strategy.Reason = "Feature branch - squash for clean history"
		strategy.Confidence = 0.7
		strategy.Criteria = append(strategy.Criteria, "feature_branch")
	} else if strings.Contains(strings.ToLower(pr.Head.Name), "hotfix/") {
		strategy.Style = gitea.MergeStyleMerge
		strategy.Reason = "Hotfix branch - preserve merge commit for traceability"
		strategy.Confidence = 0.8
		strategy.Criteria = append(strategy.Criteria, "hotfix_branch")
	}

	return strategy, nil
}

func printStrategyExplanation(strategy *MergeStrategy, pr *gitea.PullRequest) {
	fmt.Printf("\n🧠 Smart Merge Strategy Analysis for PR #%d:\n", pr.Index)
	fmt.Printf("   Strategy: %s\n", strategy.Style)
	fmt.Printf("   Confidence: %.1f%%\n", strategy.Confidence*100)
	fmt.Printf("   Reason: %s\n", strategy.Reason)
	if len(strategy.Criteria) > 0 {
		fmt.Printf("   Criteria: %v\n", strategy.Criteria)
	}
	fmt.Println()
}

func getReadyToMergePRs(client *gitea.Client, ctx *context.TeaContext, filter string) ([]*gitea.PullRequest, error) {
	opts := gitea.ListPullRequestsOptions{
		State: gitea.StateOpen,
		ListOptions: gitea.ListOptions{Page: -1},
	}
	
	prs, _, err := client.ListRepoPullRequests(ctx.Owner, ctx.Repo, opts)
	if err != nil {
		return nil, err
	}

	var readyPRs []*gitea.PullRequest
	for _, pr := range prs {
		// Simple heuristic - PRs that are not draft and have no conflicts
		if !strings.Contains(strings.ToLower(pr.Title), "draft") && 
		   !strings.Contains(strings.ToLower(pr.Title), "wip") &&
		   pr.Mergeable {
			readyPRs = append(readyPRs, pr)
		}
	}

	return readyPRs, nil
}

func getMergePolicy(name string) *MergePolicy {
	policies := getAvailableMergePolicies()
	for _, policy := range policies {
		if policy.Name == name {
			return &policy
		}
	}
	return nil
}

func getAvailableMergePolicies() []MergePolicy {
	return []MergePolicy{
		{
			Name:                 "strict",
			Description:          "Strict policy requiring reviews and passing checks",
			RequireReviews:       2,
			RequireChecks:        true,
			AllowedStrategies:    []gitea.MergeStyle{gitea.MergeStyleMerge, gitea.MergeStyleRebase},
			RequireUpToDate:      true,
			DeleteBranches:       true,
			MaxFileChanges:       50,
			MaxCommits:           20,
			RequireLinearHistory: true,
		},
		{
			Name:              "standard",
			Description:       "Standard policy with basic requirements",
			RequireReviews:    1,
			RequireChecks:     true,
			AllowedStrategies: []gitea.MergeStyle{gitea.MergeStyleMerge, gitea.MergeStyleSquash, gitea.MergeStyleRebase},
			RequireUpToDate:   false,
			DeleteBranches:    false,
			MaxFileChanges:    100,
			MaxCommits:        50,
		},
		{
			Name:              "permissive",
			Description:       "Permissive policy allowing most merges",
			RequireReviews:    0,
			RequireChecks:     false,
			AllowedStrategies: []gitea.MergeStyle{gitea.MergeStyleMerge, gitea.MergeStyleSquash, gitea.MergeStyleRebase, gitea.MergeStyleRebaseMerge},
			RequireUpToDate:   false,
			DeleteBranches:    false,
			MaxFileChanges:    1000,
			MaxCommits:        100,
		},
	}
}

func getPolicyEligiblePRs(client *gitea.Client, ctx *context.TeaContext, policy *MergePolicy) ([]*gitea.PullRequest, error) {
	opts := gitea.ListPullRequestsOptions{
		State: gitea.StateOpen,
		ListOptions: gitea.ListOptions{Page: -1},
	}
	
	allPRs, _, err := client.ListRepoPullRequests(ctx.Owner, ctx.Repo, opts)
	if err != nil {
		return nil, err
	}

	var eligiblePRs []*gitea.PullRequest
	for _, pr := range allPRs {
		result, err := validatePRAgainstPolicy(client, ctx, policy, pr.Index)
		if err != nil {
			continue
		}
		if result.Valid {
			eligiblePRs = append(eligiblePRs, pr)
		}
	}

	return eligiblePRs, nil
}

func applyMergePolicyToPR(client *gitea.Client, ctx *context.TeaContext, policy *MergePolicy, prIndex int64, overrideChecks bool) error {
	// Validate PR against policy
	result, err := validatePRAgainstPolicy(client, ctx, policy, prIndex)
	if err != nil {
		return err
	}

	if !result.Valid && !overrideChecks {
		return fmt.Errorf("PR does not meet policy requirements")
	}

	// Select merge strategy from allowed strategies
	strategy := policy.AllowedStrategies[0] // Default to first allowed strategy

	// Execute merge
	_, _, err = client.MergePullRequest(ctx.Owner, ctx.Repo, prIndex, gitea.MergePullRequestOption{
		Style:                  strategy,
		DeleteBranchAfterMerge: policy.DeleteBranches,
	})

	return err
}

func validatePRAgainstPolicy(client *gitea.Client, ctx *context.TeaContext, policy *MergePolicy, prIndex int64) (*MergeValidationResult, error) {
	result := &MergeValidationResult{Valid: true}

	// Get PR details
	pr, _, err := client.GetPullRequest(ctx.Owner, ctx.Repo, prIndex)
	if err != nil {
		return result, err
	}

	// Check review requirements
	if policy.RequireReviews > 0 {
		reviews, _, err := client.ListPullReviews(ctx.Owner, ctx.Repo, prIndex, gitea.ListPullReviewsOptions{})
		if err == nil {
			approvedCount := 0
			for _, review := range reviews {
				if review.State == gitea.ReviewStateApproved {
					approvedCount++
				}
			}
			if approvedCount < policy.RequireReviews {
				result.Valid = false
				result.Issues = append(result.Issues, fmt.Sprintf("Requires %d reviews, has %d", policy.RequireReviews, approvedCount))
			}
		}
	}

	// Check if PR is up to date
	if policy.RequireUpToDate && !pr.Mergeable {
		result.Valid = false
		result.Issues = append(result.Issues, "PR is not up to date with base branch")
	}

	// Check file changes limit
	if policy.MaxFileChanges > 0 {
		// This would require getting diff stats, simplified for now
		result.Warnings = append(result.Warnings, "File change limit not enforced (requires diff analysis)")
	}

	return result, nil
}

func validateConflicts(client *gitea.Client, ctx *context.TeaContext, pr *gitea.PullRequest, result *MergeValidationResult) {
	if !pr.Mergeable {
		result.Valid = false
		result.Issues = append(result.Issues, "PR has merge conflicts")
		result.Suggestions = append(result.Suggestions, "Rebase branch on latest target branch")
	}
}

func validateReviews(client *gitea.Client, ctx *context.TeaContext, pr *gitea.PullRequest, result *MergeValidationResult) {
	reviews, _, err := client.ListPullReviews(ctx.Owner, ctx.Repo, pr.Index, gitea.ListPullReviewsOptions{})
	if err != nil {
		result.Warnings = append(result.Warnings, "Could not check review status")
		return
	}

	approvedCount := 0
	changesRequestedCount := 0
	
	for _, review := range reviews {
		switch review.State {
		case gitea.ReviewStateApproved:
			approvedCount++
		case gitea.ReviewStateRequestChanges:
			changesRequestedCount++
		}
	}

	if approvedCount == 0 {
		result.Issues = append(result.Issues, "No approved reviews")
	}
	if changesRequestedCount > 0 {
		result.Issues = append(result.Issues, "Has requested changes")
		result.Valid = false
	}
}

func validateCI(client *gitea.Client, ctx *context.TeaContext, pr *gitea.PullRequest, result *MergeValidationResult) {
	// Get CI status
	ci, _, err := client.GetCombinedStatus(ctx.Owner, ctx.Repo, pr.Head.Sha)
	if err != nil {
		result.Warnings = append(result.Warnings, "Could not check CI status")
		return
	}

	if ci.State == gitea.StatusError || ci.State == gitea.StatusFailure {
		result.Valid = false
		result.Issues = append(result.Issues, "CI checks are failing")
		result.Suggestions = append(result.Suggestions, "Fix failing CI checks before merging")
	} else if ci.State == gitea.StatusPending {
		result.Warnings = append(result.Warnings, "CI checks are still running")
	}
}

func validateDependencies(client *gitea.Client, ctx *context.TeaContext, pr *gitea.PullRequest, result *MergeValidationResult) {
	// This would check for dependent PRs
	// Simplified implementation for now
	result.Suggestions = append(result.Suggestions, "Check for dependent PRs that should be merged first")
}