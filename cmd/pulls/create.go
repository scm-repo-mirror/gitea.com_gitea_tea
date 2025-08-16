// Copyright 2020 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	stdctx "context"
	"strings"

	"code.gitea.io/sdk/gitea"
	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/interact"
	"code.gitea.io/tea/modules/task"
	"github.com/urfave/cli/v3"
)

// CmdPullsCreate creates a pull request
var CmdPullsCreate = cli.Command{
	Name:        "create",
	Aliases:     []string{"c"},
	Usage:       "Create a pull-request",
	Description: "Create a pull-request in the current repo",
	Action:      runPullsCreate,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "head",
			Usage: "Branch name of the PR source (default is current one). To specify a different head repo, use <user>:<branch>",
		},
		&cli.StringFlag{
			Name:    "base",
			Aliases: []string{"b"},
			Usage:   "Branch name of the PR target (default is repos default branch)",
		},
		&cli.BoolFlag{
			Name:    "allow-maintainer-edits",
			Aliases: []string{"edits"},
			Usage:   "Enable maintainers to push to the base branch of created pull",
			Value:   true,
		},
		&cli.BoolFlag{
			Name:    "draft",
			Aliases: []string{"wip"},
			Usage:   "Create pull request as draft (WIP)",
		},
		&cli.BoolFlag{
			Name:    "auto-merge",
			Usage:   "Enable auto-merge when all checks pass",
		},
		&cli.BoolFlag{
			Name:  "no-template",
			Usage: "Skip PR template selection",
		},
		&cli.StringFlag{
			Name:  "template",
			Usage: "Use specific PR template by name",
		},
		&cli.StringFlag{
			Name:  "reviewers",
			Usage: "Comma-separated list of usernames to request reviews from",
		},
		&cli.StringFlag{
			Name:  "team-reviewers",
			Usage: "Comma-separated list of team slugs to request reviews from",
		},
		&cli.BoolFlag{
			Name:  "auto-reviewers",
			Usage: "Automatically assign reviewers based on CODEOWNERS",
		},
	}, flags.IssuePRCreateFlags...),
}

func runPullsCreate(_ stdctx.Context, cmd *cli.Command) error {
	ctx := context.InitCommand(cmd)

	// no args -> interactive mode
	if ctx.NumFlags() == 0 {
		if err := interact.CreatePull(ctx); err != nil && !interact.IsQuitting(err) {
			return err
		}
		return nil
	}

	// else use args to create PR
	opts, err := flags.GetIssuePRCreateFlags(ctx)
	if err != nil {
		return err
	}

	// Parse reviewers
	var reviewers []string
	if reviewerStr := ctx.String("reviewers"); reviewerStr != "" {
		reviewers = strings.Split(reviewerStr, ",")
		for i, r := range reviewers {
			reviewers[i] = strings.TrimSpace(r)
		}
	}

	// Parse team reviewers
	var teamReviewers []string
	if teamReviewerStr := ctx.String("team-reviewers"); teamReviewerStr != "" {
		teamReviewers = strings.Split(teamReviewerStr, ",")
		for i, tr := range teamReviewers {
			teamReviewers[i] = strings.TrimSpace(tr)
		}
	}

	var allowMaintainerEdits *bool
	if ctx.IsSet("allow-maintainer-edits") {
		allowMaintainerEdits = gitea.OptionalBool(ctx.Bool("allow-maintainer-edits"))
	}

	return task.CreatePullWithTemplate(
		ctx,
		ctx.String("base"),
		ctx.String("head"),
		allowMaintainerEdits,
		ctx.Bool("draft"),
		ctx.Bool("auto-merge"),
		ctx.String("template"),
		ctx.Bool("no-template"),
		reviewers,
		teamReviewers,
		ctx.Bool("auto-reviewers"),
		opts,
	)
}
