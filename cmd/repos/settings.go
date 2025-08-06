// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repos

import (
	stdctx "context"
	"fmt"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"

	"code.gitea.io/sdk/gitea"
	"github.com/urfave/cli/v3"
)

// CmdReposSettings represents a sub command of repos to manage repository settings
var CmdReposSettings = cli.Command{
	Name:        "settings",
	Aliases:     []string{"config"},
	Usage:       "Update repository settings",
	Description: "Update repository configuration and settings",
	Action:      runReposSettings,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "name",
			Usage: "repository name",
		},
		&cli.StringFlag{
			Name:  "description",
			Usage: "repository description",
		},
		&cli.StringFlag{
			Name:  "website",
			Usage: "repository website URL",
		},
		&cli.BoolFlag{
			Name:  "private",
			Usage: "make repository private",
		},
		&cli.BoolFlag{
			Name:  "public",
			Usage: "make repository public",
		},
		&cli.BoolFlag{
			Name:  "template",
			Usage: "make repository a template",
		},
		&cli.BoolFlag{
			Name:  "enable-issues",
			Usage: "enable issues",
		},
		&cli.BoolFlag{
			Name:  "disable-issues",
			Usage: "disable issues",
		},
		&cli.BoolFlag{
			Name:  "enable-wiki",
			Usage: "enable wiki",
		},
		&cli.BoolFlag{
			Name:  "disable-wiki",
			Usage: "disable wiki",
		},
		&cli.BoolFlag{
			Name:  "enable-pull-requests",
			Usage: "enable pull requests",
		},
		&cli.BoolFlag{
			Name:  "disable-pull-requests",
			Usage: "disable pull requests",
		},
		&cli.BoolFlag{
			Name:  "enable-projects",
			Usage: "enable projects",
		},
		&cli.BoolFlag{
			Name:  "disable-projects",
			Usage: "disable projects",
		},
		&cli.BoolFlag{
			Name:  "enable-releases",
			Usage: "enable releases",
		},
		&cli.BoolFlag{
			Name:  "disable-releases",
			Usage: "disable releases",
		},
		&cli.BoolFlag{
			Name:  "enable-packages",
			Usage: "enable packages",
		},
		&cli.BoolFlag{
			Name:  "disable-packages",
			Usage: "disable packages",
		},
		&cli.BoolFlag{
			Name:  "enable-actions",
			Usage: "enable actions",
		},
		&cli.BoolFlag{
			Name:  "disable-actions",
			Usage: "disable actions",
		},
		&cli.StringFlag{
			Name:  "default-branch",
			Usage: "default branch name",
		},
		&cli.StringFlag{
			Name:  "default-merge-style",
			Usage: "default merge style (merge, rebase, rebase-merge, squash)",
		},
		&cli.BoolFlag{
			Name:  "allow-merge",
			Usage: "allow merge commits",
		},
		&cli.BoolFlag{
			Name:  "disallow-merge",
			Usage: "disallow merge commits",
		},
		&cli.BoolFlag{
			Name:  "allow-rebase",
			Usage: "allow rebase merging",
		},
		&cli.BoolFlag{
			Name:  "disallow-rebase",
			Usage: "disallow rebase merging",
		},
		&cli.BoolFlag{
			Name:  "allow-squash",
			Usage: "allow squash merging",
		},
		&cli.BoolFlag{
			Name:  "disallow-squash",
			Usage: "disallow squash merging",
		},
		&cli.BoolFlag{
			Name:  "archive",
			Usage: "archive repository",
		},
		&cli.BoolFlag{
			Name:  "unarchive",
			Usage: "unarchive repository",
		},
	}, flags.AllDefaultFlags...),
}

func runReposSettings(ctx stdctx.Context, cmd *cli.Command) error {
	c := context.InitCommand(cmd)
	client := c.Login.Client()

	opt := gitea.EditRepoOption{}
	hasChanges := false

	if cmd.IsSet("name") {
		name := cmd.String("name")
		opt.Name = &name
		hasChanges = true
	}

	if cmd.IsSet("description") {
		desc := cmd.String("description")
		opt.Description = &desc
		hasChanges = true
	}

	if cmd.IsSet("website") {
		website := cmd.String("website")
		opt.Website = &website
		hasChanges = true
	}

	if cmd.Bool("private") {
		private := true
		opt.Private = &private
		hasChanges = true
	} else if cmd.Bool("public") {
		private := false
		opt.Private = &private
		hasChanges = true
	}

	if cmd.Bool("template") {
		template := true
		opt.Template = &template
		hasChanges = true
	}

	// Feature toggles
	if cmd.Bool("enable-issues") {
		issues := true
		opt.HasIssues = &issues
		hasChanges = true
	} else if cmd.Bool("disable-issues") {
		issues := false
		opt.HasIssues = &issues
		hasChanges = true
	}

	if cmd.Bool("enable-wiki") {
		wiki := true
		opt.HasWiki = &wiki
		hasChanges = true
	} else if cmd.Bool("disable-wiki") {
		wiki := false
		opt.HasWiki = &wiki
		hasChanges = true
	}

	if cmd.Bool("enable-pull-requests") {
		prs := true
		opt.HasPullRequests = &prs
		hasChanges = true
	} else if cmd.Bool("disable-pull-requests") {
		prs := false
		opt.HasPullRequests = &prs
		hasChanges = true
	}

	if cmd.Bool("enable-projects") {
		projects := true
		opt.HasProjects = &projects
		hasChanges = true
	} else if cmd.Bool("disable-projects") {
		projects := false
		opt.HasProjects = &projects
		hasChanges = true
	}

	if cmd.Bool("enable-releases") {
		releases := true
		opt.HasReleases = &releases
		hasChanges = true
	} else if cmd.Bool("disable-releases") {
		releases := false
		opt.HasReleases = &releases
		hasChanges = true
	}

	if cmd.Bool("enable-packages") {
		packages := true
		opt.HasPackages = &packages
		hasChanges = true
	} else if cmd.Bool("disable-packages") {
		packages := false
		opt.HasPackages = &packages
		hasChanges = true
	}

	if cmd.Bool("enable-actions") {
		actions := true
		opt.HasActions = &actions
		hasChanges = true
	} else if cmd.Bool("disable-actions") {
		actions := false
		opt.HasActions = &actions
		hasChanges = true
	}

	if cmd.IsSet("default-branch") {
		branch := cmd.String("default-branch")
		opt.DefaultBranch = &branch
		hasChanges = true
	}

	if cmd.IsSet("default-merge-style") {
		style := gitea.MergeStyle(cmd.String("default-merge-style"))
		opt.DefaultMergeStyle = &style
		hasChanges = true
	}

	// Merge options
	if cmd.Bool("allow-merge") {
		merge := true
		opt.AllowMerge = &merge
		hasChanges = true
	} else if cmd.Bool("disallow-merge") {
		merge := false
		opt.AllowMerge = &merge
		hasChanges = true
	}

	if cmd.Bool("allow-rebase") {
		rebase := true
		opt.AllowRebase = &rebase
		hasChanges = true
	} else if cmd.Bool("disallow-rebase") {
		rebase := false
		opt.AllowRebase = &rebase
		hasChanges = true
	}

	if cmd.Bool("allow-squash") {
		squash := true
		opt.AllowSquash = &squash
		hasChanges = true
	} else if cmd.Bool("disallow-squash") {
		squash := false
		opt.AllowSquash = &squash
		hasChanges = true
	}

	if cmd.Bool("archive") {
		archived := true
		opt.Archived = &archived
		hasChanges = true
	} else if cmd.Bool("unarchive") {
		archived := false
		opt.Archived = &archived
		hasChanges = true
	}

	if !hasChanges {
		return fmt.Errorf("no settings changes specified")
	}

	repo, _, err := client.EditRepo(c.Owner, c.Repo, opt)
	if err != nil {
		return err
	}

	fmt.Printf("Repository settings updated successfully\n")
	fmt.Printf("Repository: %s/%s\n", repo.Owner.UserName, repo.Name)
	if opt.Description != nil {
		fmt.Printf("Description: %s\n", repo.Description)
	}
	if opt.Private != nil {
		if repo.Private {
			fmt.Printf("Visibility: Private\n")
		} else {
			fmt.Printf("Visibility: Public\n")
		}
	}

	return nil
}
