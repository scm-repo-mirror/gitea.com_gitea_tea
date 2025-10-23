// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package runs

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"code.gitea.io/sdk/gitea"
	"code.gitea.io/tea/modules/context"

	"github.com/urfave/cli/v3"
)

// showActionRunLogs displays logs for a specific workflow run
func showActionRunLogs(cmd *cli.Command) error {
	ctx := context.InitCommand(cmd)
	ctx.Ensure(context.CtxRequirement{RemoteRepo: true})

	if cmd.Args().Len() != 1 {
		return fmt.Errorf("must specify run ID")
	}

	runID, err := strconv.ParseInt(cmd.Args().First(), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid run ID: %w", err)
	}

	client := ctx.Login.Client()
	follow := cmd.Bool("follow")
	jobName := cmd.String("job")

	if follow {
		return followRunLogs(client, ctx, runID, jobName)
	}

	return showRunLogs(client, ctx, runID, jobName)
}

// showRunLogs displays logs for a workflow run
func showRunLogs(client *gitea.Client, ctx *context.TeaContext, runID int64, jobName string) error {
	// Get workflow run details
	run, _, err := client.GetActionRun(ctx.Owner, ctx.Repo, runID)
	if err != nil {
		return fmt.Errorf("failed to get workflow run: %w", err)
	}

	fmt.Printf("📋 Logs for workflow run #%d: %s\n", run.RunNumber, run.Name)
	fmt.Printf("Status: %s %s\n", getRunStatusIcon(run.Status, run.Conclusion), strings.ToUpper(run.Status))
	fmt.Printf("Branch: %s | Commit: %s\n", run.HeadBranch, run.HeadSHA[:8])
	fmt.Println(strings.Repeat("=", 60))

	// Get jobs for this run
	jobs, _, err := client.ListActionJobs(ctx.Owner, ctx.Repo, runID)
	if err != nil {
		return fmt.Errorf("failed to get workflow jobs: %w", err)
	}

	// Filter jobs if specific job name requested
	if jobName != "" {
		filteredJobs := []*gitea.ActionJob{}
		for _, job := range jobs {
			if strings.Contains(strings.ToLower(job.Name), strings.ToLower(jobName)) {
				filteredJobs = append(filteredJobs, job)
			}
		}
		jobs = filteredJobs
	}

	if len(jobs) == 0 {
		fmt.Println("No jobs found")
		return nil
	}

	// Display logs for each job
	for i, job := range jobs {
		if i > 0 {
			fmt.Println()
		}

		err := showJobLogs(client, ctx, runID, job)
		if err != nil {
			fmt.Printf("❌ Failed to get logs for job '%s': %v\n", job.Name, err)
		}
	}

	return nil
}

// showJobLogs displays logs for a specific job
func showJobLogs(client *gitea.Client, ctx *context.TeaContext, runID int64, job *gitea.ActionJob) error {
	statusIcon := getRunStatusIcon(job.Status, job.Conclusion)
	duration := job.CompletedAt.Sub(job.StartedAt).Round(time.Second)

	fmt.Printf("🔧 Job: %s %s %s", statusIcon, job.Name, strings.ToUpper(job.Status))
	if duration > 0 {
		fmt.Printf(" (%s)", duration)
	}
	fmt.Println()
	fmt.Println(strings.Repeat("-", 40))

	// Get job logs from API
	logs, _, err := client.GetJobLogs(ctx.Owner, ctx.Repo, runID, job.ID)
	if err != nil {
		return err
	}

	if logs == "" {
		fmt.Println("No logs available for this job")
		return nil
	}

	// Print logs with step information if available
	if len(job.Steps) > 0 {
		printLogsWithSteps(logs, job.Steps)
	} else {
		fmt.Print(logs)
	}

	return nil
}

// printLogsWithSteps attempts to correlate logs with workflow steps
func printLogsWithSteps(logs string, steps []gitea.ActionStep) {
	_ = strings.Split(logs, "\n")

	for _, step := range steps {
		statusIcon := getRunStatusIcon(step.Status, step.Conclusion)
		fmt.Printf("\n🔹 Step %d: %s %s %s\n", step.Number, statusIcon, step.Name, strings.ToUpper(step.Status))

		// This is a simplified approach - in reality, we'd need better log parsing
		// to correctly associate log lines with steps
	}

	// Print all logs for now
	fmt.Print(logs)
}

// followRunLogs follows logs in real-time (placeholder for now)
func followRunLogs(client *gitea.Client, ctx *context.TeaContext, runID int64, jobName string) error {
	fmt.Printf("🔄 Following logs for run %d...\n", runID)
	fmt.Println("Note: Real-time log following not yet implemented")
	fmt.Println("Showing latest logs:")

	return showRunLogs(client, ctx, runID, jobName)
}

// showActionRun displays detailed information about a workflow run
func showActionRun(cmd *cli.Command) error {
	ctx := context.InitCommand(cmd)
	ctx.Ensure(context.CtxRequirement{RemoteRepo: true})

	if cmd.Args().Len() != 1 {
		return fmt.Errorf("must specify run ID")
	}

	runID, err := strconv.ParseInt(cmd.Args().First(), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid run ID: %w", err)
	}

	client := ctx.Login.Client()
	output := cmd.String("output")

	// Get workflow run details
	run, _, err := client.GetActionRun(ctx.Owner, ctx.Repo, runID)
	if err != nil {
		return fmt.Errorf("failed to get workflow run: %w", err)
	}

	// Get jobs for this run
	jobs, _, err := client.ListActionJobs(ctx.Owner, ctx.Repo, runID)
	if err != nil {
		return fmt.Errorf("failed to get workflow jobs: %w", err)
	}

	// Create detailed run info
	runInfo := struct {
		*gitea.ActionRun
		Jobs []*gitea.ActionJob `json:"jobs"`
	}{
		ActionRun: run,
		Jobs:      jobs,
	}

	// Output results
	switch output {
	case "json":
		return outputJSON(runInfo)
	default:
		return printRunDetails(run, jobs)
	}
}

// printRunDetails prints detailed run information in table format
func printRunDetails(run *gitea.ActionRun, jobs []*gitea.ActionJob) error {
	statusIcon := getRunStatusIcon(run.Status, run.Conclusion)

	fmt.Printf("🔍 Workflow Run #%d: %s\n", run.RunNumber, run.Name)
	fmt.Printf("ID: %d\n", run.ID)
	fmt.Printf("Status: %s %s\n", statusIcon, strings.ToUpper(run.Status))
	if run.Conclusion != "" {
		fmt.Printf("Conclusion: %s\n", strings.ToUpper(run.Conclusion))
	}
	fmt.Printf("Branch: %s\n", run.HeadBranch)
	fmt.Printf("Commit: %s\n", run.HeadSHA)
	fmt.Printf("Event: %s\n", run.Event)
	fmt.Printf("Created: %s\n", run.CreatedAt.Format("2006-01-02 15:04:05"))
	fmt.Printf("Updated: %s\n", run.UpdatedAt.Format("2006-01-02 15:04:05"))
	if run.HTMLURL != "" {
		fmt.Printf("URL: %s\n", run.HTMLURL)
	}

	if len(jobs) > 0 {
		fmt.Printf("\n📋 Jobs (%d):\n", len(jobs))
		fmt.Println(strings.Repeat("-", 60))

		jobHeaders := []string{"Name", "Status", "Duration"}
		jobValues := make([][]string, len(jobs))

		for i, job := range jobs {
			statusIcon := getRunStatusIcon(job.Status, job.Conclusion)
			duration := ""
			if !job.CompletedAt.IsZero() && !job.StartedAt.IsZero() {
				duration = job.CompletedAt.Sub(job.StartedAt).Round(time.Second).String()
			}

			name := job.Name
			if len(name) > 40 {
				name = name[:37] + "..."
			}

			jobValues[i] = []string{
				name,
				statusIcon + " " + strings.ToUpper(job.Status),
				duration,
			}
		}

		// Simple table implementation
		fmt.Printf("%-40s %-20s %-10s\n", jobHeaders[0], jobHeaders[1], jobHeaders[2])
		fmt.Println(strings.Repeat("-", 70))

		for _, row := range jobValues {
			fmt.Printf("%-40s %-20s %-10s\n", row[0], row[1], row[2])
		}

		return nil
	}

	return nil
}