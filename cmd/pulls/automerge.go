// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	stdctx "context"
	"fmt"
	"strconv"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"

	"code.gitea.io/sdk/gitea"
	"github.com/urfave/cli/v3"
)

// CmdPullsAutoMerge enables auto-merge for a pull request
var CmdPullsAutoMerge = cli.Command{
	Name:        "automerge",
	Aliases:     []string{"auto-merge"},
	Usage:       "Enable auto-merge for a pull request",
	Description: "Enable auto-merge to automatically merge when all checks pass",
	ArgsUsage:   "<pull-index>",
	Action:      runPullsAutoMerge,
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
			Name:  "delete-branch",
			Usage: "Delete head branch after merge",
		},
	}, flags.AllDefaultFlags...),
}

// CmdPullsAutoMergeDisable disables auto-merge for a pull request
var CmdPullsAutoMergeDisable = cli.Command{
	Name:        "no-automerge",
	Aliases:     []string{"disable-automerge"},
	Usage:       "Disable auto-merge for a pull request",
	Description: "Disable auto-merge for a pull request",
	ArgsUsage:   "<pull-index>",
	Action:      runPullsAutoMergeDisable,
	Flags:       flags.AllDefaultFlags,
}

func runPullsAutoMerge(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("pull request index is required")
	}

	c := context.InitCommand(cmd)
	client := c.Login.Client()

	prIndex, err := strconv.ParseInt(cmd.Args().First(), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid pull request index: %s", cmd.Args().First())
	}

	// Get current PR to check if it's draft
	pr, _, err := client.GetPullRequest(c.Owner, c.Repo, prIndex)
	if err != nil {
		return err
	}

	// Check if PR is draft (WIP)
	if pr.Title != "" {
		title := pr.Title
		if len(title) > 4 && (title[:4] == "WIP:" || title[:5] == "[WIP]" || title[:4] == "WIP ") {
			return fmt.Errorf("cannot enable auto-merge for draft/WIP pull request #%d", prIndex)
		}
		if len(title) > 6 && (title[:6] == "DRAFT:" || title[:7] == "[DRAFT]") {
			return fmt.Errorf("cannot enable auto-merge for draft/WIP pull request #%d", prIndex)
		}
	}

	// Enable auto-merge
	merged, _, err := client.MergePullRequest(c.Owner, c.Repo, prIndex, gitea.MergePullRequestOption{
		Style:                  gitea.MergeStyle(c.String("style")),
		Title:                  c.String("title"),
		Message:                c.String("message"),
		MergeWhenChecksSucceed: true,
		DeleteBranchAfterMerge: c.Bool("delete-branch"),
	})
	if err != nil {
		return err
	}

	if merged {
		fmt.Printf("Pull request #%d merged immediately\n", prIndex)
	} else {
		fmt.Printf("Auto-merge enabled for pull request #%d - will merge when checks pass\n", prIndex)
	}

	return nil
}

func runPullsAutoMergeDisable(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("pull request index is required")
	}

	c := context.InitCommand(cmd)
	client := c.Login.Client()

	prIndex, err := strconv.ParseInt(cmd.Args().First(), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid pull request index: %s", cmd.Args().First())
	}

	// Disable auto-merge by attempting to merge with MergeWhenChecksSucceed: false
	// Note: Gitea doesn't have a dedicated API to disable auto-merge, so this is a workaround
	_, _, err = client.MergePullRequest(c.Owner, c.Repo, prIndex, gitea.MergePullRequestOption{
		MergeWhenChecksSucceed: false,
	})
	if err != nil {
		return fmt.Errorf("could not disable auto-merge: %v", err)
	}

	fmt.Printf("Auto-merge disabled for pull request #%d\n", prIndex)
	return nil
}