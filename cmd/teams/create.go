// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package teams

import (
	stdctx "context"
	"fmt"
	"strings"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/print"

	"code.gitea.io/sdk/gitea"
	"github.com/urfave/cli/v3"
)

// CmdTeamsCreate represents a sub command to create teams
var CmdTeamsCreate = cli.Command{
	Name:        "create",
	Aliases:     []string{"add"},
	Usage:       "Create a new team",
	Description: "Create a new team in the specified organization",
	ArgsUsage:   "<team-name>",
	Action:      runTeamsCreate,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:     "org",
			Usage:    "organization to create team in (required)",
			Required: true,
		},
		&cli.StringFlag{
			Name:  "description",
			Usage: "team description",
		},
		&cli.StringFlag{
			Name:  "permission",
			Value: "read",
			Usage: "team permission level: read, write, admin",
		},
		&cli.BoolFlag{
			Name:  "can-create-repo",
			Usage: "allow team members to create repositories",
		},
		&cli.BoolFlag{
			Name:  "all-repos",
			Usage: "grant access to all organization repositories",
		},
		&cli.StringSliceFlag{
			Name:  "units",
			Usage: "repository units the team can access (code, issues, pulls, wiki, releases, projects, packages, actions)",
		},
	}, flags.AllDefaultFlags...),
}

func runTeamsCreate(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("team name is required")
	}

	c := context.InitCommand(cmd)
	client := c.Login.Client()

	teamName := cmd.Args().First()
	orgName := cmd.String("org")

	// Parse permission
	permission, err := parseAccessMode(cmd.String("permission"))
	if err != nil {
		return err
	}

	// Parse units
	units := parseRepoUnits(cmd.StringSlice("units"))

	opt := gitea.CreateTeamOption{
		Name:                    teamName,
		Description:             cmd.String("description"),
		Permission:              permission,
		CanCreateOrgRepo:        cmd.Bool("can-create-repo"),
		IncludesAllRepositories: cmd.Bool("all-repos"),
		Units:                   units,
	}

	team, _, err := client.CreateTeam(orgName, opt)
	if err != nil {
		return err
	}

	fmt.Printf("Team '%s' created successfully in organization '%s'\n", team.Name, orgName)
	print.TeamDetails(team, c.Output)
	return nil
}

func parseAccessMode(permission string) (gitea.AccessMode, error) {
	switch strings.ToLower(permission) {
	case "read":
		return gitea.AccessModeRead, nil
	case "write":
		return gitea.AccessModeWrite, nil
	case "admin":
		return gitea.AccessModeAdmin, nil
	default:
		return "", fmt.Errorf("invalid permission: %s. Valid values: read, write, admin", permission)
	}
}

func parseRepoUnits(units []string) []gitea.RepoUnitType {
	if len(units) == 0 {
		// Default units
		return []gitea.RepoUnitType{
			gitea.RepoUnitCode,
			gitea.RepoUnitIssues,
			gitea.RepoUnitPulls,
			gitea.RepoUnitReleases,
		}
	}

	result := make([]gitea.RepoUnitType, 0, len(units))
	for _, unit := range units {
		switch strings.ToLower(unit) {
		case "code":
			result = append(result, gitea.RepoUnitCode)
		case "issues":
			result = append(result, gitea.RepoUnitIssues)
		case "pulls":
			result = append(result, gitea.RepoUnitPulls)
		case "wiki":
			result = append(result, gitea.RepoUnitWiki)
		case "releases":
			result = append(result, gitea.RepoUnitReleases)
		case "projects":
			result = append(result, gitea.RepoUnitProjects)
		case "packages":
			result = append(result, gitea.RepoUnitPackages)
		case "actions":
			result = append(result, gitea.RepoUnitActions)
		}
	}
	return result
}
