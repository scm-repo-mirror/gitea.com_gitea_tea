// Copyright 2021 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	stdctx "context"
	"fmt"
	"time"

	"code.gitea.io/sdk/gitea"
	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/interact"
	"code.gitea.io/tea/modules/task"
	"code.gitea.io/tea/modules/utils"
	"github.com/urfave/cli/v3"
)

// CmdPullsMerge merges a PR
var CmdPullsMerge = cli.Command{
	Name:        "merge",
	Aliases:     []string{"m"},
	Usage:       "Merge a pull request",
	Description: "Merge a pull request",
	ArgsUsage:   "<pull index>",
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:    "style",
			Aliases: []string{"s"},
			Usage:   "Kind of merge to perform: merge, rebase, squash, rebase-merge",
			Value:   "merge",
		},
		&cli.StringFlag{
			Name:    "title",
			Aliases: []string{"t"},
			Usage:   "Merge commit title",
		},
		&cli.StringFlag{
			Name:    "message",
			Aliases: []string{"m"},
			Usage:   "Merge commit message",
		},
		&cli.BoolFlag{
			Name:    "auto",
			Aliases: []string{"auto-merge"},
			Usage:   "Enable auto-merge when all checks pass",
		},
		&cli.BoolFlag{
			Name:  "delete-branch",
			Usage: "Delete head branch after merge",
		},
		&cli.BoolFlag{
			Name:  "force",
			Usage: "Force merge even if checks are failing",
		},
		&cli.BoolFlag{
			Name:  "wait-for-checks",
			Usage: "Wait for CI/CD checks to complete before merging",
		},
		&cli.IntFlag{
			Name:  "timeout",
			Usage: "Timeout for waiting for checks in seconds",
			Value: 1800, // 30 minutes
		},
	}, flags.AllDefaultFlags...),
	Action: RunPullsMerge,
}

// RunPullsMerge merges a PR with CI/CD integration
func RunPullsMerge(_ stdctx.Context, cmd *cli.Command) error {
	ctx := context.InitCommand(cmd)
	ctx.Ensure(context.CtxRequirement{RemoteRepo: true})

	if ctx.Args().Len() != 1 {
		// If no PR index is provided, try interactive mode
		if err := interact.MergePull(ctx); err != nil && !interact.IsQuitting(err) {
			return err
		}
		return nil
	}

	idx, err := utils.ArgToIndex(ctx.Args().First())
	if err != nil {
		return err
	}

	client := ctx.Login.Client()
	
	// If wait-for-checks is enabled, wait for checks to complete first
	if ctx.Bool("wait-for-checks") && !ctx.Bool("force") {
		pr, _, err := client.GetPullRequest(ctx.Owner, ctx.Repo, idx)
		if err != nil {
			return fmt.Errorf("could not get pull request: %w", err)
		}

		fmt.Printf("Waiting for CI/CD checks to complete for PR #%d...\n", pr.Index)
		
		timeout := time.Duration(ctx.Int("timeout")) * time.Second
		err = waitForChecks(client, ctx, pr, timeout, 30*time.Second, false, true)
		if err != nil {
			return fmt.Errorf("checks failed or timed out: %w", err)
		}
		
		fmt.Println("✅ All checks passed, proceeding with merge...")
	}

	// Proceed with the merge
	return task.PullMerge(ctx.Login, ctx.Owner, ctx.Repo, idx, gitea.MergePullRequestOption{
		Style:                  gitea.MergeStyle(ctx.String("style")),
		Title:                  ctx.String("title"),
		Message:                ctx.String("message"),
		MergeWhenChecksSucceed: ctx.Bool("auto"),
		DeleteBranchAfterMerge: ctx.Bool("delete-branch"),
		ForceMerge:             ctx.Bool("force"),
	})
}
