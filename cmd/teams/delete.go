// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package teams

import (
	stdctx "context"
	"fmt"
	"strconv"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"

	"github.com/urfave/cli/v3"
)

// CmdTeamsDelete represents a sub command to delete teams
var CmdTeamsDelete = cli.Command{
	Name:        "delete",
	Aliases:     []string{"remove", "rm"},
	Usage:       "Delete a team",
	Description: "Delete a team by ID",
	ArgsUsage:   "<team-id>",
	Action:      runTeamsDelete,
	Flags: append([]cli.Flag{
		&cli.BoolFlag{
			Name:    "confirm",
			Aliases: []string{"y"},
			Usage:   "confirm deletion without prompting",
		},
	}, flags.AllDefaultFlags...),
}

func runTeamsDelete(ctx stdctx.Context, cmd *cli.Command) error {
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

	// Get team info for confirmation
	team, _, err := client.GetTeam(teamID)
	if err != nil {
		return err
	}

	if !cmd.Bool("confirm") {
		fmt.Printf("Are you sure you want to delete team '%s' (ID: %d)? [y/N] ", team.Name, team.ID)
		var response string
		fmt.Scanln(&response)
		if response != "y" && response != "Y" && response != "yes" {
			fmt.Println("Deletion cancelled.")
			return nil
		}
	}

	_, err = client.DeleteTeam(teamID)
	if err != nil {
		return err
	}

	fmt.Printf("Team '%s' (ID: %d) deleted successfully\n", team.Name, team.ID)
	return nil
}
