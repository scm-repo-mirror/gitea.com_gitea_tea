// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	stdctx "context"
	"fmt"
	"strconv"
	"strings"

	"code.gitea.io/sdk/gitea"
	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/task"
	"github.com/urfave/cli/v3"
)

// CmdPullsBulkClose closes multiple pull requests
var CmdPullsBulkClose = cli.Command{
	Name:      "bulk-close",
	Usage:     "Close multiple pull requests",
	ArgsUsage: "<pr-index-1> [pr-index-2] [pr-index-3] ...",
	Action:    runPullsBulkClose,
	Flags:     flags.AllDefaultFlags,
}

// CmdPullsBulkReopen reopens multiple pull requests
var CmdPullsBulkReopen = cli.Command{
	Name:      "bulk-reopen", 
	Usage:     "Reopen multiple pull requests",
	ArgsUsage: "<pr-index-1> [pr-index-2] [pr-index-3] ...",
	Action:    runPullsBulkReopen,
	Flags:     flags.AllDefaultFlags,
}

// CmdPullsBulkLabel adds labels to multiple pull requests
var CmdPullsBulkLabel = cli.Command{
	Name:      "bulk-label",
	Usage:     "Add labels to multiple pull requests",
	ArgsUsage: "<pr-index-1> [pr-index-2] ... --labels label1,label2",
	Action:    runPullsBulkLabel,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:     "labels",
			Usage:    "Comma-separated list of labels to add",
			Required: true,
		},
	}, flags.AllDefaultFlags...),
}

// CmdPullsBulk performs bulk operations on multiple pull requests
var CmdPullsBulk = cli.Command{
	Name:        "bulk",
	Usage:       "Perform bulk operations on multiple pull requests",
	Description: "Perform operations like close, assign labels, or set assignees on multiple PRs at once",
	Commands: []*cli.Command{
		&cli.Command{
			Name:      "close",
			Usage:     "Close multiple pull requests",
			ArgsUsage: "<pr-index-1> [pr-index-2] [pr-index-3] ...",
			Action:    runPullsBulkClose,
			Flags:     flags.AllDefaultFlags,
		},
		&cli.Command{
			Name:      "reopen",
			Usage:     "Reopen multiple pull requests",
			ArgsUsage: "<pr-index-1> [pr-index-2] [pr-index-3] ...",
			Action:    runPullsBulkReopen,
			Flags:     flags.AllDefaultFlags,
		},
		&cli.Command{
			Name:      "label",
			Usage:     "Add labels to multiple pull requests",
			ArgsUsage: "<pr-index-1> [pr-index-2] ... --labels label1,label2",
			Action:    runPullsBulkLabel,
			Flags: append([]cli.Flag{
				&cli.StringFlag{
					Name:     "labels",
					Usage:    "Comma-separated list of labels to add",
					Required: true,
				},
			}, flags.AllDefaultFlags...),
		},
		&cli.Command{
			Name:      "assign",
			Usage:     "Assign users to multiple pull requests",
			ArgsUsage: "<pr-index-1> [pr-index-2] ... --assignees user1,user2",
			Action:    runPullsBulkAssign,
			Flags: append([]cli.Flag{
				&cli.StringFlag{
					Name:     "assignees",
					Usage:    "Comma-separated list of users to assign",
					Required: true,
				},
			}, flags.AllDefaultFlags...),
		},
		&cli.Command{
			Name:      "reviewers",
			Usage:     "Assign reviewers to multiple pull requests",
			ArgsUsage: "<pr-index-1> [pr-index-2] ... --reviewers user1,user2",
			Action:    runPullsBulkReviewers,
			Flags: append([]cli.Flag{
				&cli.StringFlag{
					Name:     "reviewers",
					Usage:    "Comma-separated list of reviewers to assign",
					Required: true,
				},
				&cli.StringFlag{
					Name:  "team-reviewers",
					Usage: "Comma-separated list of team slugs to assign as reviewers",
				},
			}, flags.AllDefaultFlags...),
		},
	},
}

func runPullsBulkClose(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("at least one pull request index is required")
	}

	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})
	client := c.Login.Client()

	var failed []string
	var succeeded []string

	for i := 0; i < cmd.Args().Len(); i++ {
		indexStr := cmd.Args().Get(i)
		index, err := strconv.ParseInt(indexStr, 10, 64)
		if err != nil {
			failed = append(failed, fmt.Sprintf("%s (invalid index)", indexStr))
			continue
		}

		state := gitea.StateClosed
		_, _, err = client.EditPullRequest(c.Owner, c.Repo, index, gitea.EditPullRequestOption{
			State: &state,
		})
		if err != nil {
			failed = append(failed, fmt.Sprintf("#%d (%v)", index, err))
		} else {
			succeeded = append(succeeded, fmt.Sprintf("#%d", index))
		}
	}

	if len(succeeded) > 0 {
		fmt.Printf("Successfully closed PRs: %s\n", strings.Join(succeeded, ", "))
	}
	if len(failed) > 0 {
		fmt.Printf("Failed to close PRs: %s\n", strings.Join(failed, ", "))
	}

	return nil
}

func runPullsBulkReopen(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("at least one pull request index is required")
	}

	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})
	client := c.Login.Client()

	var failed []string
	var succeeded []string

	for i := 0; i < cmd.Args().Len(); i++ {
		indexStr := cmd.Args().Get(i)
		index, err := strconv.ParseInt(indexStr, 10, 64)
		if err != nil {
			failed = append(failed, fmt.Sprintf("%s (invalid index)", indexStr))
			continue
		}

		state := gitea.StateOpen
		_, _, err = client.EditPullRequest(c.Owner, c.Repo, index, gitea.EditPullRequestOption{
			State: &state,
		})
		if err != nil {
			failed = append(failed, fmt.Sprintf("#%d (%v)", index, err))
		} else {
			succeeded = append(succeeded, fmt.Sprintf("#%d", index))
		}
	}

	if len(succeeded) > 0 {
		fmt.Printf("Successfully reopened PRs: %s\n", strings.Join(succeeded, ", "))
	}
	if len(failed) > 0 {
		fmt.Printf("Failed to reopen PRs: %s\n", strings.Join(failed, ", "))
	}

	return nil
}

func runPullsBulkLabel(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("at least one pull request index is required")
	}

	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})
	client := c.Login.Client()

	// Parse labels
	labelStr := c.String("labels")
	labelNames := strings.Split(labelStr, ",")
	for i, label := range labelNames {
		labelNames[i] = strings.TrimSpace(label)
	}

	// Resolve label names to IDs
	labelIDs, err := task.ResolveLabelNames(client, c.Owner, c.Repo, labelNames)
	if err != nil {
		return fmt.Errorf("failed to resolve label names: %v", err)
	}

	var failed []string
	var succeeded []string

	for i := 0; i < cmd.Args().Len(); i++ {
		indexStr := cmd.Args().Get(i)
		index, err := strconv.ParseInt(indexStr, 10, 64)
		if err != nil {
			failed = append(failed, fmt.Sprintf("%s (invalid index)", indexStr))
			continue
		}

		// Get current PR to merge with existing labels
		pr, _, err := client.GetPullRequest(c.Owner, c.Repo, index)
		if err != nil {
			failed = append(failed, fmt.Sprintf("#%d (failed to get PR)", index))
			continue
		}

		// Merge with existing labels
		existingLabels := make(map[int64]bool)
		for _, label := range pr.Labels {
			existingLabels[label.ID] = true
		}

		var allLabels []int64
		for _, labelID := range labelIDs {
			if !existingLabels[labelID] {
				allLabels = append(allLabels, labelID)
			}
		}
		for _, label := range pr.Labels {
			allLabels = append(allLabels, label.ID)
		}

		_, _, err = client.EditPullRequest(c.Owner, c.Repo, index, gitea.EditPullRequestOption{
			Labels: allLabels,
		})
		if err != nil {
			failed = append(failed, fmt.Sprintf("#%d (%v)", index, err))
		} else {
			succeeded = append(succeeded, fmt.Sprintf("#%d", index))
		}
	}

	if len(succeeded) > 0 {
		fmt.Printf("Successfully labeled PRs: %s with labels: %s\n", strings.Join(succeeded, ", "), strings.Join(labelNames, ", "))
	}
	if len(failed) > 0 {
		fmt.Printf("Failed to label PRs: %s\n", strings.Join(failed, ", "))
	}

	return nil
}

func runPullsBulkAssign(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("at least one pull request index is required")
	}

	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})
	client := c.Login.Client()

	// Parse assignees
	assigneeStr := c.String("assignees")
	assignees := strings.Split(assigneeStr, ",")
	for i, assignee := range assignees {
		assignees[i] = strings.TrimSpace(assignee)
	}

	var failed []string
	var succeeded []string

	for i := 0; i < cmd.Args().Len(); i++ {
		indexStr := cmd.Args().Get(i)
		index, err := strconv.ParseInt(indexStr, 10, 64)
		if err != nil {
			failed = append(failed, fmt.Sprintf("%s (invalid index)", indexStr))
			continue
		}

		_, _, err = client.EditPullRequest(c.Owner, c.Repo, index, gitea.EditPullRequestOption{
			Assignees: assignees,
		})
		if err != nil {
			failed = append(failed, fmt.Sprintf("#%d (%v)", index, err))
		} else {
			succeeded = append(succeeded, fmt.Sprintf("#%d", index))
		}
	}

	if len(succeeded) > 0 {
		fmt.Printf("Successfully assigned PRs: %s to: %s\n", strings.Join(succeeded, ", "), strings.Join(assignees, ", "))
	}
	if len(failed) > 0 {
		fmt.Printf("Failed to assign PRs: %s\n", strings.Join(failed, ", "))
	}

	return nil
}

func runPullsBulkReviewers(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("at least one pull request index is required")
	}

	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})
	client := c.Login.Client()

	// Parse reviewers
	var reviewers []string
	if reviewerStr := c.String("reviewers"); reviewerStr != "" {
		reviewers = strings.Split(reviewerStr, ",")
		for i, reviewer := range reviewers {
			reviewers[i] = strings.TrimSpace(reviewer)
		}
	}

	// Parse team reviewers
	var teamReviewers []string
	if teamReviewerStr := c.String("team-reviewers"); teamReviewerStr != "" {
		teamReviewers = strings.Split(teamReviewerStr, ",")
		for i, teamReviewer := range teamReviewers {
			teamReviewers[i] = strings.TrimSpace(teamReviewer)
		}
	}

	var failed []string
	var succeeded []string

	for i := 0; i < cmd.Args().Len(); i++ {
		indexStr := cmd.Args().Get(i)
		index, err := strconv.ParseInt(indexStr, 10, 64)
		if err != nil {
			failed = append(failed, fmt.Sprintf("%s (invalid index)", indexStr))
			continue
		}

		_, err = client.CreateReviewRequests(c.Owner, c.Repo, index, gitea.PullReviewRequestOptions{
			Reviewers:     reviewers,
			TeamReviewers: teamReviewers,
		})
		if err != nil {
			failed = append(failed, fmt.Sprintf("#%d (%v)", index, err))
		} else {
			succeeded = append(succeeded, fmt.Sprintf("#%d", index))
		}
	}

	if len(succeeded) > 0 {
		fmt.Printf("Successfully assigned reviewers to PRs: %s\n", strings.Join(succeeded, ", "))
		if len(reviewers) > 0 {
			fmt.Printf("Reviewers: %s\n", strings.Join(reviewers, ", "))
		}
		if len(teamReviewers) > 0 {
			fmt.Printf("Team reviewers: %s\n", strings.Join(teamReviewers, ", "))
		}
	}
	if len(failed) > 0 {
		fmt.Printf("Failed to assign reviewers to PRs: %s\n", strings.Join(failed, ", "))
	}

	return nil
}