// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package collaborators

import (
	stdctx "context"
	"fmt"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"

	"code.gitea.io/sdk/gitea"
	"github.com/urfave/cli/v3"
)

// CmdCollaboratorsAdd represents a sub command of collaborators to add collaborator
var CmdCollaboratorsAdd = cli.Command{
	Name:        "add",
	Aliases:     []string{"a"},
	Usage:       "Add a collaborator",
	Description: "Add a collaborator to repository",
	ArgsUsage:   "<username>",
	Action:      runCollaboratorsAdd,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "permission",
			Usage: "permission level (read, write, admin)",
			Value: "write",
		},
	}, flags.AllDefaultFlags...),
}

func runCollaboratorsAdd(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("username is required")
	}

	c := context.InitCommand(cmd)
	client := c.Login.Client()

	username := cmd.Args().First()
	permission := gitea.AccessMode(cmd.String("permission"))

	_, err := client.AddCollaborator(c.Owner, c.Repo, username, gitea.AddCollaboratorOption{
		Permission: &permission,
	})
	if err != nil {
		return err
	}

	fmt.Printf("User %s added as collaborator with %s permission\n", username, permission)
	return nil
}
