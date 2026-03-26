// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package branches

import (
	"bytes"
	stdctx "context"
	"encoding/json"
	"fmt"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/api"
	"code.gitea.io/tea/modules/context"

	"github.com/urfave/cli/v3"
)

// CmdBranchesRenameFlags Flags for command rename
var CmdBranchesRenameFlags = append([]cli.Flag{
	branchFieldsFlag,
	&flags.PaginationPageFlag,
	&flags.PaginationLimitFlag,
}, flags.AllDefaultFlags...)

// CmdBranchesRename represents a sub command of branches to rename a branch
var CmdBranchesRename = cli.Command{
	Name:        "rename",
	Aliases:     []string{"rn"},
	Usage:       "Rename a branch",
	Description: `Rename a branch in a repository`,
	ArgsUsage:   "<old_branch_name> <new_branch_name>",
	Action:      RunBranchesRename,
	Flags:       CmdBranchesRenameFlags,
}

// RunBranchesRename function to rename a branch
func RunBranchesRename(_ stdctx.Context, cmd *cli.Command) error {
	ctx := context.InitCommand(cmd)
	ctx.Ensure(context.CtxRequirement{RemoteRepo: true})

	if err := ValidateRenameArgs(ctx.Args().Slice()); err != nil {
		return err
	}

	oldBranchName := ctx.Args().Get(0)
	newBranchName := ctx.Args().Get(1)

	owner := ctx.Owner
	if ctx.IsSet("owner") {
		owner = ctx.String("owner")
	}

	client := api.NewClient(ctx.Login)
	endpoint := fmt.Sprintf("/repos/%s/%s/branches/%s", owner, ctx.Repo, oldBranchName)

	body, err := json.Marshal(map[string]string{"name": newBranchName})
	if err != nil {
		return fmt.Errorf("failed to marshal request body: %w", err)
	}

	resp, err := client.Do("PATCH", endpoint, bytes.NewReader(body), nil)
	if err != nil {
		return fmt.Errorf("failed to rename branch: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 204 {
		return fmt.Errorf("failed to rename branch: got status %d", resp.StatusCode)
	}

	fmt.Printf("Successfully renamed branch '%s' to '%s'\n", oldBranchName, newBranchName)

	return nil
}

// ValidateRenameArgs validates arguments for the rename command
func ValidateRenameArgs(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("must specify exactly two arguments: <old_branch_name> <new_branch_name>")
	}
	return nil
}
