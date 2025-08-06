// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	stdctx "context"
	"fmt"
	"time"

	"code.gitea.io/sdk/gitea"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/utils"
	"github.com/urfave/cli/v3"
)

// CmdPullsTrigger represents a sub command to trigger CI/CD builds
var CmdPullsTrigger = cli.Command{
	Name:        "trigger",
	Aliases:     []string{"build"},
	Usage:       "Trigger CI/CD build for pull request",
	Description: `Trigger or re-trigger CI/CD pipeline for a pull request`,
	ArgsUsage:   "<pull index>",
	Action:      RunPullsTrigger,
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:  "context",
			Usage: "Specific CI context to trigger (optional)",
		},
		&cli.BoolFlag{
			Name:  "wait",
			Usage: "Wait for the triggered build to complete",
		},
		&cli.IntFlag{
			Name:  "timeout",
			Usage: "Timeout for waiting in seconds",
			Value: 1800, // 30 minutes default
		},
		&cli.BoolFlag{
			Name:  "force",
			Usage: "Force trigger even if checks are already running",
		},
	},
}

// CmdPullsRetry represents a sub command to retry failed CI/CD checks
var CmdPullsRetry = cli.Command{
	Name:        "retry",
	Usage:       "Retry failed CI/CD checks for pull request",
	Description: `Retry all failed CI/CD checks for a pull request`,
	ArgsUsage:   "<pull index>",
	Action:      RunPullsRetry,
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:  "context",
			Usage: "Specific failed check context to retry (optional)",
		},
		&cli.BoolFlag{
			Name:  "wait",
			Usage: "Wait for the retried checks to complete",
		},
		&cli.IntFlag{
			Name:  "timeout",
			Usage: "Timeout for waiting in seconds",
			Value: 1800,
		},
	},
}

// RunPullsTrigger triggers CI/CD build for a PR
func RunPullsTrigger(ctx stdctx.Context, cmd *cli.Command) error {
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

	context := cmd.String("context")
	force := cmd.Bool("force")
	wait := cmd.Bool("wait")
	timeout := time.Duration(cmd.Int("timeout")) * time.Second

	return triggerBuild(client, teaCtx, pr, context, force, wait, timeout)
}

// RunPullsRetry retries failed CI/CD checks for a PR
func RunPullsRetry(ctx stdctx.Context, cmd *cli.Command) error {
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

	context := cmd.String("context")
	wait := cmd.Bool("wait")
	timeout := time.Duration(cmd.Int("timeout")) * time.Second

	return retryFailedChecks(client, teaCtx, pr, context, wait, timeout)
}

// triggerBuild triggers a CI/CD build for the PR
func triggerBuild(client *gitea.Client, ctx *context.TeaContext, pr *gitea.PullRequest, context string, force, wait bool, timeout time.Duration) error {
	fmt.Printf("Triggering CI/CD build for PR #%d: %s\n", pr.Index, pr.Title)

	// Check current status first
	if !force {
		combinedStatus, _, err := client.GetCombinedStatus(ctx.Owner, ctx.Repo, pr.Head.Sha)
		if err == nil && combinedStatus.State == gitea.StatusPending {
			fmt.Println("⚠️  Checks are already running. Use --force to trigger anyway.")
			return nil
		}
	}

	// Create a pending status to trigger webhooks/actions
	// Note: This is a workaround since Gitea doesn't have a direct "trigger build" API
	statusOpt := gitea.CreateStatusOption{
		State:       gitea.StatusPending,
		Context:     context,
		Description: "Manually triggered build",
		TargetURL:   "",
	}

	if context == "" {
		statusOpt.Context = "tea/manual-trigger"
	}

	_, _, err := client.CreateStatus(ctx.Owner, ctx.Repo, pr.Head.Sha, statusOpt)
	if err != nil {
		return fmt.Errorf("could not trigger build: %w", err)
	}

	fmt.Printf("✅ Build triggered for commit %s\n", pr.Head.Sha[:8])
	if context != "" {
		fmt.Printf("   Context: %s\n", context)
	}

	if wait {
		fmt.Println("\nWaiting for build to complete...")
		return waitForChecks(client, ctx, pr, timeout, 30*time.Second, false, true)
	}

	return nil
}

// retryFailedChecks retries all failed checks or a specific failed check
func retryFailedChecks(client *gitea.Client, ctx *context.TeaContext, pr *gitea.PullRequest, context string, wait bool, timeout time.Duration) error {
	fmt.Printf("Retrying failed checks for PR #%d: %s\n", pr.Index, pr.Title)

	// Get current statuses to find failed ones
	statuses, _, err := client.ListStatuses(ctx.Owner, ctx.Repo, pr.Head.Sha, gitea.ListStatusesOption{
		ListOptions: gitea.ListOptions{Page: -1},
	})
	if err != nil {
		return fmt.Errorf("could not get current statuses: %w", err)
	}

	var failedContexts []string
	for _, status := range statuses {
		if status.State == gitea.StatusError || status.State == gitea.StatusFailure {
			if context == "" || status.Context == context {
				failedContexts = append(failedContexts, status.Context)
			}
		}
	}

	if len(failedContexts) == 0 {
		if context != "" {
			fmt.Printf("No failed check found with context: %s\n", context)
		} else {
			fmt.Println("No failed checks found to retry")
		}
		return nil
	}

	// Trigger retry for each failed context
	for _, failedContext := range failedContexts {
		statusOpt := gitea.CreateStatusOption{
			State:       gitea.StatusPending,
			Context:     failedContext,
			Description: "Retrying failed check",
			TargetURL:   "",
		}

		_, _, err := client.CreateStatus(ctx.Owner, ctx.Repo, pr.Head.Sha, statusOpt)
		if err != nil {
			fmt.Printf("⚠️  Could not retry check %s: %v\n", failedContext, err)
			continue
		}

		fmt.Printf("🔄 Retrying check: %s\n", failedContext)
	}

	fmt.Printf("✅ Triggered retry for %d failed check(s)\n", len(failedContexts))

	if wait {
		fmt.Println("\nWaiting for retried checks to complete...")
		return waitForChecks(client, ctx, pr, timeout, 30*time.Second, false, true)
	}

	return nil
}