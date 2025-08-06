// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package deploykeys

import (
	stdctx "context"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/print"

	"code.gitea.io/sdk/gitea"
	"github.com/urfave/cli/v3"
)

// CmdDeployKeysList represents a sub command of deploy keys to list deploy keys
var CmdDeployKeysList = cli.Command{
	Name:        "list",
	Aliases:     []string{"ls"},
	Usage:       "List deploy keys",
	Description: "List deploy keys of a repository",
	Action:      RunDeployKeysList,
	Flags:       flags.AllDefaultFlags,
}

// RunDeployKeysList list deploy keys
func RunDeployKeysList(ctx stdctx.Context, cmd *cli.Command) error {
	c := context.InitCommand(cmd)
	client := c.Login.Client()

	keys, _, err := client.ListDeployKeys(c.Owner, c.Repo, gitea.ListDeployKeysOptions{
		ListOptions: c.GetListOptions(),
	})
	if err != nil {
		return err
	}

	print.DeployKeysList(keys, c.Output)
	return nil
}
