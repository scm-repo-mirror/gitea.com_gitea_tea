// Copyright 2020 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	stdctx "context"
	"strings"

	"code.gitea.io/sdk/gitea"
	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/print"
	"github.com/urfave/cli/v3"
)

var pullFieldsFlag = flags.FieldsFlag(print.PullFields, []string{
	"index", "title", "state", "author", "milestone", "updated", "labels",
})

// CmdPullsList represents a sub command of issues to list pulls
var CmdPullsList = cli.Command{
	Name:        "list",
	Aliases:     []string{"ls"},
	Usage:       "List pull requests of the repository",
	Description: `List pull requests of the repository`,
	ArgsUsage: " ", // command does not accept arguments
	Action:    RunPullsList,
	Flags: append([]cli.Flag{
		pullFieldsFlag,
		&cli.BoolFlag{
			Name:  "mergeable",
			Usage: "Filter by mergeable status (only show mergeable PRs)",
		},
		&cli.BoolFlag{
			Name:  "conflicts",
			Usage: "Filter by conflict status (only show PRs with conflicts)",
		},
		&cli.BoolFlag{
			Name:  "draft",
			Usage: "Filter by draft status (only show draft/WIP PRs)",
		},
		&cli.BoolFlag{
			Name:  "ready",
			Usage: "Filter by ready status (only show ready-for-review PRs)",
		},
		&cli.StringFlag{
			Name:  "reviews",
			Usage: "Filter by review status: approved, changes-requested, pending",
		},
		&cli.StringFlag{
			Name:  "base",
			Usage: "Filter by base branch",
		},
		&cli.StringFlag{
			Name:  "head",
			Usage: "Filter by head branch",
		},
	}, flags.PRListingFlags...),
}

// RunPullsList return list of pulls
func RunPullsList(_ stdctx.Context, cmd *cli.Command) error {
	ctx := context.InitCommand(cmd)
	ctx.Ensure(context.CtxRequirement{RemoteRepo: true})

	state := gitea.StateOpen
	switch ctx.String("state") {
	case "all":
		state = gitea.StateAll
	case "open":
		state = gitea.StateOpen
	case "closed":
		state = gitea.StateClosed
	}

	// Build options with pagination from flags
	opts := gitea.ListPullRequestsOptions{
		State: state,
		ListOptions: gitea.ListOptions{
			Page:     ctx.Int("page"),
			PageSize: ctx.Int("limit"),
		},
	}

	// Note: Base/Head filtering would need to be done client-side
	// as the SDK ListPullRequestsOptions doesn't support these filters directly

	prs, _, err := ctx.Login.Client().ListRepoPullRequests(ctx.Owner, ctx.Repo, opts)
	if err != nil {
		return err
	}

	// Apply additional client-side filters
	filteredPRs := filterPRs(prs, cmd)

	fields, err := pullFieldsFlag.GetValues(cmd)
	if err != nil {
		return err
	}

	print.PullsList(filteredPRs, ctx.Output, fields)
	return nil
}

// filterPRs applies client-side filtering to the PR list
func filterPRs(prs []*gitea.PullRequest, cmd *cli.Command) []*gitea.PullRequest {
	var filtered []*gitea.PullRequest

	for _, pr := range prs {
		// Filter by base branch
		if base := cmd.String("base"); base != "" && pr.Base.Ref != base {
			continue
		}

		// Filter by head branch
		if head := cmd.String("head"); head != "" && pr.Head.Ref != head {
			continue
		}

		// Filter by mergeable status
		if cmd.Bool("mergeable") && (!pr.Mergeable || pr.State != gitea.StateOpen) {
			continue
		}

		// Filter by conflict status
		if cmd.Bool("conflicts") && (pr.Mergeable || pr.State != gitea.StateOpen) {
			continue
		}

		// Filter by draft status
		if cmd.Bool("draft") && !isDraftPR(pr.Title) {
			continue
		}

		// Filter by ready status
		if cmd.Bool("ready") && isDraftPR(pr.Title) {
			continue
		}

		filtered = append(filtered, pr)
	}

	return filtered
}

// isDraftPR checks if a PR title indicates it's a draft
func isDraftPR(title string) bool {
	upperTitle := strings.ToUpper(strings.TrimSpace(title))
	return strings.HasPrefix(upperTitle, "WIP:") ||
		strings.HasPrefix(upperTitle, "[WIP]") ||
		strings.HasPrefix(upperTitle, "WIP ") ||
		strings.HasPrefix(upperTitle, "DRAFT:") ||
		strings.HasPrefix(upperTitle, "[DRAFT]")
}
