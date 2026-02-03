// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package print

import (
	"fmt"
	"time"

	"code.gitea.io/sdk/gitea"
)

// actionRunStatusSymbols maps workflow run status to visual indicators
var actionRunStatusSymbols = map[string]string{
	"success":     "✓ ",
	"failure":     "✘ ",
	"pending":     "⭮ ",
	"queued":      "⭮ ",
	"in_progress": "⭮ ",
	"skipped":     "⊘ ",
	"cancelled":   "⊘ ",
	"completed":   "✓ ",
	"waiting":     "⭮ ",
	"blocked":     "⚠ ",
}

// formatActionRunStatus returns a formatted status string with symbol
func formatActionRunStatus(status string, machineReadable bool) string {
	if machineReadable {
		return status
	}

	symbol, ok := actionRunStatusSymbols[status]
	if !ok {
		symbol = "? "
	}
	return symbol + status
}

// formatDurationMinutes formats duration in a human-readable way
func formatDurationMinutes(started, completed time.Time) string {
	if started.IsZero() {
		return ""
	}

	end := completed
	if end.IsZero() {
		end = time.Now()
	}

	duration := end.Sub(started)
	if duration < time.Minute {
		return fmt.Sprintf("%ds", int(duration.Seconds()))
	} else if duration < time.Hour {
		return fmt.Sprintf("%dm", int(duration.Minutes()))
	} else {
		hours := int(duration.Hours())
		minutes := int(duration.Minutes()) % 60
		return fmt.Sprintf("%dh%dm", hours, minutes)
	}
}

// ActionRunsList prints a list of workflow runs
func ActionRunsList(runs []*gitea.ActionWorkflowRun, output string) {
	t := table{
		headers: []string{
			"ID",
			"Status",
			"Workflow",
			"Branch",
			"Event",
			"Started",
			"Duration",
		},
	}

	machineReadable := isMachineReadable(output)

	for _, run := range runs {
		workflowName := run.DisplayTitle
		if workflowName == "" {
			workflowName = run.Path
		}

		duration := formatDurationMinutes(run.StartedAt, run.CompletedAt)

		t.addRow(
			fmt.Sprintf("%d", run.ID),
			formatActionRunStatus(run.Status, machineReadable),
			workflowName,
			run.HeadBranch,
			run.Event,
			FormatTime(run.StartedAt, machineReadable),
			duration,
		)
	}

	if len(runs) == 0 {
		fmt.Printf("No workflow runs found\n")
		return
	}

	t.sort(0, true)
	t.print(output)
}

// ActionRunDetails prints detailed information about a workflow run
func ActionRunDetails(run *gitea.ActionWorkflowRun) {
	workflowName := run.DisplayTitle
	if workflowName == "" {
		workflowName = run.Path
	}

	fmt.Printf("Run ID: %d\n", run.ID)
	fmt.Printf("Run Number: %d\n", run.RunNumber)
	fmt.Printf("Status: %s\n", run.Status)
	if run.Conclusion != "" {
		fmt.Printf("Conclusion: %s\n", run.Conclusion)
	}
	fmt.Printf("Workflow: %s\n", workflowName)
	fmt.Printf("Path: %s\n", run.Path)
	fmt.Printf("Branch: %s\n", run.HeadBranch)
	fmt.Printf("Event: %s\n", run.Event)
	fmt.Printf("Head SHA: %s\n", run.HeadSha)
	fmt.Printf("Started: %s\n", FormatTime(run.StartedAt, false))
	if !run.CompletedAt.IsZero() {
		fmt.Printf("Completed: %s\n", FormatTime(run.CompletedAt, false))
		duration := formatDurationMinutes(run.StartedAt, run.CompletedAt)
		fmt.Printf("Duration: %s\n", duration)
	}
	if run.RunAttempt > 1 {
		fmt.Printf("Attempt: %d\n", run.RunAttempt)
	}
	if run.Actor != nil {
		fmt.Printf("Triggered by: %s\n", run.Actor.UserName)
	}
	if run.HTMLURL != "" {
		fmt.Printf("URL: %s\n", run.HTMLURL)
	}
}

// ActionWorkflowJobsList prints a list of workflow jobs
func ActionWorkflowJobsList(jobs []*gitea.ActionWorkflowJob, output string) {
	t := table{
		headers: []string{
			"ID",
			"Name",
			"Status",
			"Runner",
			"Started",
			"Duration",
		},
	}

	machineReadable := isMachineReadable(output)

	for _, job := range jobs {
		duration := formatDurationMinutes(job.StartedAt, job.CompletedAt)
		runner := job.RunnerName
		if runner == "" {
			runner = "-"
		}

		t.addRow(
			fmt.Sprintf("%d", job.ID),
			job.Name,
			formatActionRunStatus(job.Status, machineReadable),
			runner,
			FormatTime(job.StartedAt, machineReadable),
			duration,
		)
	}

	if len(jobs) == 0 {
		fmt.Printf("No jobs found\n")
		return
	}

	t.sort(0, true)
	t.print(output)
}

// ActionWorkflowJobDetails prints detailed information about a workflow job
func ActionWorkflowJobDetails(job *gitea.ActionWorkflowJob) {
	fmt.Printf("Job ID: %d\n", job.ID)
	fmt.Printf("Run ID: %d\n", job.RunID)
	fmt.Printf("Name: %s\n", job.Name)
	fmt.Printf("Status: %s\n", job.Status)
	if job.Conclusion != "" {
		fmt.Printf("Conclusion: %s\n", job.Conclusion)
	}
	fmt.Printf("Branch: %s\n", job.HeadBranch)
	fmt.Printf("Head SHA: %s\n", job.HeadSha)
	fmt.Printf("Started: %s\n", FormatTime(job.StartedAt, false))
	if !job.CompletedAt.IsZero() {
		fmt.Printf("Completed: %s\n", FormatTime(job.CompletedAt, false))
		duration := formatDurationMinutes(job.StartedAt, job.CompletedAt)
		fmt.Printf("Duration: %s\n", duration)
	}
	if job.RunnerName != "" {
		fmt.Printf("Runner: %s\n", job.RunnerName)
	}
	if job.RunAttempt > 1 {
		fmt.Printf("Attempt: %d\n", job.RunAttempt)
	}

	if len(job.Steps) > 0 {
		fmt.Printf("\nSteps:\n")
		for _, step := range job.Steps {
			status := step.Status
			if step.Conclusion != "" {
				status = fmt.Sprintf("%s (%s)", step.Status, step.Conclusion)
			}
			fmt.Printf("  %d. %s - %s\n", step.Number, step.Name, status)
		}
	}
}

// WorkflowsList prints a list of workflow files with active status
func WorkflowsList(workflows []*gitea.ContentsResponse, activeStatus map[string]bool, output string) {
	t := table{
		headers: []string{
			"Active",
			"Name",
			"Path",
			"Size",
		},
	}

	machineReadable := isMachineReadable(output)

	for _, workflow := range workflows {
		// Check if this workflow file is active (has runs)
		isActive := activeStatus[workflow.Name]
		activeIndicator := formatBoolean(isActive, !machineReadable)

		size := formatSize(int64(workflow.Size))

		t.addRow(
			activeIndicator,
			workflow.Name,
			workflow.Path,
			size,
		)
	}

	if len(workflows) == 0 {
		fmt.Printf("No workflows found\n")
		return
	}

	t.sort(1, true) // Sort by name column
	t.print(output)
}
