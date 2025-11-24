// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	stdctx "context"
	"fmt"

	"code.gitea.io/sdk/gitea"
	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/task"
	"code.gitea.io/tea/modules/utils"
	"github.com/urfave/cli/v3"
)

// CmdPullsMarkMerged marks a PR as manually merged
var CmdPullsMarkMerged = cli.Command{
	Name:        "mark-merged",
	Aliases:     []string{"mm"},
	Usage:       "Mark a pull request as manually merged",
	Description: "Mark a pull request as merged when the merge was performed outside of Gitea (e.g., via git CLI)",
	ArgsUsage:   "<pull index> <merge commit SHA>",
	Flags: append([]cli.Flag{
		&cli.BoolFlag{
			Name:    "delete-branch",
			Aliases: []string{"d"},
			Usage:   "Delete the branch after marking as merged",
		},
	}, flags.AllDefaultFlags...),
	Action: func(_ stdctx.Context, cmd *cli.Command) error {
		ctx := context.InitCommand(cmd)
		ctx.Ensure(context.CtxRequirement{RemoteRepo: true})

		if ctx.Args().Len() != 2 {
			return fmt.Errorf("must provide PR index and merge commit SHA")
		}

		idx, err := utils.ArgToIndex(ctx.Args().First())
		if err != nil {
			return err
		}

		mergeCommitSHA := ctx.Args().Get(1)
		if len(mergeCommitSHA) < 7 {
			return fmt.Errorf("merge commit SHA must be at least 7 characters")
		}

		// Expand short SHA to full SHA if needed (Gitea API requires full SHA)
		if len(mergeCommitSHA) < 40 {
			commit, _, err := ctx.Login.Client().GetSingleCommit(ctx.Owner, ctx.Repo, mergeCommitSHA)
			if err != nil {
				return fmt.Errorf("could not resolve commit SHA '%s': %v", mergeCommitSHA, err)
			}
			mergeCommitSHA = commit.SHA
		}

		return task.PullMerge(ctx.Login, ctx.Owner, ctx.Repo, idx, gitea.MergePullRequestOption{
			Style:                  gitea.MergeStyle("manually-merged"),
			MergeCommitID:          mergeCommitSHA,
			DeleteBranchAfterMerge: ctx.Bool("delete-branch"),
		})
	},
}
