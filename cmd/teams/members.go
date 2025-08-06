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

// CmdTeamsMembers represents a sub command to manage team members
var CmdTeamsMembers = cli.Command{
	Name:        "members",
	Aliases:     []string{"member"},
	Usage:       "Manage team members",
	Description: "List, add, or remove team members",
	Commands: []*cli.Command{
		&CmdTeamsMembersList,
		&CmdTeamsMembersAdd,
		&CmdTeamsMembersRemove,
	},
	Action: func(ctx stdctx.Context, cmd *cli.Command) error {
		return cli.ShowCommandHelp(ctx, cmd, "members")
	},
}

// CmdTeamsMembersList represents a sub command to list team members
var CmdTeamsMembersList = cli.Command{
	Name:        "list",
	Aliases:     []string{"ls"},
	Usage:       "List team members",
	Description: "List all members of a team",
	ArgsUsage:   "<team-id>",
	Action:      runTeamsMembersList,
	Flags:       flags.AllDefaultFlags,
}

// CmdTeamsMembersAdd represents a sub command to add team members
var CmdTeamsMembersAdd = cli.Command{
	Name:        "add",
	Usage:       "Add a member to a team",
	Description: "Add a user to a team",
	ArgsUsage:   "<team-id> <username>",
	Action:      runTeamsMembersAdd,
	Flags:       flags.AllDefaultFlags,
}

// CmdTeamsMembersRemove represents a sub command to remove team members
var CmdTeamsMembersRemove = cli.Command{
	Name:        "remove",
	Aliases:     []string{"rm"},
	Usage:       "Remove a member from a team",
	Description: "Remove a user from a team",
	ArgsUsage:   "<team-id> <username>",
	Action:      runTeamsMembersRemove,
	Flags: append([]cli.Flag{
		&cli.BoolFlag{
			Name:    "confirm",
			Aliases: []string{"y"},
			Usage:   "confirm removal without prompting",
		},
	}, flags.AllDefaultFlags...),
}

func runTeamsMembersList(ctx stdctx.Context, cmd *cli.Command) error {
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

	// Get team info for display
	team, _, err := client.GetTeam(teamID)
	if err != nil {
		return err
	}

	members, _, err := client.ListTeamMembers(teamID, gitea.ListTeamMembersOptions{
		ListOptions: c.GetListOptions(),
	})
	if err != nil {
		return err
	}

	print.TeamMembersList(members, c.Output, team.Name)
	return nil
}

func runTeamsMembersAdd(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() < 2 {
		return fmt.Errorf("team ID and username are required")
	}

	c := context.InitCommand(cmd)
	client := c.Login.Client()

	teamIDStr := cmd.Args().First()
	teamID, err := strconv.ParseInt(teamIDStr, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid team ID: %s", teamIDStr)
	}

	username := cmd.Args().Get(1)

	// Get team info for display
	team, _, err := client.GetTeam(teamID)
	if err != nil {
		return err
	}

	_, err = client.AddTeamMember(teamID, username)
	if err != nil {
		return err
	}

	fmt.Printf("User '%s' added to team '%s' (ID: %d) successfully\n", username, team.Name, team.ID)
	return nil
}

func runTeamsMembersRemove(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() < 2 {
		return fmt.Errorf("team ID and username are required")
	}

	c := context.InitCommand(cmd)
	client := c.Login.Client()

	teamIDStr := cmd.Args().First()
	teamID, err := strconv.ParseInt(teamIDStr, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid team ID: %s", teamIDStr)
	}

	username := cmd.Args().Get(1)

	// Get team info for display
	team, _, err := client.GetTeam(teamID)
	if err != nil {
		return err
	}

	if !cmd.Bool("confirm") {
		fmt.Printf("Are you sure you want to remove user '%s' from team '%s' (ID: %d)? [y/N] ", username, team.Name, team.ID)
		var response string
		fmt.Scanln(&response)
		if response != "y" && response != "Y" && response != "yes" {
			fmt.Println("Removal cancelled.")
			return nil
		}
	}

	_, err = client.RemoveTeamMember(teamID, username)
	if err != nil {
		return err
	}

	fmt.Printf("User '%s' removed from team '%s' (ID: %d) successfully\n", username, team.Name, team.ID)
	return nil
}
