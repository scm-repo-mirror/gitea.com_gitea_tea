// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	stdctx "context"
	"fmt"
	"strings"
	"time"

	"code.gitea.io/sdk/gitea"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/utils"
	"github.com/urfave/cli/v3"
)

// CmdPullsCICD represents the parent command for CI/CD operations
var CmdPullsCICD = cli.Command{
	Name:        "cicd",
	Aliases:     []string{"ci"},
	Usage:       "CI/CD operations for pull requests",
	Description: `Comprehensive CI/CD management for pull requests including status monitoring, build triggering, and pipeline management`,
	Commands: []*cli.Command{
		&CmdPullsStatus,
		&CmdPullsWait,
		&CmdPullsChecks,
		&CmdPullsTrigger,
		&CmdPullsRetry,
		&CmdPullsPipeline,
	},
}

// CmdPullsPipeline represents a sub command for pipeline management
var CmdPullsPipeline = cli.Command{
	Name:        "pipeline",
	Aliases:     []string{"pipe"},
	Usage:       "Manage CI/CD pipeline for pull request",
	Description: `Comprehensive pipeline management including status overview, logs, and control`,
	ArgsUsage:   "<pull index>",
	Action:      RunPullsPipeline,
	Flags: []cli.Flag{
		&cli.BoolFlag{
			Name:  "logs",
			Usage: "Show pipeline logs (if available)",
		},
		&cli.BoolFlag{
			Name:  "summary",
			Usage: "Show pipeline summary",
		},
		&cli.StringFlag{
			Name:  "filter",
			Usage: "Filter pipeline stages: build, test, deploy, all",
			Value: "all",
		},
		&cli.BoolFlag{
			Name:  "timeline",
			Usage: "Show pipeline execution timeline",
		},
	},
}

// RunPullsPipeline manages CI/CD pipeline for a PR
func RunPullsPipeline(ctx stdctx.Context, cmd *cli.Command) error {
	teaCtx := context.InitCommand(cmd)
	teaCtx.Ensure(context.CtxRequirement{RemoteRepo: true})

	if cmd.Args().Len() != 1 {
		return fmt.Errorf("must specify pull request index")
	}

	idx, err := utils.ArgToIndex(cmd.Args().First())
	if err != nil {
		return err
	}

	client := teaCtx.Login.Client()
	pr, _, err := client.GetPullRequest(teaCtx.Owner, teaCtx.Repo, idx)
	if err != nil {
		return fmt.Errorf("could not get pull request: %w", err)
	}

	showLogs := cmd.Bool("logs")
	showSummary := cmd.Bool("summary")
	filter := cmd.String("filter")
	showTimeline := cmd.Bool("timeline")

	return managePipeline(client, teaCtx, pr, showLogs, showSummary, filter, showTimeline)
}

// managePipeline provides comprehensive pipeline management
func managePipeline(client *gitea.Client, ctx *context.TeaContext, pr *gitea.PullRequest, showLogs, showSummary bool, filter string, showTimeline bool) error {
	fmt.Printf("CI/CD Pipeline for PR #%d: %s\n", pr.Index, pr.Title)
	fmt.Printf("Branch: %s -> %s\n", pr.Head.Ref, pr.Base.Ref)
	fmt.Printf("Commit: %s\n", pr.Head.Sha[:8])
	fmt.Println(strings.Repeat("=", 60))

	// Get combined status and individual statuses
	combinedStatus, _, err := client.GetCombinedStatus(ctx.Owner, ctx.Repo, pr.Head.Sha)
	if err != nil {
		return fmt.Errorf("could not get combined status: %w", err)
	}

	statuses, _, err := client.ListStatuses(ctx.Owner, ctx.Repo, pr.Head.Sha, gitea.ListStatusesOption{
		ListOptions: gitea.ListOptions{Page: -1},
	})
	if err != nil {
		return fmt.Errorf("could not get statuses: %w", err)
	}

	if showSummary {
		return showPipelineSummary(combinedStatus, statuses, filter)
	}

	if showTimeline {
		return showPipelineTimeline(statuses, filter)
	}

	if showLogs {
		return showPipelineLogs(client, ctx, statuses, filter)
	}

	// Default: show comprehensive pipeline overview
	return showPipelineOverview(combinedStatus, statuses, filter)
}

// showPipelineSummary displays a summary of the pipeline
func showPipelineSummary(combinedStatus *gitea.CombinedStatus, statuses []*gitea.Status, filter string) error {
	fmt.Printf("\n📊 Pipeline Summary\n")
	fmt.Println("==================")

	// Overall status
	icon := getStatusIcon(combinedStatus.State)
	fmt.Printf("Overall Status: %s %s\n", icon, strings.ToUpper(string(combinedStatus.State)))
	fmt.Printf("Total Checks: %d\n\n", combinedStatus.TotalCount)

	// Count by status
	statusCount := make(map[gitea.StatusState]int)
	for _, status := range statuses {
		if shouldIncludeInFilter(status.Context, filter) {
			statusCount[status.State]++
		}
	}

	fmt.Println("Check Status Breakdown:")
	for state, count := range statusCount {
		if count > 0 {
			icon := getStatusIcon(state)
			fmt.Printf("  %s %s: %d\n", icon, strings.ToUpper(string(state)), count)
		}
	}

	// Show stage breakdown if filtering
	if filter != "all" {
		fmt.Printf("\nFiltered by: %s\n", filter)
	}

	return nil
}

// showPipelineTimeline displays execution timeline
func showPipelineTimeline(statuses []*gitea.Status, filter string) error {
	fmt.Printf("\n⏱️  Pipeline Timeline\n")
	fmt.Println("===================")

	if len(statuses) == 0 {
		fmt.Println("No checks found")
		return nil
	}

	// Sort statuses by created time
	sortedStatuses := make([]*gitea.Status, 0, len(statuses))
	for _, status := range statuses {
		if shouldIncludeInFilter(status.Context, filter) {
			sortedStatuses = append(sortedStatuses, status)
		}
	}

	for _, status := range sortedStatuses {
		duration := status.Updated.Sub(status.Created).Round(time.Second)
		icon := getStatusIcon(status.State)
		
		fmt.Printf("%s %s [%s] %s -> %s (%s)\n",
			icon,
			status.Context,
			strings.ToUpper(string(status.State)),
			status.Created.Format("15:04:05"),
			status.Updated.Format("15:04:05"),
			duration,
		)
		
		if status.Description != "" {
			fmt.Printf("   %s\n", status.Description)
		}
	}

	return nil
}

// showPipelineLogs attempts to show pipeline logs
func showPipelineLogs(client *gitea.Client, ctx *context.TeaContext, statuses []*gitea.Status, filter string) error {
	fmt.Printf("\n📋 Pipeline Logs\n")
	fmt.Println("===============")

	// Note: Gitea API doesn't provide direct access to action logs
	// This is a placeholder for future implementation when API support is added
	fmt.Println("📝 Log access is limited in current Gitea API")
	fmt.Println("Available information per check:")
	fmt.Println()

	for _, status := range statuses {
		if !shouldIncludeInFilter(status.Context, filter) {
			continue
		}

		icon := getStatusIcon(status.State)
		fmt.Printf("%s %s\n", icon, status.Context)
		fmt.Printf("   Status: %s\n", strings.ToUpper(string(status.State)))
		fmt.Printf("   Description: %s\n", status.Description)
		
		if status.TargetURL != "" {
			fmt.Printf("   Details: %s\n", status.TargetURL)
		}
		
		fmt.Printf("   Created: %s\n", status.Created.Format("2006-01-02 15:04:05"))
		fmt.Printf("   Updated: %s\n", status.Updated.Format("2006-01-02 15:04:05"))
		fmt.Println()
	}

	return nil
}

// showPipelineOverview displays comprehensive pipeline overview
func showPipelineOverview(combinedStatus *gitea.CombinedStatus, statuses []*gitea.Status, filter string) error {
	fmt.Printf("\n🔍 Pipeline Overview\n")
	fmt.Println("===================")

	// Overall status
	icon := getStatusIcon(combinedStatus.State)
	fmt.Printf("Overall Status: %s %s\n", icon, strings.ToUpper(string(combinedStatus.State)))
	fmt.Printf("Total Checks: %d\n", combinedStatus.TotalCount)

	if len(statuses) == 0 {
		fmt.Println("No individual checks found")
		return nil
	}

	// Group checks by stage/category
	stages := groupChecksByStage(statuses, filter)

	for stageName, stageStatuses := range stages {
		fmt.Printf("\n📦 %s Stage\n", strings.Title(stageName))
		fmt.Println(strings.Repeat("-", len(stageName)+7))

		for _, status := range stageStatuses {
			icon := getStatusIcon(status.State)
			duration := status.Updated.Sub(status.Created).Round(time.Second)
			
			fmt.Printf("  %s %-25s %s", icon, status.Context, strings.ToUpper(string(status.State)))
			
			if duration > 0 {
				fmt.Printf(" (%s)", duration)
			}
			fmt.Println()
			
			if status.Description != "" {
				fmt.Printf("     %s\n", status.Description)
			}
		}
	}

	return nil
}

// groupChecksByStage groups checks by their stage/category
func groupChecksByStage(statuses []*gitea.Status, filter string) map[string][]*gitea.Status {
	stages := make(map[string][]*gitea.Status)

	for _, status := range statuses {
		if !shouldIncludeInFilter(status.Context, filter) {
			continue
		}

		stage := categorizeCheck(status.Context)
		stages[stage] = append(stages[stage], status)
	}

	return stages
}

// categorizeCheck determines the stage/category of a check based on its context
func categorizeCheck(context string) string {
	lower := strings.ToLower(context)
	
	// Common CI/CD stage patterns
	if strings.Contains(lower, "build") || strings.Contains(lower, "compile") {
		return "build"
	}
	if strings.Contains(lower, "test") || strings.Contains(lower, "spec") || strings.Contains(lower, "unit") {
		return "test"
	}
	if strings.Contains(lower, "lint") || strings.Contains(lower, "format") || strings.Contains(lower, "style") {
		return "quality"
	}
	if strings.Contains(lower, "security") || strings.Contains(lower, "scan") || strings.Contains(lower, "vulner") {
		return "security"
	}
	if strings.Contains(lower, "deploy") || strings.Contains(lower, "publish") || strings.Contains(lower, "release") {
		return "deploy"
	}
	
	return "other"
}

// shouldIncludeInFilter determines if a check should be included based on the filter
func shouldIncludeInFilter(context, filter string) bool {
	if filter == "all" {
		return true
	}
	
	lower := strings.ToLower(context)
	filterLower := strings.ToLower(filter)
	
	switch filterLower {
	case "build":
		return strings.Contains(lower, "build") || strings.Contains(lower, "compile")
	case "test":
		return strings.Contains(lower, "test") || strings.Contains(lower, "spec") || strings.Contains(lower, "unit")
	case "deploy":
		return strings.Contains(lower, "deploy") || strings.Contains(lower, "publish") || strings.Contains(lower, "release")
	default:
		return strings.Contains(lower, filterLower)
	}
}