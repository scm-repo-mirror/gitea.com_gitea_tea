// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	stdctx "context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"code.gitea.io/sdk/gitea"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/utils"
	"github.com/urfave/cli/v3"
	"gopkg.in/yaml.v3"
)

// CmdPullsStatus represents a sub command to show PR CI/CD status
var CmdPullsStatus = cli.Command{
	Name:        "status",
	Usage:       "Show CI/CD status for pull request",
	Description: `Show detailed CI/CD pipeline status for a pull request`,
	ArgsUsage:   "<pull index>",
	Action:      RunPullsStatus,
	Flags: []cli.Flag{
		&cli.BoolFlag{
			Name:  "watch",
			Usage: "Watch status changes in real-time",
		},
		&cli.IntFlag{
			Name:  "timeout",
			Usage: "Timeout for watching in seconds",
			Value: 300, // 5 minutes default
		},
		&cli.BoolFlag{
			Name:  "verbose",
			Usage: "Show detailed status information",
		},
		&cli.BoolFlag{
			Name:  "failing-only",
			Usage: "Show only failing checks",
		},
	},
}

// CmdPullsWait represents a sub command to wait for PR checks to complete
var CmdPullsWait = cli.Command{
	Name:        "wait",
	Usage:       "Wait for CI/CD checks to complete",
	Description: `Wait for all CI/CD checks to complete for a pull request`,
	ArgsUsage:   "<pull index>",
	Action:      RunPullsWait,
	Flags: []cli.Flag{
		&cli.IntFlag{
			Name:  "timeout",
			Usage: "Timeout for waiting in seconds",
			Value: 1800, // 30 minutes default
		},
		&cli.IntFlag{
			Name:  "interval",
			Usage: "Check interval in seconds",
			Value: 30,
		},
		&cli.BoolFlag{
			Name:  "fail-fast",
			Usage: "Exit immediately on first failure",
		},
		&cli.BoolFlag{
			Name:  "verbose",
			Usage: "Show detailed progress information",
		},
	},
}

// CmdPullsChecks represents a sub command to list all checks for a PR
var CmdPullsChecks = cli.Command{
	Name:        "checks",
	Usage:       "List all CI/CD checks for pull request",
	Description: `List all CI/CD checks and their status for a pull request`,
	ArgsUsage:   "<pull index>",
	Action:      RunPullsChecks,
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:  "state",
			Usage: "Filter by check state: pending, success, error, failure, warning",
			Value: "all",
		},
		&cli.BoolFlag{
			Name:  "show-urls",
			Usage: "Show target URLs for checks",
		},
		&cli.StringFlag{
			Name:  "format",
			Usage: "Output format: table, json, yaml",
			Value: "table",
		},
	},
}

// RunPullsStatus shows CI/CD status for a PR
func RunPullsStatus(ctx stdctx.Context, cmd *cli.Command) error {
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

	if cmd.Bool("watch") {
		return watchPullStatus(client, teaCtx, pr, cmd.Int("timeout"), cmd.Bool("verbose"))
	}

	return showPullStatus(client, teaCtx, pr, cmd.Bool("verbose"), cmd.Bool("failing-only"))
}

// RunPullsWait waits for PR checks to complete
func RunPullsWait(ctx stdctx.Context, cmd *cli.Command) error {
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

	timeout := time.Duration(cmd.Int("timeout")) * time.Second
	interval := time.Duration(cmd.Int("interval")) * time.Second
	failFast := cmd.Bool("fail-fast")
	verbose := cmd.Bool("verbose")

	return waitForChecks(client, teaCtx, pr, timeout, interval, failFast, verbose)
}

// RunPullsChecks lists all checks for a PR
func RunPullsChecks(ctx stdctx.Context, cmd *cli.Command) error {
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

	stateFilter := strings.ToLower(cmd.String("state"))
	showUrls := cmd.Bool("show-urls")
	format := cmd.String("format")

	return listChecks(client, teaCtx, pr, stateFilter, showUrls, format)
}

// showPullStatus displays the current CI/CD status for a PR
func showPullStatus(client *gitea.Client, ctx *context.TeaContext, pr *gitea.PullRequest, verbose, failingOnly bool) error {
	fmt.Printf("CI/CD Status for PR #%d: %s\n", pr.Index, pr.Title)
	fmt.Printf("Branch: %s -> %s\n", pr.Head.Ref, pr.Base.Ref)
	fmt.Printf("Commit: %s\n\n", pr.Head.Sha[:8])

	// Get combined status
	combinedStatus, _, err := client.GetCombinedStatus(ctx.Owner, ctx.Repo, pr.Head.Sha)
	if err != nil {
		return fmt.Errorf("could not get combined status: %w", err)
	}

	// Display overall status
	statusIcon := getStatusIcon(combinedStatus.State)
	fmt.Printf("Overall Status: %s %s\n", statusIcon, strings.ToUpper(string(combinedStatus.State)))
	
	if combinedStatus.TotalCount == 0 {
		fmt.Println("No CI/CD checks found for this pull request")
		return nil
	}

	fmt.Printf("Total Checks: %d\n\n", combinedStatus.TotalCount)

	// Display individual checks
	fmt.Println("Individual Checks:")
	fmt.Println("==================")

	for _, status := range combinedStatus.Statuses {
		if failingOnly && status.State == gitea.StatusSuccess {
			continue
		}

		icon := getStatusIcon(status.State)
		fmt.Printf("%s %s", icon, status.Context)
		
		if verbose {
			fmt.Printf(" - %s", status.Description)
			if status.TargetURL != "" {
				fmt.Printf(" (%s)", status.TargetURL)
			}
		}
		fmt.Println()
	}

	return nil
}

// watchPullStatus watches for status changes in real-time
func watchPullStatus(client *gitea.Client, ctx *context.TeaContext, pr *gitea.PullRequest, timeout int, verbose bool) error {
	fmt.Printf("Watching CI/CD status for PR #%d...\n", pr.Index)
	fmt.Printf("Press Ctrl+C to stop watching\n\n")

	timeoutDuration := time.Duration(timeout) * time.Second
	ticker := time.NewTicker(10 * time.Second) // Check every 10 seconds
	defer ticker.Stop()

	start := time.Now()
	var lastState gitea.StatusState

	for {
		select {
		case <-ticker.C:
			if time.Since(start) > timeoutDuration {
				fmt.Println("Timeout reached")
				return nil
			}

			combinedStatus, _, err := client.GetCombinedStatus(ctx.Owner, ctx.Repo, pr.Head.Sha)
			if err != nil {
				fmt.Printf("Error getting status: %v\n", err)
				continue
			}

			if combinedStatus.State != lastState {
				timestamp := time.Now().Format("15:04:05")
				icon := getStatusIcon(combinedStatus.State)
				fmt.Printf("[%s] %s Status changed to: %s\n", timestamp, icon, strings.ToUpper(string(combinedStatus.State)))
				
				if verbose && len(combinedStatus.Statuses) > 0 {
					for _, status := range combinedStatus.Statuses {
						if status.State != gitea.StatusSuccess {
							statusIcon := getStatusIcon(status.State)
							fmt.Printf("  %s %s: %s\n", statusIcon, status.Context, status.Description)
						}
					}
				}

				lastState = combinedStatus.State

				// Exit if all checks are complete (success or failure)
				if combinedStatus.State != gitea.StatusPending {
					fmt.Printf("\nAll checks completed with status: %s\n", strings.ToUpper(string(combinedStatus.State)))
					return nil
				}
			}
		}
	}
}

// waitForChecks waits for all checks to complete
func waitForChecks(client *gitea.Client, ctx *context.TeaContext, pr *gitea.PullRequest, timeout, interval time.Duration, failFast, verbose bool) error {
	fmt.Printf("Waiting for CI/CD checks to complete for PR #%d...\n", pr.Index)
	
	start := time.Now()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if time.Since(start) > timeout {
				return fmt.Errorf("timeout waiting for checks to complete")
			}

			combinedStatus, _, err := client.GetCombinedStatus(ctx.Owner, ctx.Repo, pr.Head.Sha)
			if err != nil {
				return fmt.Errorf("could not get combined status: %w", err)
			}

			if verbose {
				elapsed := time.Since(start).Round(time.Second)
				fmt.Printf("[%s] Current status: %s (%d checks)\n", elapsed, strings.ToUpper(string(combinedStatus.State)), combinedStatus.TotalCount)
			}

			// Check if all checks are complete
			if combinedStatus.State != gitea.StatusPending {
				elapsed := time.Since(start).Round(time.Second)
				fmt.Printf("\nAll checks completed after %s with status: %s\n", elapsed, strings.ToUpper(string(combinedStatus.State)))
				
				if combinedStatus.State == gitea.StatusSuccess {
					fmt.Println("✅ All checks passed!")
					return nil
				}
				fmt.Printf("❌ Some checks failed (status: %s)\n", combinedStatus.State)
				if verbose {
					for _, status := range combinedStatus.Statuses {
						if status.State != gitea.StatusSuccess {
							fmt.Printf("  ❌ %s: %s\n", status.Context, status.Description)
						}
					}
				}
				return fmt.Errorf("checks failed")
			}

			// Check for immediate failures if fail-fast is enabled
			if failFast {
				for _, status := range combinedStatus.Statuses {
					if status.State == gitea.StatusError || status.State == gitea.StatusFailure {
						return fmt.Errorf("check failed (fail-fast enabled): %s - %s", status.Context, status.Description)
					}
				}
			}
		}
	}
}

// listChecks lists all checks for a PR
func listChecks(client *gitea.Client, ctx *context.TeaContext, pr *gitea.PullRequest, stateFilter string, showUrls bool, format string) error {
	statuses, _, err := client.ListStatuses(ctx.Owner, ctx.Repo, pr.Head.Sha, gitea.ListStatusesOption{
		ListOptions: gitea.ListOptions{Page: -1}, // Get all statuses
	})
	if err != nil {
		return fmt.Errorf("could not get statuses: %w", err)
	}

	// Filter by state if specified
	var filteredStatuses []*gitea.Status
	for _, status := range statuses {
		if stateFilter == "all" || strings.ToLower(string(status.State)) == stateFilter {
			filteredStatuses = append(filteredStatuses, status)
		}
	}

	switch format {
	case "json":
		return outputJSON(filteredStatuses)
	case "yaml":
		return outputYAML(filteredStatuses)
	default:
		return printChecksTable(filteredStatuses, showUrls)
	}
}

// printChecksTable prints checks in table format
func printChecksTable(statuses []*gitea.Status, showUrls bool) error {
	if len(statuses) == 0 {
		fmt.Println("No checks found")
		return nil
	}

	// Print header
	if showUrls {
		fmt.Printf("%-8s %-30s %-50s %s\n", "STATUS", "CONTEXT", "DESCRIPTION", "URL")
		fmt.Println("========================================================================================================")
	} else {
		fmt.Printf("%-8s %-30s %s\n", "STATUS", "CONTEXT", "DESCRIPTION")
		fmt.Println("=========================================================================")
	}

	// Print each check
	for _, status := range statuses {
		icon := getStatusIcon(status.State)
		context := truncateString(status.Context, 30)
		description := truncateString(status.Description, 50)

		if showUrls {
			url := truncateString(status.TargetURL, 40)
			fmt.Printf("%s %-6s %-30s %-50s %s\n", icon, strings.ToUpper(string(status.State)), context, description, url)
		} else {
			fmt.Printf("%s %-6s %-30s %s\n", icon, strings.ToUpper(string(status.State)), context, description)
		}
	}

	return nil
}

// getStatusIcon returns an appropriate icon for the status state
func getStatusIcon(state gitea.StatusState) string {
	switch state {
	case gitea.StatusSuccess:
		return "✅"
	case gitea.StatusError, gitea.StatusFailure:
		return "❌"
	case gitea.StatusWarning:
		return "⚠️"
	case gitea.StatusPending:
		return "🔄"
	default:
		return "❓"
	}
}

// truncateString truncates a string to the specified length with ellipsis
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

// outputJSON prints statuses in JSON format
func outputJSON(statuses []*gitea.Status) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(statuses)
}

// outputYAML prints statuses in YAML format
func outputYAML(statuses []*gitea.Status) error {
	encoder := yaml.NewEncoder(os.Stdout)
	defer encoder.Close()
	return encoder.Encode(statuses)
}