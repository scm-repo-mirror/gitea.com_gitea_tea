// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	stdctx "context"
	"fmt"
	"strconv"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/task"

	"code.gitea.io/sdk/gitea"
	"github.com/urfave/cli/v3"
)

// CmdPullsMarkDraft marks a pull request as draft (WIP)
var CmdPullsMarkDraft = cli.Command{
	Name:        "draft",
	Aliases:     []string{"wip"},
	Usage:       "Mark a pull request as draft (WIP)",
	Description: "Mark a pull request as work in progress by adding WIP prefix to title",
	ArgsUsage:   "<pull-index>",
	Action:      runPullsMarkDraft,
	Flags:       flags.AllDefaultFlags,
}

// CmdPullsMarkReady marks a draft pull request as ready for review
var CmdPullsMarkReady = cli.Command{
	Name:        "ready",
	Usage:       "Mark a draft pull request as ready for review",
	Description: "Mark a work in progress pull request as ready by removing WIP prefix from title",
	ArgsUsage:   "<pull-index>",
	Action:      runPullsMarkReady,
	Flags:       flags.AllDefaultFlags,
}

func runPullsMarkDraft(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("pull request index is required")
	}

	c := context.InitCommand(cmd)
	client := c.Login.Client()

	prIndex, err := strconv.ParseInt(cmd.Args().First(), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid pull request index: %s", cmd.Args().First())
	}

	// Get current PR
	pr, _, err := client.GetPullRequest(c.Owner, c.Repo, prIndex)
	if err != nil {
		return err
	}

	// Check if already WIP
	if task.IsWIPTitle(pr.Title) {
		fmt.Printf("Pull request #%d is already marked as draft/WIP\n", prIndex)
		return nil
	}

	// Mark as draft
	newTitle := task.AddWIPPrefix(pr.Title)
	_, _, err = client.EditPullRequest(c.Owner, c.Repo, prIndex, gitea.EditPullRequestOption{
		Title: newTitle,
	})
	if err != nil {
		return err
	}

	fmt.Printf("Pull request #%d marked as draft (WIP)\n", prIndex)
	fmt.Printf("Title updated: %s\n", newTitle)
	return nil
}

func runPullsMarkReady(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("pull request index is required")
	}

	c := context.InitCommand(cmd)
	client := c.Login.Client()

	prIndex, err := strconv.ParseInt(cmd.Args().First(), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid pull request index: %s", cmd.Args().First())
	}

	// Get current PR
	pr, _, err := client.GetPullRequest(c.Owner, c.Repo, prIndex)
	if err != nil {
		return err
	}

	// Check if not WIP
	if !task.IsWIPTitle(pr.Title) {
		fmt.Printf("Pull request #%d is already ready for review\n", prIndex)
		return nil
	}

	// Mark as ready
	newTitle := task.RemoveWIPPrefix(pr.Title)
	_, _, err = client.EditPullRequest(c.Owner, c.Repo, prIndex, gitea.EditPullRequestOption{
		Title: newTitle,
	})
	if err != nil {
		return err
	}

	fmt.Printf("Pull request #%d marked as ready for review\n", prIndex)
	fmt.Printf("Title updated: %s\n", newTitle)
	return nil
}