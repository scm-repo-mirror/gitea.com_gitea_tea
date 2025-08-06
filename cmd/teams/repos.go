// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package teams

import (
	stdctx "context"
	"fmt"
	"strconv"
	"strings"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/print"

	"code.gitea.io/sdk/gitea"
	"github.com/urfave/cli/v3"
)

// CmdTeamsRepos represents a sub command to manage team repository access
var CmdTeamsRepos = cli.Command{
	Name:        "repos",
	Aliases:     []string{"repo", "repositories"},
	Usage:       "Manage team repository access",
	Description: "List, add, or remove repository access for teams",
	Commands: []*cli.Command{
		&CmdTeamsReposList,
		&CmdTeamsReposAdd,
		&CmdTeamsReposRemove,
	},
	Action: func(ctx stdctx.Context, cmd *cli.Command) error {
		return cli.ShowCommandHelp(ctx, cmd, "repos")
	},
}

// CmdTeamsReposList represents a sub command to list team repositories
var CmdTeamsReposList = cli.Command{
	Name:        "list",
	Aliases:     []string{"ls"},
	Usage:       "List team repositories",
	Description: "List all repositories accessible by a team",
	ArgsUsage:   "<team-id>",
	Action:      runTeamsReposList,
	Flags:       flags.AllDefaultFlags,
}

// CmdTeamsReposAdd represents a sub command to add repository access
var CmdTeamsReposAdd = cli.Command{
	Name:        "add",
	Usage:       "Add repository access to a team",
	Description: "Grant a team access to a repository",
	ArgsUsage:   "<team-id> <owner/repo>",
	Action:      runTeamsReposAdd,
	Flags:       flags.AllDefaultFlags,
}

// CmdTeamsReposRemove represents a sub command to remove repository access
var CmdTeamsReposRemove = cli.Command{
	Name:        "remove",
	Aliases:     []string{"rm"},
	Usage:       "Remove repository access from a team",
	Description: "Revoke a team's access to a repository",
	ArgsUsage:   "<team-id> <owner/repo>",
	Action:      runTeamsReposRemove,
	Flags: append([]cli.Flag{
		&cli.BoolFlag{
			Name:    "confirm",
			Aliases: []string{"y"},
			Usage:   "confirm removal without prompting",
		},
	}, flags.AllDefaultFlags...),
}

func runTeamsReposList(ctx stdctx.Context, cmd *cli.Command) error {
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

	repos, _, err := client.ListTeamRepositories(teamID, gitea.ListTeamRepositoriesOptions{
		ListOptions: c.GetListOptions(),
	})
	if err != nil {
		return err
	}

	print.TeamRepositoriesList(repos, c.Output, team.Name)
	return nil
}

func runTeamsReposAdd(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() < 2 {
		return fmt.Errorf("team ID and repository (owner/repo) are required")
	}

	c := context.InitCommand(cmd)
	client := c.Login.Client()

	teamIDStr := cmd.Args().First()
	teamID, err := strconv.ParseInt(teamIDStr, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid team ID: %s", teamIDStr)
	}

	repoSlug := cmd.Args().Get(1)
	owner, repo, err := parseRepoSlug(repoSlug)
	if err != nil {
		return err
	}

	// Get team info for display
	team, _, err := client.GetTeam(teamID)
	if err != nil {
		return err
	}

	_, err = client.AddTeamRepository(teamID, owner, repo)
	if err != nil {
		return err
	}

	fmt.Printf("Repository '%s' access granted to team '%s' (ID: %d) successfully\n", repoSlug, team.Name, team.ID)
	return nil
}

func runTeamsReposRemove(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() < 2 {
		return fmt.Errorf("team ID and repository (owner/repo) are required")
	}

	c := context.InitCommand(cmd)
	client := c.Login.Client()

	teamIDStr := cmd.Args().First()
	teamID, err := strconv.ParseInt(teamIDStr, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid team ID: %s", teamIDStr)
	}

	repoSlug := cmd.Args().Get(1)
	owner, repo, err := parseRepoSlug(repoSlug)
	if err != nil {
		return err
	}

	// Get team info for display
	team, _, err := client.GetTeam(teamID)
	if err != nil {
		return err
	}

	if !cmd.Bool("confirm") {
		fmt.Printf("Are you sure you want to remove repository '%s' access from team '%s' (ID: %d)? [y/N] ", repoSlug, team.Name, team.ID)
		var response string
		fmt.Scanln(&response)
		if response != "y" && response != "Y" && response != "yes" {
			fmt.Println("Removal cancelled.")
			return nil
		}
	}

	_, err = client.RemoveTeamRepository(teamID, owner, repo)
	if err != nil {
		return err
	}

	fmt.Printf("Repository '%s' access removed from team '%s' (ID: %d) successfully\n", repoSlug, team.Name, team.ID)
	return nil
}

func parseRepoSlug(slug string) (owner, repo string, err error) {
	parts := strings.Split(slug, "/")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid repository format. Expected: owner/repo")
	}
	return parts[0], parts[1], nil
}
