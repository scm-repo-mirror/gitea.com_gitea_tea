// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package cmd

import (
	stdctx "context"

	"code.gitea.io/tea/cmd/deploykeys"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/print"
	"code.gitea.io/tea/modules/utils"

	"github.com/urfave/cli/v3"
)

// CmdDeployKeys represents the deploy keys command
var CmdDeployKeys = cli.Command{
	Name:        "deploy-keys",
	Aliases:     []string{"deploykey", "deploy-key", "keys"},
	Category:    catEntities,
	Usage:       "Manage repository deploy keys",
	Description: "List, add, and remove repository deploy keys",
	ArgsUsage:   "[key-id]",
	Action:      runDeployKeysDefault,
	Commands: []*cli.Command{
		&deploykeys.CmdDeployKeysList,
		&deploykeys.CmdDeployKeysAdd,
		&deploykeys.CmdDeployKeysRemove,
	},
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "repo",
			Usage: "repository to operate on",
		},
		&cli.StringFlag{
			Name:  "login",
			Usage: "gitea login instance to use",
		},
		&cli.StringFlag{
			Name:    "output",
			Aliases: []string{"o"},
			Usage:   "output format [table, csv, simple, tsv, yaml, json]",
		},
	}, deploykeys.CmdDeployKeysList.Flags...),
}

func runDeployKeysDefault(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 1 {
		return runDeployKeyDetail(ctx, cmd)
	}
	return deploykeys.RunDeployKeysList(ctx, cmd)
}

func runDeployKeyDetail(_ stdctx.Context, cmd *cli.Command) error {
	ctx := context.InitCommand(cmd)
	client := ctx.Login.Client()

	keyID, err := utils.ArgToIndex(cmd.Args().First())
	if err != nil {
		return err
	}

	key, _, err := client.GetDeployKey(ctx.Owner, ctx.Repo, keyID)
	if err != nil {
		return err
	}

	print.DeployKeyDetails(key)
	return nil
}
