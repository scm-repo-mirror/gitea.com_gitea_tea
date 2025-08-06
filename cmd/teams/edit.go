// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package teams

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

// CmdTeamsEdit represents a sub command to edit teams
var CmdTeamsEdit = cli.Command{
	Name:        "edit",
	Aliases:     []string{"update"},
	Usage:       "Edit a team",
	Description: "Edit an existing team's settings",
	ArgsUsage:   "<team-id>",
	Action:      runTeamsEdit,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "name",
			Usage: "new team name",
		},
		&cli.StringFlag{
			Name:  "description",
			Usage: "new team description",
		},
		&cli.StringFlag{
			Name:  "permission",
			Usage: "team permission level: read, write, admin",
		},
		&cli.BoolFlag{
			Name:  "can-create-repo",
			Usage: "allow team members to create repositories",
		},
		&cli.BoolFlag{
			Name:  "no-create-repo",
			Usage: "disallow team members to create repositories",
		},
		&cli.BoolFlag{
			Name:  "all-repos",
			Usage: "grant access to all organization repositories",
		},
		&cli.BoolFlag{
			Name:  "no-all-repos",
			Usage: "remove access to all organization repositories",
		},
		&cli.StringSliceFlag{
			Name:  "units",
			Usage: "repository units the team can access (code, issues, pulls, wiki, releases, projects, packages, actions)",
		},
	}, flags.AllDefaultFlags...),
}

func runTeamsEdit(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("team ID is required")
	}

	c := context.InitCommand(cmd)
	client := c.Login.Client()

	teamIDStr := cmd.Args().First()
	teamID, err := strconv.ParseInt(teamIDStr, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid team ID: %s", teamIDStr)
	}

	// Get current team info
	team, _, err := client.GetTeam(teamID)
	if err != nil {
		return err
	}

	opt := gitea.EditTeamOption{
		Name: team.Name, // Default to current name
	}

	// Update fields if provided
	if name := cmd.String("name"); name != "" {
		opt.Name = name
	}

	if cmd.IsSet("description") {
		desc := cmd.String("description")
		opt.Description = &desc
	}

	if permission := cmd.String("permission"); permission != "" {
		accessMode, err := parseAccessMode(permission)
		if err != nil {
			return err
		}
		opt.Permission = accessMode
	} else {
		opt.Permission = team.Permission
	}

	// Handle boolean flags
	if cmd.Bool("can-create-repo") {
		canCreate := true
		opt.CanCreateOrgRepo = &canCreate
	} else if cmd.Bool("no-create-repo") {
		canCreate := false
		opt.CanCreateOrgRepo = &canCreate
	}

	if cmd.Bool("all-repos") {
		allRepos := true
		opt.IncludesAllRepositories = &allRepos
	} else if cmd.Bool("no-all-repos") {
		allRepos := false
		opt.IncludesAllRepositories = &allRepos
	}

	// Handle units
	if cmd.IsSet("units") {
		opt.Units = parseRepoUnits(cmd.StringSlice("units"))
	} else {
		opt.Units = team.Units
	}

	_, err = client.EditTeam(teamID, opt)
	if err != nil {
		return err
	}

	// Get updated team info
	updatedTeam, _, err := client.GetTeam(teamID)
	if err != nil {
		return err
	}

	fmt.Printf("Team '%s' (ID: %d) updated successfully\n", updatedTeam.Name, updatedTeam.ID)
	print.TeamDetails(updatedTeam, c.Output)
	return nil
}
