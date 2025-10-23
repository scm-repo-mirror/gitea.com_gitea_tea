// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package runs

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"code.gitea.io/sdk/gitea"
	"code.gitea.io/tea/modules/context"

	"github.com/urfave/cli/v3"
)

// listActionRuns lists workflow runs for the repository
func listActionRuns(cmd *cli.Command) error {
	ctx := context.InitCommand(cmd)
	ctx.Ensure(context.CtxRequirement{RemoteRepo: true})

	client := ctx.Login.Client()

	// Get command options
	limit := cmd.Int("limit")
	status := cmd.String("status")
	branch := cmd.String("branch")
	output := cmd.String("output")

	// If branch specified from args, override flag
	if cmd.Args().Len() > 0 {
		branch = cmd.Args().First()
	}

	// Fetch workflow runs using Gitea API
	runs, err := fetchWorkflowRuns(client, ctx.Owner, ctx.Repo, limit, status, branch)
	if err != nil {
		return fmt.Errorf("failed to fetch workflow runs: %w", err)
	}

	if len(runs) == 0 {
		fmt.Println("No workflow runs found")
		return nil
	}

	// Output results
	switch output {
	case "json":
		return outputJSON(runs)
	default:
		return printRunsTable(runs)
	}
}

// fetchWorkflowRuns fetches workflow runs from Gitea API
func fetchWorkflowRuns(client *gitea.Client, owner, repo string, limit int, status, branch string) ([]*gitea.ActionRun, error) {
	opt := gitea.ListActionRunsOptions{
		ListOptions: gitea.ListOptions{
			PageSize: limit,
		},
		Status: status,
		Branch: branch,
	}

	runs, _, err := client.ListActionRuns(owner, repo, opt)
	return runs, err
}

// printRunsTable prints workflow runs in table format
func printRunsTable(runs []*gitea.ActionRun) error {
	headers := []string{
		"ID",
		"Number",
		"Name",
		"Status",
		"Branch",
		"Commit",
		"Event",
		"Created",
	}

	values := make([][]string, len(runs))
	for i, run := range runs {
		statusIcon := getRunStatusIcon(run.Status, run.Conclusion)

		name := run.Name
		if len(name) > 30 {
			name = name[:27] + "..."
		}

		values[i] = []string{
			strconv.FormatInt(run.ID, 10),
			strconv.FormatInt(run.RunNumber, 10),
			name,
			statusIcon + " " + strings.ToUpper(run.Status),
			run.HeadBranch,
			run.HeadSHA[:8],
			run.Event,
			run.CreatedAt.Format("2006-01-02 15:04"),
		}
	}

	// Simple table implementation since print.Table might not be available
	fmt.Printf("%-8s %-8s %-30s %-20s %-10s %-10s %-8s %-16s\n", headers[0], headers[1], headers[2], headers[3], headers[4], headers[5], headers[6], headers[7])
	fmt.Println(strings.Repeat("-", 120))

	for _, row := range values {
		fmt.Printf("%-8s %-8s %-30s %-20s %-10s %-10s %-8s %-16s\n", row[0], row[1], row[2], row[3], row[4], row[5], row[6], row[7])
	}

	return nil
}

// outputJSON outputs data in JSON format
func outputJSON(data interface{}) error {
	bytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(bytes))
	return nil
}


// getRunStatusIcon returns an appropriate icon for the run status
func getRunStatusIcon(status, conclusion string) string {
	switch status {
	case "completed":
		switch conclusion {
		case "success":
			return "✅"
		case "failure":
			return "❌"
		case "cancelled":
			return "🚫"
		case "skipped":
			return "⏭️"
		default:
			return "❓"
		}
	case "in_progress":
		return "🔄"
	case "queued":
		return "⏳"
	default:
		return "❓"
	}
}