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

// CmdCollaboratorsRemove represents a sub command of collaborators to remove collaborator
var CmdCollaboratorsRemove = cli.Command{
	Name:        "remove",
	Aliases:     []string{"rm", "delete"},
	Usage:       "Remove a collaborator",
	Description: "Remove a collaborator from repository",
	ArgsUsage:   "<username>",
	Action:      runCollaboratorsRemove,
	Flags: append([]cli.Flag{
		&cli.BoolFlag{
			Name:    "confirm",
			Aliases: []string{"y"},
			Usage:   "confirm removal without prompting",
		},
	}, flags.AllDefaultFlags...),
}

func runCollaboratorsRemove(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("username is required")
	}

	c := context.InitCommand(cmd)
	client := c.Login.Client()

	username := cmd.Args().First()

	if !cmd.Bool("confirm") {
		fmt.Printf("Are you sure you want to remove %s as collaborator? [y/N] ", username)
		var response string
		fmt.Scanln(&response)
		if response != "y" && response != "Y" && response != "yes" {
			fmt.Println("Removal cancelled.")
			return nil
		}
	}

	_, err := client.DeleteCollaborator(c.Owner, c.Repo, username)
	if err != nil {
		return err
	}

	fmt.Printf("Collaborator %s removed successfully\n", username)
	return nil
}
