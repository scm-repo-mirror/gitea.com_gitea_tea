// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package collaborators

import (
	stdctx "context"
	"fmt"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"

	"github.com/urfave/cli/v3"
)

// CmdCollaboratorsPermission represents a sub command of collaborators to check permission
var CmdCollaboratorsPermission = cli.Command{
	Name:        "permission",
	Aliases:     []string{"perm"},
	Usage:       "Check collaborator permission",
	Description: "Check permission level of a collaborator",
	ArgsUsage:   "<username>",
	Action:      runCollaboratorsPermission,
	Flags:       flags.AllDefaultFlags,
}

func runCollaboratorsPermission(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("username is required")
	}

	c := context.InitCommand(cmd)
	client := c.Login.Client()

	username := cmd.Args().First()

	permission, _, err := client.CollaboratorPermission(c.Owner, c.Repo, username)
	if err != nil {
		return err
	}

	fmt.Printf("User: %s\n", username)
	fmt.Printf("Permission: %s\n", permission.Permission)
	fmt.Printf("Role: %s\n", permission.Role)
	return nil
}
