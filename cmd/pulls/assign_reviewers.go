// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	stdctx "context"
	"fmt"
	"strconv"
	"strings"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/task"
	"github.com/urfave/cli/v3"
)

// CmdPullsAssignReviewers assigns reviewers to a pull request
var CmdPullsAssignReviewers = cli.Command{
	Name:        "assign-reviewers",
	Aliases:     []string{"reviewers"},
	Usage:       "Assign reviewers to a pull request",
	Description: "Assign reviewers to an existing pull request using manual assignment or CODEOWNERS",
	ArgsUsage:   "<pull-index>",
	Action:      runPullsAssignReviewers,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "reviewers",
			Usage: "Comma-separated list of usernames to request reviews from",
		},
		&cli.StringFlag{
			Name:  "team-reviewers",
			Usage: "Comma-separated list of team slugs to request reviews from",
		},
		&cli.BoolFlag{
			Name:  "auto",
			Usage: "Automatically assign reviewers based on CODEOWNERS",
		},
		&cli.IntFlag{
			Name:  "required",
			Usage: "Minimum number of reviewers required",
			Value: 1,
		},
	}, flags.AllDefaultFlags...),
}

func runPullsAssignReviewers(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("pull request index is required")
	}

	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})

	prIndex, err := strconv.ParseInt(cmd.Args().First(), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid pull request index: %s", cmd.Args().First())
	}

	// Parse reviewers
	var reviewers []string
	if reviewerStr := c.String("reviewers"); reviewerStr != "" {
		reviewers = strings.Split(reviewerStr, ",")
		for i, r := range reviewers {
			reviewers[i] = strings.TrimSpace(r)
		}
	}

	// Parse team reviewers
	var teamReviewers []string
	if teamReviewerStr := c.String("team-reviewers"); teamReviewerStr != "" {
		teamReviewers = strings.Split(teamReviewerStr, ",")
		for i, tr := range teamReviewers {
			teamReviewers[i] = strings.TrimSpace(tr)
		}
	}

	// Configure assignment
	config := task.GetDefaultReviewAssignmentConfig()
	config.DefaultReviewers = reviewers
	config.TeamReviewers = teamReviewers
	config.UseCodeOwners = c.Bool("auto")
	config.RequiredReviewers = c.Int("required")

	// Assign reviewers
	err = task.AssignReviewers(c, prIndex, config)
	if err != nil {
		return err
	}

	return nil
}