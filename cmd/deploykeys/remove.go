// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package deploykeys

import (
	stdctx "context"
	"fmt"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/utils"

	"github.com/urfave/cli/v3"
)

// CmdDeployKeysRemove represents a sub command of deploy keys to remove deploy key
var CmdDeployKeysRemove = cli.Command{
	Name:        "remove",
	Aliases:     []string{"rm", "delete"},
	Usage:       "Remove a deploy key",
	Description: "Remove a deploy key by ID",
	ArgsUsage:   "<key-id>",
	Action:      runDeployKeysRemove,
	Flags: append([]cli.Flag{
		&cli.BoolFlag{
			Name:    "confirm",
			Aliases: []string{"y"},
			Usage:   "confirm deletion without prompting",
		},
	}, flags.AllDefaultFlags...),
}

func runDeployKeysRemove(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("key ID is required")
	}

	c := context.InitCommand(cmd)
	client := c.Login.Client()

	keyID, err := utils.ArgToIndex(cmd.Args().First())
	if err != nil {
		return err
	}

	// Get key details first to show what we're deleting
	key, _, err := client.GetDeployKey(c.Owner, c.Repo, keyID)
	if err != nil {
		return err
	}

	if !cmd.Bool("confirm") {
		fmt.Printf("Are you sure you want to delete deploy key %d (%s)? [y/N] ", key.ID, key.Title)
		var response string
		fmt.Scanln(&response)
		if response != "y" && response != "Y" && response != "yes" {
			fmt.Println("Deletion cancelled.")
			return nil
		}
	}

	_, err = client.DeleteDeployKey(c.Owner, c.Repo, keyID)
	if err != nil {
		return err
	}

	fmt.Printf("Deploy key %d (%s) deleted successfully\n", keyID, key.Title)
	return nil
}
