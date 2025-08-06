// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package cmd

import (
	stdctx "context"

	"code.gitea.io/tea/cmd/collaborators"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/print"

	"github.com/urfave/cli/v3"
)

// CmdCollaborators represents the collaborators command
var CmdCollaborators = cli.Command{
	Name:        "collaborators",
	Aliases:     []string{"collaborator", "collab"},
	Category:    catEntities,
	Usage:       "Manage repository collaborators",
	Description: "List, add, remove, and manage permissions for repository collaborators",
	ArgsUsage:   "[username]",
	Action:      runCollaboratorsDefault,
	Commands: []*cli.Command{
		&collaborators.CmdCollaboratorsList,
		&collaborators.CmdCollaboratorsAdd,
		&collaborators.CmdCollaboratorsRemove,
		&collaborators.CmdCollaboratorsPermission,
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
	}, collaborators.CmdCollaboratorsList.Flags...),
}

func runCollaboratorsDefault(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 1 {
		return runCollaboratorPermission(ctx, cmd)
	}
	return collaborators.RunCollaboratorsList(ctx, cmd)
}

func runCollaboratorPermission(_ stdctx.Context, cmd *cli.Command) error {
	ctx := context.InitCommand(cmd)
	client := ctx.Login.Client()

	collaborator := cmd.Args().First()

	permission, _, err := client.CollaboratorPermission(ctx.Owner, ctx.Repo, collaborator)
	if err != nil {
		return err
	}

	print.CollaboratorPermission(collaborator, permission)
	return nil
}
