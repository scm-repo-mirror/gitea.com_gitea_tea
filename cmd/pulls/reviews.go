// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	stdctx "context"
	"fmt"

	"code.gitea.io/sdk/gitea"
	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/print"
	"code.gitea.io/tea/modules/utils"

	"github.com/urfave/cli/v3"
)

var reviewsFieldsFlag = flags.FieldsFlag(print.PullReviewFields, []string{
	"id", "reviewer", "state", "body", "comments", "submitted",
})

// CmdPullsReviews lists reviews on a pull request
var CmdPullsReviews = cli.Command{
	Name:        "reviews",
	Aliases:     []string{"rv"},
	Usage:       "List reviews on a pull request",
	Description: "List reviews on a pull request. Pass a review ID as second argument to show its inline code comments.",
	ArgsUsage:   "<pull index> [<review id>]",
	Action:      runPullsReviews,
	Flags: append([]cli.Flag{
		reviewsFieldsFlag,
		&cli.BoolFlag{
			Name:    "comments",
			Aliases: []string{"C"},
			Usage:   "Show inline code comments for each review",
		},
	}, flags.AllDefaultFlags...),
}

func runPullsReviews(_ stdctx.Context, cmd *cli.Command) error {
	ctx := context.InitCommand(cmd)
	ctx.Ensure(context.CtxRequirement{RemoteRepo: true})

	if ctx.Args().Len() == 0 {
		return fmt.Errorf("must specify a pull request index")
	}

	prIdx, err := utils.ArgToIndex(ctx.Args().First())
	if err != nil {
		return err
	}

	client := ctx.Login.Client()

	// show a single review with its code comments
	if ctx.Args().Len() >= 2 {
		reviewID, err := utils.ArgToIndex(ctx.Args().Get(1))
		if err != nil {
			return err
		}
		review, _, err := client.GetPullReview(ctx.Owner, ctx.Repo, prIdx, reviewID)
		if err != nil {
			return err
		}
		codeComments, _, err := client.ListPullReviewComments(ctx.Owner, ctx.Repo, prIdx, reviewID)
		if err != nil {
			return err
		}
		print.PullReviewDetails(review, codeComments)
		return nil
	}

	// list all reviews
	reviews, _, err := client.ListPullReviews(ctx.Owner, ctx.Repo, prIdx, gitea.ListPullReviewsOptions{
		ListOptions: flags.GetListOptions(),
	})
	if err != nil {
		return err
	}

	fields, err := reviewsFieldsFlag.GetValues(cmd)
	if err != nil {
		return err
	}

	if ctx.Bool("comments") {
		for _, review := range reviews {
			codeComments, _, err := client.ListPullReviewComments(ctx.Owner, ctx.Repo, prIdx, review.ID)
			if err != nil {
				return err
			}
			print.PullReviewDetails(review, codeComments)
		}
		return nil
	}

	print.PullReviewsList(reviews, ctx.Output, fields)
	return nil
}
