// Copyright 2018 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package cmd

import (
	stdctx "context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"code.gitea.io/sdk/gitea"
	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/cmd/issues"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/interact"
	"code.gitea.io/tea/modules/print"
	"code.gitea.io/tea/modules/utils"

	"github.com/urfave/cli/v3"
)

// CmdIssues represents to login a gitea server.
var CmdIssues = cli.Command{
	Name:        "issues",
	Aliases:     []string{"issue", "i"},
	Category:    catEntities,
	Usage:       "List, create and update issues",
	Description: `Lists issues when called without argument. If issue index is provided, will show it in detail.`,
	ArgsUsage:   "[<issue index>]",
	Action:      runIssues,
	Commands: []*cli.Command{
		&issues.CmdIssuesList,
		&issues.CmdIssuesCreate,
		&issues.CmdIssuesEdit,
		&issues.CmdIssuesReopen,
		&issues.CmdIssuesClose,
	},
	Flags: append([]cli.Flag{
		&cli.BoolFlag{
			Name:  "comments",
			Usage: "Whether to display comments (will prompt if not provided & run interactively)",
		},
		&cli.StringFlag{
			Name:  "out",
			Usage: "Whether and where to redirect the output, works with --output json with given issueID",
		},
	}, issues.CmdIssuesList.Flags...),
}

func runIssues(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 1 {
		return runIssueDetail(ctx, cmd, cmd.Args().First())
	}
	return issues.RunIssuesList(ctx, cmd)
}

func runIssueDetail(_ stdctx.Context, cmd *cli.Command, index string) error {
	ctx := context.InitCommand(cmd)
	ctx.Ensure(context.CtxRequirement{RemoteRepo: true})

	idx, err := utils.ArgToIndex(index)
	if err != nil {
		return err
	}
	client := ctx.Login.Client()
	issue, _, err := client.GetIssue(ctx.Owner, ctx.Repo, idx)
	if err != nil {
		return err
	}
	reactions, _, err := client.GetIssueReactions(ctx.Owner, ctx.Repo, idx)
	if err != nil {
		return err
	}

	if ctx.IsSet("output") {
		switch ctx.String("output") {
		case "json":

			return runIssueDetailAsJson(ctx, issue, reactions, ctx.Output)
		}
	}

	print.IssueDetails(issue, reactions)

	if issue.Comments > 0 {
		err = interact.ShowCommentsMaybeInteractive(ctx, idx, issue.Comments)
		if err != nil {
			return fmt.Errorf("error loading comments: %v", err)
		}
	}

	return nil
}

func runIssueDetailAsJson(ctx *context.TeaContext, issue *gitea.Issue, reactions []*gitea.Reaction, output string) error {
	c := ctx.Login.Client()
	opts := gitea.ListIssueCommentOptions{ListOptions: flags.GetListOptions()}
	comments, _, err := c.ListIssueComments(ctx.Owner, ctx.Repo, issue.Index, opts)

	if err != nil {
		return err
	}

	//Defining structures for print order
	type OutputData struct {
		Issue    interface{} `json:"issue"`
		Comments interface{} `json:"comments"`
	}

	type IssueData struct {
		Index   int64    `json:"index"`
		Title   string   `json:"title"`
		State   string   `json:"state"`
		Created string   `json:"created"`
		Labels  []string `json:"labels"`
		User    string   `json:"user"`
		Body    string   `json:"body"`
	}

	type CommentData struct {
		Id      int64  `json:"id"`
		Author  string `json:"author"`
		Created string `json:"created"`
		Body    string `json:"body"`
	}

	labelSlice := make([]string, 0, len(issue.Labels))
	for _, label := range issue.Labels {
		labelSlice = append(labelSlice, label.Name)
	}

	issueSlice := IssueData{
		Index:   issue.Index,
		Title:   issue.Title,
		State:   string(issue.State),
		Created: issue.Created.String(),
		User:    issue.Poster.UserName,
		Body:    issue.Body,
		Labels:  labelSlice,
	}

	commentSlice := make([]CommentData, 0, len(comments))

	if ctx.IsSet("comments") {

		for _, comment := range comments {
			commentSlice = append(commentSlice, CommentData{
				Id:      comment.ID,
				Author:  comment.Poster.UserName,
				Body:    comment.Body, // Selected Field
				Created: comment.Created.String(),
			})
		}

	}
	data := OutputData{
		Issue:    issueSlice,
		Comments: commentSlice,
	}

	jsonData, err := json.MarshalIndent(data, "", "\t")
	if err != nil {
		fmt.Printf("could not marshal json: %s\n", err)
		return err
	}

	var w io.Writer = os.Stdout
	var closeErr error
	if ctx.IsSet("out") {
		f, err := os.OpenFile(ctx.String("out"), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
		if err != nil {
			_, err = fmt.Fprintf(os.Stderr, "Error opening file: %v\n", err)
			return err
		}
		defer func() {
			if err := f.Close(); err != nil {
				// Assign close error to the external variable
				closeErr = err
			}
		}()
		w = f
	}
	_, err = fmt.Fprintf(w, "%s\n", jsonData)

	if closeErr != nil {
		return closeErr
	}

	return err
}
