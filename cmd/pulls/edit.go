// Copyright 2020 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	stdctx "context"
	"fmt"
	"io"
	"os"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/interact"
	"code.gitea.io/tea/modules/print"
	"code.gitea.io/tea/modules/utils"

	"code.gitea.io/sdk/gitea"
	"github.com/urfave/cli/v3"
)

// editPullState abstracts the arg parsing to edit the given pull request
func editPullState(_ stdctx.Context, cmd *cli.Command, opts gitea.EditPullRequestOption) error {
	ctx := context.InitCommand(cmd)
	ctx.Ensure(context.CtxRequirement{RemoteRepo: true})
	if ctx.Args().Len() == 0 {
		return fmt.Errorf("pull request index is required")
	}

	indices, err := utils.ArgsToIndices(ctx.Args().Slice())
	if err != nil {
		return err
	}

	client := ctx.Login.Client()
	for _, index := range indices {
		pr, _, err := client.EditPullRequest(ctx.Owner, ctx.Repo, index, opts)
		if err != nil {
			return err
		}

		if len(indices) > 1 {
			fmt.Println(pr.HTMLURL)
		} else {
			print.PullDetails(pr, nil, nil)
		}
	}
	return nil
}

// CmdPullsEdit edits a pull request (title/body)
var CmdPullsEdit = cli.Command{
	Name:    "edit",
	Aliases: []string{"e"},
	Usage:   "Edit one or more pull requests",
	Description: `Edit one or more pull requests. To unset a property again,
use an empty string (eg. --description "").`,
	ArgsUsage: "<idx> [<idx>...] [<title>]",
	Action:    runPullsEdit,
	Flags:     flags.IssuePREditFlags,
}

func runPullsEdit(_ stdctx.Context, cmd *cli.Command) error {
	ctx := context.InitCommand(cmd)
	ctx.Ensure(context.CtxRequirement{RemoteRepo: true})

	if !cmd.Args().Present() {
		return fmt.Errorf("must specify at least one pull request index")
	}

	// parse flags into opts
	opts := gitea.EditPullRequestOption{}
	// title: prefer explicit flag; fallback to positional title after indices
	var titleSet bool
	// if flag provided, prefer it
	if ctx.IsSet("title") {
		opts.Title = ctx.String("title")
		titleSet = true
	} else if ctx.Args().Len() > 0 {
		// if more than one arg and last arg is not an index, treat it as title
		// the existing ArgsToIndices expects all args to be indices; so detect
		// title only if args length > 1 and last arg cannot be parsed as index.
		args := ctx.Args().Slice()
		_, err := utils.ArgsToIndices(args)
		if err == nil {
			// all args are indices -> no positional title provided
		} else {
			// try parse all but last as indices
			if len(args) >= 2 {
				indicesPart := args[:len(args)-1]
				_, err2 := utils.ArgsToIndices(indicesPart)
				if err2 == nil {
					// last arg is title
					tt := args[len(args)-1]
					opts.Title = tt
					titleSet = true
				}
			}
		}
	}

	// description flag support
	// handle --description flag
	var descVal string
	var descFlagSet bool
	if ctx.IsSet("description") {
		descVal = ctx.String("description")
		descFlagSet = true
	}

	if descFlagSet {
		val := descVal
		if val == "" {
			// open editor for body
			if ctx.Args().Len() == 0 {
				return fmt.Errorf("pull request index is required")
			}
			indices, err := utils.ArgsToIndices(ctx.Args().Slice())
			if err != nil {
				return err
			}
			// only support single index for interactive edit
			if len(indices) > 1 {
				return fmt.Errorf("interactive edit supports a single PR index")
			}
			idx := indices[0]
			b, err := interact.EditPullBody(*ctx, idx)
			if err != nil {
				if interact.IsQuitting(err) {
					return nil
				}
				return err
			}
			opts.Body = b
		} else {
			opts.Body = &val
		}
	} else {
		// implicit stdin if piped and no description flag provided
		fi, err := os.Stdin.Stat()
		if err == nil && fi.Mode()&os.ModeCharDevice == 0 {
			b, err := io.ReadAll(os.Stdin)
			if err != nil {
				return err
			}
			s := string(b)
			opts.Body = &s
			descFlagSet = true
		}
	}

	// if no description flag and no positional title provided -> open editor for title
	if !descFlagSet && !titleSet {
		// interactive edit of title
		indices, err := utils.ArgsToIndices(ctx.Args().Slice())
		if err != nil {
			return err
		}
		if len(indices) > 1 {
			return fmt.Errorf("interactive edit supports a single PR index for title editing")
		}
		idx := indices[0]
		// open title editor
		t, err := interact.EditPullTitle(*ctx, idx)
		if err != nil {
			if interact.IsQuitting(err) {
				return nil
			}
			return err
		}
		if t != nil {
			opts.Title = *t
		}

	}

	// finally call editPullState to apply opts
	return editPullState(stdctx.Background(), cmd, opts)
}
