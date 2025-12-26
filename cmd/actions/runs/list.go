// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package runs

import (
	stdctx "context"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/print"

	"code.gitea.io/sdk/gitea"
	"github.com/urfave/cli/v3"
)

var runFieldsFlag = flags.FieldsFlag(print.ActionRunFields, []string{
	"id", "title", "status", "event", "branch", "workflow", "started",
})

// CmdRunsList represents a sub command to list workflow runs
var CmdRunsList = cli.Command{
	Name:        "list",
	Aliases:     []string{"ls"},
	Usage:       "List workflow runs",
	Description: "List workflow runs for the repository",
	Action:      RunRunsList,
	Flags: append([]cli.Flag{
		runFieldsFlag,
		&cli.StringFlag{
			Name:    "branch",
			Aliases: []string{"b"},
			Usage:   "Filter by branch",
		},
		&cli.StringFlag{
			Name:    "event",
			Aliases: []string{"e"},
			Usage:   "Filter by event type (push, pull_request, etc.)",
		},
		&cli.StringFlag{
			Name:    "status",
			Aliases: []string{"s"},
			Usage:   "Filter by status (pending, running, success, failure)",
		},
		&flags.PaginationPageFlag,
		&flags.PaginationLimitFlag,
	}, flags.AllDefaultFlags...),
}

// RunRunsList lists workflow runs
func RunRunsList(_ stdctx.Context, cmd *cli.Command) error {
	ctx := context.InitCommand(cmd)
	ctx.Ensure(context.CtxRequirement{RemoteRepo: true})
	client := ctx.Login.Client()

	fields, err := runFieldsFlag.GetValues(cmd)
	if err != nil {
		return err
	}

	opt := gitea.ListRepoActionRunsOptions{
		ListOptions: flags.GetListOptions(),
		Branch:      cmd.String("branch"),
		Event:       cmd.String("event"),
		Status:      cmd.String("status"),
	}

	// Try /actions/tasks endpoint (Gitea 1.24.x and earlier)
	tasks, _, err := client.ListRepoActionTasks(ctx.Owner, ctx.Repo, opt)
	if err != nil {
		return err
	}

	print.ActionTasksList(tasks.WorkflowRuns, ctx.Output, fields)
	return nil
}
