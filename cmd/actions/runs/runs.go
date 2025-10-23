// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package runs

import (
	stdctx "context"

	"github.com/urfave/cli/v3"
)

// CmdActionsRuns represents the actions runs command
var CmdActionsRuns = cli.Command{
	Name:        "runs",
	Aliases:     []string{"run"},
	Usage:       "Manage action workflow runs",
	Description: "List, view, and manage action workflow runs for repositories",
	Commands: []*cli.Command{
		&CmdRunsList,
		&CmdRunsLogs,
		&CmdRunsShow,
	},
}

// CmdRunsList represents the runs list command
var CmdRunsList = cli.Command{
	Name:        "list",
	Aliases:     []string{"ls"},
	Usage:       "List action workflow runs",
	Description: "List recent action workflow runs for the repository",
	ArgsUsage:   "[branch]",
	Action:      runRunsList,
	Flags: []cli.Flag{
		&cli.IntFlag{
			Name:    "limit",
			Aliases: []string{"l"},
			Usage:   "specify limit of items per page",
			Value:   10,
		},
		&cli.StringFlag{
			Name:  "status",
			Usage: "filter by status: success, failure, cancelled, pending",
		},
		&cli.StringFlag{
			Name:  "branch",
			Usage: "filter by branch name",
		},
		&cli.StringFlag{
			Name:    "output",
			Aliases: []string{"o"},
			Usage:   "output format [table, csv, simple, tsv, yaml, json]",
			Value:   "table",
		},
	},
}

// CmdRunsLogs represents the runs logs command
var CmdRunsLogs = cli.Command{
	Name:        "logs",
	Usage:       "Show logs for an action run",
	Description: "Display logs for a specific action workflow run",
	ArgsUsage:   "<run-id>",
	Action:      runRunsLogs,
	Flags: []cli.Flag{
		&cli.BoolFlag{
			Name:  "follow",
			Aliases: []string{"f"},
			Usage: "follow log output",
		},
		&cli.StringFlag{
			Name:  "job",
			Usage: "show logs for specific job",
		},
	},
}

// CmdRunsShow represents the runs show command
var CmdRunsShow = cli.Command{
	Name:        "show",
	Usage:       "Show details of an action run",
	Description: "Display detailed information about a specific action workflow run",
	ArgsUsage:   "<run-id>",
	Action:      runRunsShow,
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:    "output",
			Aliases: []string{"o"},
			Usage:   "output format [table, csv, simple, tsv, yaml, json]",
			Value:   "table",
		},
	},
}

func runRunsList(ctx stdctx.Context, cmd *cli.Command) error {
	return listActionRuns(cmd)
}

func runRunsLogs(ctx stdctx.Context, cmd *cli.Command) error {
	return showActionRunLogs(cmd)
}

func runRunsShow(ctx stdctx.Context, cmd *cli.Command) error {
	return showActionRun(cmd)
}