// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package teams

import (
	stdctx "context"
	"fmt"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/print"

	"code.gitea.io/sdk/gitea"
	"github.com/urfave/cli/v3"
)

// CmdTeamsList represents a sub command to list teams
var CmdTeamsList = cli.Command{
	Name:        "list",
	Aliases:     []string{"ls"},
	Usage:       "List teams in an organization",
	Description: "List all teams in the specified organization",
	Action:      RunTeamsList,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "org",
			Usage: "organization to list teams for (required)",
		},
		&cli.StringFlag{
			Name:  "search",
			Usage: "search teams by name",
		},
	}, flags.AllDefaultFlags...),
}

// RunTeamsList lists teams in an organization
func RunTeamsList(ctx stdctx.Context, cmd *cli.Command) error {
	c := context.InitCommand(cmd)
	client := c.Login.Client()

	orgName := cmd.String("org")
	if orgName == "" {
		return fmt.Errorf("organization name is required. Use --org flag")
	}

	var teams []*gitea.Team
	var err error

	if search := cmd.String("search"); search != "" {
		// Use search API
		teams, _, err = client.SearchOrgTeams(orgName, &gitea.SearchTeamsOptions{
			ListOptions:        c.GetListOptions(),
			Query:              search,
			IncludeDescription: true,
		})
	} else {
		// List all teams
		teams, _, err = client.ListOrgTeams(orgName, gitea.ListTeamsOptions{
			ListOptions: c.GetListOptions(),
		})
	}

	if err != nil {
		return err
	}

	print.TeamsList(teams, c.Output, orgName)
	return nil
}
