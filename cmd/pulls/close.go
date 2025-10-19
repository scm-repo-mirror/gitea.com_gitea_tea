// Copyright 2020 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	"context"
	"fmt"

	"code.gitea.io/tea/cmd/flags"
	localctx "code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/utils"

	"code.gitea.io/sdk/gitea"
	"github.com/urfave/cli/v3"
)

// CmdPullsClose closes a given open pull request
var CmdPullsClose = cli.Command{
	Name:        "close",
	Usage:       "Change state of one or more pull requests to 'closed'",
	Description: `Change state of one or more pull requests to 'closed'`,
	ArgsUsage:   "<pull index> [<pull index>...]",
	Action: func(ctx context.Context, cmd *cli.Command) error {
		c := localctx.InitCommand(cmd)
		if !c.Bool("confirm") {
			indices, err := utils.ArgsToIndices(c.Args().Slice())
			if err != nil {
				return err
			}
			fmt.Printf("Are you sure you want to close PR(s) %v? [y/N] ", indices)
			var response string
			fmt.Scanln(&response)
			if response != "y" && response != "Y" && response != "yes" {
				fmt.Println("Close cancelled.")
				return nil
			}
		}
		var s = gitea.StateClosed
		return editPullState(ctx, cmd, gitea.EditPullRequestOption{State: &s})
	},
	Flags: append([]cli.Flag{
		&cli.BoolFlag{
			Name:    "confirm",
			Aliases: []string{"y"},
			Usage:   "confirm close without prompting",
		},
	}, flags.AllDefaultFlags...),
}
