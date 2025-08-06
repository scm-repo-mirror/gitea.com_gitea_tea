// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package cmd

import (
	stdctx "context"

	"code.gitea.io/tea/cmd/teams"

	"github.com/urfave/cli/v3"
)

// CmdTeams represents the teams command for managing organization teams
var CmdTeams = cli.Command{
	Name:        "teams",
	Aliases:     []string{"team"},
	Category:    catEntities,
	Usage:       "Manage organization teams",
	Description: "Manage organization teams including members and repository access",
	Action:      runTeamsDefault,
	Commands: []*cli.Command{
		&teams.CmdTeamsList,
		&teams.CmdTeamsCreate,
		&teams.CmdTeamsDelete,
		&teams.CmdTeamsEdit,
		&teams.CmdTeamsMembers,
		&teams.CmdTeamsRepos,
	},
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:  "org",
			Usage: "organization to operate on",
		},
		&cli.StringFlag{
			Name:  "login",
			Usage: "gitea login instance to use",
		},
		&cli.StringFlag{
			Name:    "output",
			Aliases: []string{"o"},
			Usage:   "output format [table, csv, simple, tsv, yaml, json]",
		},
	},
}

func runTeamsDefault(ctx stdctx.Context, cmd *cli.Command) error {
	// Default to listing teams
	return teams.RunTeamsList(ctx, cmd)
}
