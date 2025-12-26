// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package runs

import (
	stdctx "context"
	"fmt"
	"os"
	"strconv"
	"time"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"

	"code.gitea.io/sdk/gitea"
	"github.com/urfave/cli/v3"
)

// CmdRunsWatch represents a sub command to watch a workflow run
var CmdRunsWatch = cli.Command{
	Name:        "watch",
	Usage:       "Watch a workflow run until it completes",
	Description: "Watch a workflow run, polling for status updates until it completes",
	Action:      RunRunsWatch,
	ArgsUsage:   "<run-id>",
	Flags: append([]cli.Flag{
		&cli.IntFlag{
			Name:    "interval",
			Aliases: []string{"i"},
			Usage:   "Polling interval in seconds",
			Value:   5,
		},
		&cli.BoolFlag{
			Name:  "exit-status",
			Usage: "Exit with non-zero status if run fails",
		},
	}, flags.AllDefaultFlags...),
}

// RunRunsWatch watches a workflow run until completion
func RunRunsWatch(_ stdctx.Context, cmd *cli.Command) error {
	ctx := context.InitCommand(cmd)
	ctx.Ensure(context.CtxRequirement{RemoteRepo: true})
	client := ctx.Login.Client()

	if cmd.NArg() < 1 {
		return fmt.Errorf("run ID required")
	}

	runID, err := strconv.ParseInt(cmd.Args().First(), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid run ID: %v", err)
	}

	interval := time.Duration(cmd.Int("interval")) * time.Second
	exitStatus := cmd.Bool("exit-status")

	fmt.Printf("Watching run #%d...\n", runID)

	var lastStatus string
	for {
		task, err := findTask(client, ctx.Owner, ctx.Repo, runID)
		if err != nil {
			return err
		}

		if task.Status != lastStatus {
			fmt.Printf("[%s] %s - %s\n",
				time.Now().Format("15:04:05"),
				task.DisplayTitle,
				task.Status,
			)
			lastStatus = task.Status
		}

		if isTerminalStatus(task.Status) {
			fmt.Printf("\nRun completed with status: %s\n", task.Status)
			fmt.Printf("URL: %s\n", task.URL)

			if exitStatus && isFailedStatus(task.Status) {
				os.Exit(1)
			}
			return nil
		}

		time.Sleep(interval)
	}
}

// findTask finds a task by ID from the tasks list
func findTask(client *gitea.Client, owner, repo string, runID int64) (*gitea.ActionTask, error) {
	tasks, _, err := client.ListRepoActionTasks(owner, repo, gitea.ListRepoActionRunsOptions{
		ListOptions: gitea.ListOptions{Page: -1},
	})
	if err != nil {
		return nil, err
	}

	for _, task := range tasks.WorkflowRuns {
		if task.ID == runID {
			return task, nil
		}
	}

	return nil, fmt.Errorf("run #%d not found", runID)
}

// isTerminalStatus checks if the status indicates the run is complete
func isTerminalStatus(status string) bool {
	switch status {
	case "success", "failure", "cancelled", "skipped":
		return true
	}
	return false
}

// isFailedStatus checks if the status indicates failure
func isFailedStatus(status string) bool {
	switch status {
	case "failure", "cancelled":
		return true
	}
	return false
}
