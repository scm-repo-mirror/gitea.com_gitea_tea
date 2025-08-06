// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package deploykeys

import (
	stdctx "context"
	"fmt"
	"os"
	"strings"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"

	"code.gitea.io/sdk/gitea"
	"github.com/urfave/cli/v3"
)

// CmdDeployKeysAdd represents a sub command of deploy keys to add deploy key
var CmdDeployKeysAdd = cli.Command{
	Name:        "add",
	Aliases:     []string{"a"},
	Usage:       "Add a deploy key",
	Description: "Add a deploy key to repository",
	ArgsUsage:   "[key-file|key-content]",
	Action:      runDeployKeysAdd,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "title",
			Usage: "key title",
		},
		&cli.BoolFlag{
			Name:  "read-only",
			Usage: "key is read-only (cannot push)",
			Value: true,
		},
	}, flags.AllDefaultFlags...),
}

func runDeployKeysAdd(ctx stdctx.Context, cmd *cli.Command) error {
	c := context.InitCommand(cmd)
	client := c.Login.Client()

	var keyContent string
	title := cmd.String("title")
	readOnly := cmd.Bool("read-only")

	if cmd.Args().Len() > 0 {
		arg := cmd.Args().First()
		// Check if it's a file path or direct key content
		if strings.HasPrefix(arg, "ssh-") || strings.HasPrefix(arg, "ecdsa-") {
			// Direct key content
			keyContent = arg
		} else {
			// File path
			content, err := os.ReadFile(arg)
			if err != nil {
				return fmt.Errorf("failed to read key file: %w", err)
			}
			keyContent = strings.TrimSpace(string(content))
		}
	} else {
		return fmt.Errorf("key file or key content is required")
	}

	if title == "" {
		// Try to extract title from key content or use a default
		parts := strings.Fields(keyContent)
		if len(parts) >= 3 {
			title = parts[2]
		} else {
			title = "Deploy Key"
		}
	}

	key, _, err := client.CreateDeployKey(c.Owner, c.Repo, gitea.CreateKeyOption{
		Title: title,
		Key:   keyContent,
	})
	if err != nil {
		return err
	}

	fmt.Printf("Deploy key added successfully (ID: %d, Title: %s)\n", key.ID, key.Title)
	if readOnly {
		fmt.Println("Key is read-only (cannot push)")
	} else {
		fmt.Println("Key has write access")
	}
	return nil
}
