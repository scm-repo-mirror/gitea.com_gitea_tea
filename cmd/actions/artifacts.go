// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package actions

import (
	"code.gitea.io/tea/cmd/actions/artifacts"
	"github.com/urfave/cli/v3"
)

// CmdActionsArtifact represents the actions artifacts command
var CmdActionsArtifact = cli.Command{
	Name:        "artifacts",
	Aliases:     []string{"artifacts"},
	Usage:       "Manage repository artifacts",
	Description: "List and manage repository action artifacts",
	Commands: []*cli.Command{
		&artifacts.CmdArtifactUpload,
		&artifacts.CmdArtifactDownload,
	},
}
