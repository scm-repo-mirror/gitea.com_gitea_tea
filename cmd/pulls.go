// Copyright 2018 The Gitea Authors. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package cmd

import (
	"fmt"
	"sync"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/cmd/pulls"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/print"
	"code.gitea.io/tea/modules/utils"

	"code.gitea.io/sdk/gitea"
	"github.com/urfave/cli/v2"
)

// CmdPulls is the main command to operate on PRs
var CmdPulls = cli.Command{
	Name:        "pulls",
	Aliases:     []string{"pull", "pr"},
	Usage:       "Manage and checkout pull requests",
	Description: `Manage and checkout pull requests`,
	ArgsUsage:   "[<pull index>]",
	Action:      runPulls,
	Flags:       flags.IssuePRFlags,
	Subcommands: []*cli.Command{
		&pulls.CmdPullsList,
		&pulls.CmdPullsCheckout,
		&pulls.CmdPullsClean,
		&pulls.CmdPullsCreate,
		&pulls.CmdPullsClose,
		&pulls.CmdPullsReopen,
	},
}

func runPulls(ctx *cli.Context) error {
	if ctx.Args().Len() == 1 {
		return runPullDetail(ctx, ctx.Args().First())
	}
	return pulls.RunPullsList(ctx)
}

func runPullDetail(cmd *cli.Context, index string) error {
	ctx := context.InitCommand(cmd)
	ctx.Ensure(context.CtxRequirement{RemoteRepo: true})
	idx, err := utils.ArgToIndex(index)
	if err != nil {
		return err
	}

	client := ctx.Login.Client()

	type ResultPR struct {
		pr  *gitea.PullRequest
		err error
	}

	prChan := make(chan ResultPR)
	revChan := make(chan []*gitea.PullReview)
	ciChan := make(chan *gitea.CombinedStatus)
	wg := &sync.WaitGroup{}

	go func(ch chan ResultPR) {
		pr, _, err := client.GetPullRequest(ctx.Owner, ctx.Repo, idx)
		ch <- ResultPR{pr, err}
	}(prChan)

	go func(ch chan []*gitea.PullReview, wg *sync.WaitGroup) {
		wg.Add(1)
		reviews, _, err := client.ListPullReviews(ctx.Owner, ctx.Repo, idx, gitea.ListPullReviewsOptions{})
		if err != nil {
			fmt.Printf("error while loading reviews: %v\n", err)
		}
		wg.Done()
		ch <- reviews
	}(revChan, wg)

	res := <-prChan
	if res.err != nil {
		return err
	}
	print.PullDetails(res.pr)

	go func(ch chan *gitea.CombinedStatus, wg *sync.WaitGroup) {
		wg.Add(1)
		ci, _, err := client.GetCombinedStatus(ctx.Owner, ctx.Repo, res.pr.Head.Sha)
		if err != nil {
			fmt.Printf("error while loading CI: %v\n", err)
		}
		wg.Done()
		ch <- ci
	}(ciChan, wg)

	wg.Wait()
	print.PullStatus(res.pr, <-revChan, <-ciChan)

	return nil
}
