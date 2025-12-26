// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package runs

import (
	stdctx "context"
	"fmt"
	"strconv"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/print"

	"code.gitea.io/sdk/gitea"
	"github.com/urfave/cli/v3"
)

// CmdRunsView represents a sub command to view a workflow run
var CmdRunsView = cli.Command{
	Name:        "view",
	Usage:       "View a workflow run",
	Description: "View details of a specific workflow run",
	Action:      RunRunsView,
	ArgsUsage:   "<run-id>",
	Flags:       flags.AllDefaultFlags,
}

// RunRunsView views a workflow run
func RunRunsView(_ stdctx.Context, cmd *cli.Command) error {
	ctx := context.InitCommand(cmd)
	ctx.Ensure(context.CtxRequirement{RemoteRepo: true})
	client := ctx.Login.Client()

	if cmd.NArg() < 1 {
		return fmt.Errorf("run ID required")
	}

	runID, err := strconv.ParseInt(cmd.Args().First(), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid run ID: %v", err)
	}

	// For Gitea 1.24.x, we need to list tasks and find the one with matching ID
	// since there's no direct get endpoint for tasks
	tasks, _, err := client.ListRepoActionTasks(ctx.Owner, ctx.Repo, gitea.ListRepoActionRunsOptions{
		ListOptions: gitea.ListOptions{Page: -1}, // Get all
	})
	if err != nil {
		return err
	}

	for _, task := range tasks.WorkflowRuns {
		if task.ID == runID {
			print.ActionTaskDetails(task)
			return nil
		}
	}

	return fmt.Errorf("run #%d not found", runID)
}
