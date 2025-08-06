// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	stdctx "context"
	"fmt"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/task"
	"github.com/urfave/cli/v3"
)

// CmdPullsTemplates lists available PR templates
var CmdPullsTemplates = cli.Command{
	Name:        "templates",
	Usage:       "List available pull request templates",
	Description: "List all pull request templates found in the repository",
	Action:      runPullsTemplates,
	Flags:       flags.AllDefaultFlags,
}

func runPullsTemplates(_ stdctx.Context, cmd *cli.Command) error {
	ctx := context.InitCommand(cmd)
	ctx.Ensure(context.CtxRequirement{LocalRepo: true})

	templates, err := task.FindPRTemplates(ctx)
	if err != nil {
		return fmt.Errorf("failed to find templates: %v", err)
	}

	if len(templates) == 0 {
		fmt.Println("No PR templates found.")
		fmt.Println("\nTo create PR templates, add markdown files to:")
		fmt.Println("  - .gitea/pull_request_template.md (single template)")
		fmt.Println("  - .gitea/pull_request_template/ (multiple templates)")
		fmt.Println("  - .github/pull_request_template.md (GitHub compatibility)")
		fmt.Println("  - .github/pull_request_template/ (GitHub compatibility)")
		return nil
	}

	fmt.Printf("Found %d PR template(s):\n\n", len(templates))
	for i, template := range templates {
		fmt.Printf("%d. %s\n", i+1, template.Name)
		if template.About != "" {
			fmt.Printf("   Description: %s\n", template.About)
		}
		if template.Title != "" {
			fmt.Printf("   Default title: %s\n", template.Title)
		}
		if len(template.Labels) > 0 {
			fmt.Printf("   Labels: %v\n", template.Labels)
		}
		if len(template.Assignees) > 0 {
			fmt.Printf("   Assignees: %v\n", template.Assignees)
		}
		fmt.Printf("   File: %s\n", template.FilePath)
		fmt.Println()
	}

	return nil
}