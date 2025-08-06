// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package collaborators

import (
	stdctx "context"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/print"

	"code.gitea.io/sdk/gitea"
	"github.com/urfave/cli/v3"
)

// CmdCollaboratorsList represents a sub command of collaborators to list collaborators
var CmdCollaboratorsList = cli.Command{
	Name:        "list",
	Aliases:     []string{"ls"},
	Usage:       "List collaborators",
	Description: "List collaborators of a repository",
	Action:      RunCollaboratorsList,
	Flags:       flags.AllDefaultFlags,
}

// RunCollaboratorsList list collaborators
func RunCollaboratorsList(ctx stdctx.Context, cmd *cli.Command) error {
	c := context.InitCommand(cmd)
	client := c.Login.Client()

	collaborators, _, err := client.ListCollaborators(c.Owner, c.Repo, gitea.ListCollaboratorsOptions{
		ListOptions: c.GetListOptions(),
	})
	if err != nil {
		return err
	}

	print.CollaboratorsList(collaborators, c.Output)
	return nil
}
