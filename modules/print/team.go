// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package print

import (
	"fmt"
	"strconv"

	"code.gitea.io/sdk/gitea"
)

// TeamsList prints a list of teams
func TeamsList(teams []*gitea.Team, output, orgName string) {
	t := table{
		headers: []string{
			"ID",
			"Name",
			"Description",
			"Permission",
			"Members",
			"Can Create Repo",
			"All Repos",
		},
	}

	for _, team := range teams {
		canCreateRepo := "No"
		if team.CanCreateOrgRepo {
			canCreateRepo = "Yes"
		}

		allRepos := "No"
		if team.IncludesAllRepositories {
			allRepos = "Yes"
		}

		t.addRow(
			strconv.FormatInt(team.ID, 10),
			team.Name,
			team.Description,
			string(team.Permission),
			"-", // Member count not available in list API
			canCreateRepo,
			allRepos,
		)
	}

	if len(teams) == 0 {
		fmt.Printf("No teams found in organization '%s'\n", orgName)
		return
	}

	fmt.Printf("Teams in organization '%s':\n", orgName)
	t.sort(0, true) // Sort by ID
	t.print(output)
}

// TeamDetails prints detailed information about a team
func TeamDetails(team *gitea.Team, output string) {
	fmt.Printf("Team Details:\n")
	fmt.Printf("  ID: %d\n", team.ID)
	fmt.Printf("  Name: %s\n", team.Name)
	fmt.Printf("  Description: %s\n", team.Description)
	fmt.Printf("  Permission: %s\n", team.Permission)
	fmt.Printf("  Can Create Org Repo: %t\n", team.CanCreateOrgRepo)
	fmt.Printf("  Includes All Repositories: %t\n", team.IncludesAllRepositories)

	if len(team.Units) > 0 {
		fmt.Printf("  Repository Units:\n")
		for _, unit := range team.Units {
			fmt.Printf("    - %s\n", unit)
		}
	}

	if team.Organization != nil {
		fmt.Printf("  Organization: %s\n", team.Organization.UserName)
	}
}

// TeamMembersList prints a list of team members
func TeamMembersList(members []*gitea.User, output, teamName string) {
	t := table{
		headers: []string{
			"ID",
			"Username",
			"Full Name",
			"Email",
		},
	}

	for _, member := range members {
		t.addRow(
			strconv.FormatInt(member.ID, 10),
			member.UserName,
			member.FullName,
			member.Email,
		)
	}

	if len(members) == 0 {
		fmt.Printf("No members found in team '%s'\n", teamName)
		return
	}

	fmt.Printf("Members of team '%s':\n", teamName)
	t.sort(1, true) // Sort by username
	t.print(output)
}

// TeamRepositoriesList prints a list of team repositories
func TeamRepositoriesList(repos []*gitea.Repository, output, teamName string) {
	t := table{
		headers: []string{
			"ID",
			"Name",
			"Full Name",
			"Private",
			"Fork",
			"Size",
			"Updated",
		},
	}

	for _, repo := range repos {
		private := "No"
		if repo.Private {
			private = "Yes"
		}

		fork := "No"
		if repo.Fork {
			fork = "Yes"
		}

		t.addRow(
			strconv.FormatInt(repo.ID, 10),
			repo.Name,
			repo.FullName,
			private,
			fork,
			formatSize(int64(repo.Size)), // Size is already in KB
			FormatTime(repo.Updated, output != ""),
		)
	}

	if len(repos) == 0 {
		fmt.Printf("No repositories found for team '%s'\n", teamName)
		return
	}

	fmt.Printf("Repositories accessible by team '%s':\n", teamName)
	t.sort(2, true) // Sort by full name
	t.print(output)
}

// Use the existing formatSize function from formatters.go
