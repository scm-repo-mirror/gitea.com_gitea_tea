// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package print

import (
	"fmt"
	"time"

	"code.gitea.io/sdk/gitea"
)

// ActionRunFields are the fields available for printing action runs
var ActionRunFields = []string{
	"id",
	"name",
	"status",
	"conclusion",
	"event",
	"branch",
	"workflow",
	"title",
	"started",
	"duration",
}

// ActionTasksList prints a list of action tasks (workflow runs)
func ActionTasksList(tasks []*gitea.ActionTask, output string, fields []string) {
	if len(fields) == 0 {
		fields = []string{"id", "title", "status", "event", "branch", "workflow", "started"}
	}

	printables := make([]printable, len(tasks))
	for i, t := range tasks {
		printables[i] = &actionTaskPrintable{t}
	}

	t := tableFromItems(fields, printables, isMachineReadable(output))

	if len(tasks) == 0 {
		fmt.Println("No workflow runs found")
		return
	}

	t.print(output)
}

// ActionTaskDetails prints details of a single action task
func ActionTaskDetails(task *gitea.ActionTask) {
	fmt.Printf("Run #%d: %s\n", task.ID, task.DisplayTitle)
	fmt.Printf("Status: %s\n", formatRunStatus(task.Status, ""))
	fmt.Printf("Event: %s\n", task.Event)
	fmt.Printf("Branch: %s\n", task.HeadBranch)
	fmt.Printf("Workflow: %s\n", task.WorkflowID)
	fmt.Printf("Commit: %s\n", task.HeadSHA[:min(12, len(task.HeadSHA))])
	fmt.Printf("Started: %s\n", FormatTime(task.RunStartedAt, false))
	fmt.Printf("URL: %s\n", task.URL)
}

// ActionWorkflowRunsList prints a list of workflow runs (newer API)
func ActionWorkflowRunsList(runs []*gitea.ActionWorkflowRun, output string, fields []string) {
	if len(fields) == 0 {
		fields = []string{"id", "title", "status", "conclusion", "event", "branch", "started"}
	}

	printables := make([]printable, len(runs))
	for i, r := range runs {
		printables[i] = &actionWorkflowRunPrintable{r}
	}

	t := tableFromItems(fields, printables, isMachineReadable(output))

	if len(runs) == 0 {
		fmt.Println("No workflow runs found")
		return
	}

	t.print(output)
}

// ActionWorkflowRunDetails prints details of a workflow run with jobs
func ActionWorkflowRunDetails(run *gitea.ActionWorkflowRun, jobs []*gitea.ActionWorkflowJob) {
	fmt.Printf("Run #%d: %s\n", run.RunNumber, run.DisplayTitle)
	fmt.Printf("Status: %s\n", formatRunStatus(run.Status, run.Conclusion))
	fmt.Printf("Event: %s\n", run.Event)
	fmt.Printf("Branch: %s\n", run.HeadBranch)
	fmt.Printf("Commit: %s\n", run.HeadSha[:min(12, len(run.HeadSha))])
	if !run.StartedAt.IsZero() {
		fmt.Printf("Started: %s\n", FormatTime(run.StartedAt, false))
	}
	if !run.CompletedAt.IsZero() {
		fmt.Printf("Completed: %s\n", FormatTime(run.CompletedAt, false))
		duration := run.CompletedAt.Sub(run.StartedAt)
		fmt.Printf("Duration: %s\n", duration.Round(time.Second))
	}
	fmt.Printf("URL: %s\n", run.HTMLURL)

	if len(jobs) > 0 {
		fmt.Println("\nJobs:")
		for _, job := range jobs {
			status := formatRunStatus(job.Status, job.Conclusion)
			fmt.Printf("  %s %s\n", status, job.Name)
			for _, step := range job.Steps {
				stepStatus := formatRunStatus(step.Status, step.Conclusion)
				fmt.Printf("    %s %s\n", stepStatus, step.Name)
			}
		}
	}
}

// formatRunStatus formats run status with optional conclusion
func formatRunStatus(status, conclusion string) string {
	if conclusion != "" && status == "completed" {
		return conclusion
	}
	return status
}

// actionTaskPrintable wraps ActionTask for printable interface
type actionTaskPrintable struct {
	*gitea.ActionTask
}

func (t *actionTaskPrintable) FormatField(field string, machineReadable bool) string {
	switch field {
	case "id":
		return fmt.Sprintf("%d", t.ID)
	case "name":
		return t.Name
	case "status":
		return t.Status
	case "conclusion":
		return "" // ActionTask doesn't have conclusion
	case "event":
		return t.Event
	case "branch":
		return t.HeadBranch
	case "workflow":
		return t.WorkflowID
	case "title":
		return t.DisplayTitle
	case "started":
		return FormatTime(t.RunStartedAt, machineReadable)
	case "duration":
		if t.UpdatedAt.IsZero() || t.RunStartedAt.IsZero() {
			return ""
		}
		return t.UpdatedAt.Sub(t.RunStartedAt).Round(time.Second).String()
	default:
		return ""
	}
}

// actionWorkflowRunPrintable wraps ActionWorkflowRun for printable interface
type actionWorkflowRunPrintable struct {
	*gitea.ActionWorkflowRun
}

func (r *actionWorkflowRunPrintable) FormatField(field string, machineReadable bool) string {
	switch field {
	case "id":
		return fmt.Sprintf("%d", r.ID)
	case "name":
		return r.Path
	case "status":
		return r.Status
	case "conclusion":
		return r.Conclusion
	case "event":
		return r.Event
	case "branch":
		return r.HeadBranch
	case "workflow":
		return r.Path
	case "title":
		return r.DisplayTitle
	case "started":
		return FormatTime(r.StartedAt, machineReadable)
	case "duration":
		if r.CompletedAt.IsZero() || r.StartedAt.IsZero() {
			return ""
		}
		return r.CompletedAt.Sub(r.StartedAt).Round(time.Second).String()
	default:
		return ""
	}
}
