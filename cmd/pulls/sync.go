// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	stdctx "context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"code.gitea.io/sdk/gitea"
	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"
	"github.com/urfave/cli/v3"
)

// CmdPullsSync synchronizes PR branch with base branch
var CmdPullsSync = cli.Command{
	Name:        "sync",
	Usage:       "Sync pull request branch with base branch",
	Description: "Synchronize the current branch or a specified PR branch with its base branch",
	ArgsUsage:   "[pr-index]",
	Action:      runPullsSync,
	Flags: append([]cli.Flag{
		&cli.BoolFlag{
			Name:  "rebase",
			Usage: "Use rebase instead of merge to sync",
		},
		&cli.BoolFlag{
			Name:  "force",
			Usage: "Force push after sync (use with caution)",
		},
		&cli.BoolFlag{
			Name:  "no-push",
			Usage: "Don't push changes to remote after sync",
		},
	}, flags.AllDefaultFlags...),
}

func runPullsSync(ctx stdctx.Context, cmd *cli.Command) error {
	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true, LocalRepo: true})

	var prIndex int64 = -1
	var err error

	// If PR index provided, get PR info
	if cmd.Args().Len() > 0 {
		prIndex, err = strconv.ParseInt(cmd.Args().First(), 10, 64)
		if err != nil {
			return fmt.Errorf("invalid pull request index: %s", cmd.Args().First())
		}
	}

	client := c.Login.Client()

	// Get current branch if no PR index specified
	var headBranch, baseBranch string
	if prIndex == -1 {
		// Get current branch
		output, err := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD").Output()
		if err != nil {
			return fmt.Errorf("failed to get current branch: %v", err)
		}
		headBranch = strings.TrimSpace(string(output))

		// Find PR for current branch
		prs, _, err := client.ListRepoPullRequests(c.Owner, c.Repo, gitea.ListPullRequestsOptions{
			State: gitea.StateOpen,
		})
		if err != nil {
			return fmt.Errorf("failed to list PRs: %v", err)
		}

		var matchingPR *gitea.PullRequest
		for _, pr := range prs {
			if strings.HasSuffix(pr.Head.Ref, headBranch) {
				matchingPR = pr
				break
			}
		}

		if matchingPR == nil {
			return fmt.Errorf("no open PR found for current branch %s", headBranch)
		}

		baseBranch = matchingPR.Base.Ref
		prIndex = matchingPR.Index
		fmt.Printf("Found PR #%d for branch %s\n", prIndex, headBranch)
	} else {
		// Get PR info
		pr, _, err := client.GetPullRequest(c.Owner, c.Repo, prIndex)
		if err != nil {
			return fmt.Errorf("failed to get PR #%d: %v", prIndex, err)
		}

		headBranch = pr.Head.Ref
		baseBranch = pr.Base.Ref

		// Checkout PR branch if not already on it
		currentBranch, err := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD").Output()
		if err != nil {
			return fmt.Errorf("failed to get current branch: %v", err)
		}

		if strings.TrimSpace(string(currentBranch)) != headBranch {
			fmt.Printf("Checking out branch %s...\n", headBranch)
			err = exec.Command("git", "checkout", headBranch).Run()
			if err != nil {
				return fmt.Errorf("failed to checkout branch %s: %v", headBranch, err)
			}
		}
	}

	fmt.Printf("Syncing branch %s with base branch %s...\n", headBranch, baseBranch)

	// Fetch latest changes
	fmt.Println("Fetching latest changes...")
	err = exec.Command("git", "fetch", "origin").Run()
	if err != nil {
		return fmt.Errorf("failed to fetch from origin: %v", err)
	}

	// Sync with base branch
	if c.Bool("rebase") {
		fmt.Printf("Rebasing %s onto origin/%s...\n", headBranch, baseBranch)
		err = exec.Command("git", "rebase", fmt.Sprintf("origin/%s", baseBranch)).Run()
		if err != nil {
			fmt.Printf("Rebase failed. You may need to resolve conflicts manually.\n")
			return fmt.Errorf("rebase failed: %v", err)
		}
	} else {
		fmt.Printf("Merging origin/%s into %s...\n", baseBranch, headBranch)
		err = exec.Command("git", "merge", fmt.Sprintf("origin/%s", baseBranch)).Run()
		if err != nil {
			fmt.Printf("Merge failed. You may need to resolve conflicts manually.\n")
			return fmt.Errorf("merge failed: %v", err)
		}
	}

	// Push changes if requested
	if !c.Bool("no-push") {
		pushArgs := []string{"push", "origin", headBranch}
		if c.Bool("force") {
			pushArgs = append(pushArgs[:2], append([]string{"--force-with-lease"}, pushArgs[2:]...)...)
		}

		fmt.Printf("Pushing changes to origin/%s...\n", headBranch)
		err = exec.Command("git", pushArgs...).Run()
		if err != nil {
			return fmt.Errorf("failed to push changes: %v", err)
		}
	}

	fmt.Printf("Successfully synced PR #%d branch %s with %s\n", prIndex, headBranch, baseBranch)
	return nil
}