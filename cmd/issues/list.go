// Copyright 2020 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package issues

import (
	stdctx "context"
	"fmt"
	"os"
	"time"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/print"

	"code.gitea.io/sdk/gitea"
	"github.com/araddon/dateparse"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbletea"
	"github.com/urfave/cli/v3"
)

var issueFieldsFlag = flags.FieldsFlag(print.IssueFields, []string{
	"index", "title", "state", "author", "milestone", "labels", "owner", "repo",
})

var tuiFlag = &cli.BoolFlag{
	Name:  "tui",
	Usage: "Use TUI to display the list interactively",
}

type issueItem struct {
	issue *gitea.Issue
}

func (i issueItem) FilterValue() string {
	return i.issue.Title
}

func (i issueItem) Title() string {
	return fmt.Sprintf("#%d %s", i.issue.Index, i.issue.Title)
}

func (i issueItem) Description() string {
	state := "open"
	if i.issue.State == gitea.StateClosed {
		state = "closed"
	}
	return fmt.Sprintf("State: %s | Author: %s", state, i.issue.Poster.FullName)
}

type issuesModel struct {
	list list.Model
}

func (m issuesModel) Init() tea.Cmd {
	return nil
}

func (m issuesModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.list.SetSize(msg.Width, msg.Height)
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m issuesModel) View() string {
	return m.list.View()
}

// CmdIssuesList represents a sub command of issues to list issues
var CmdIssuesList = cli.Command{
	Name:        "list",
	Aliases:     []string{"ls"},
	Usage:       "List issues of the repository",
	Description: `List issues of the repository (use --tui for interactive mode or set TEA_ENABLE_TUI=1)`,
	ArgsUsage:   " ", // command does not accept arguments
	Action:      RunIssuesList,
	Flags:       append([]cli.Flag{issueFieldsFlag, tuiFlag}, flags.IssueListingFlags...),
}

// RunIssuesList list issues
func RunIssuesList(_ stdctx.Context, cmd *cli.Command) error {
	ctx := context.InitCommand(cmd)

	state := gitea.StateOpen
	switch ctx.String("state") {
	case "all":
		state = gitea.StateAll
	case "", "open":
		state = gitea.StateOpen
	case "closed":
		state = gitea.StateClosed
	default:
		return fmt.Errorf("unknown state '%s'", ctx.String("state"))
	}

	kind := gitea.IssueTypeIssue
	switch ctx.String("kind") {
	case "", "issues", "issue":
		kind = gitea.IssueTypeIssue
	case "pulls", "pull", "pr":
		kind = gitea.IssueTypePull
	case "all":
		kind = gitea.IssueTypeAll
	default:
		return fmt.Errorf("unknown kind '%s'", ctx.String("kind"))
	}

	var err error
	var from, until time.Time
	if ctx.IsSet("from") {
		from, err = dateparse.ParseLocal(ctx.String("from"))
		if err != nil {
			return err
		}
	}
	if ctx.IsSet("until") {
		until, err = dateparse.ParseLocal(ctx.String("until"))
		if err != nil {
			return err
		}
	}
	owner := ctx.Owner
	if ctx.IsSet("owner") {
		owner = ctx.String("owner")
	}

	// ignore error, as we don't do any input validation on these flags
	labels, _ := flags.LabelFilterFlag.GetValues(cmd)
	milestones, _ := flags.MilestoneFilterFlag.GetValues(cmd)
	var issues []*gitea.Issue
	if ctx.Repo != "" {
		issues, _, err = ctx.Login.Client().ListRepoIssues(owner, ctx.Repo, gitea.ListIssueOption{
			ListOptions: flags.GetListOptions(),
			State:       state,
			Type:        kind,
			KeyWord:     ctx.String("keyword"),
			CreatedBy:   ctx.String("author"),
			AssignedBy:  ctx.String("assigned-to"),
			MentionedBy: ctx.String("mentions"),
			Labels:      labels,
			Milestones:  milestones,
			Since:       from,
			Before:      until,
		})

		if err != nil {
			return err
		}
	} else {
		issues, _, err = ctx.Login.Client().ListIssues(gitea.ListIssueOption{
			ListOptions: flags.GetListOptions(),
			State:       state,
			Type:        kind,
			KeyWord:     ctx.String("keyword"),
			CreatedBy:   ctx.String("author"),
			AssignedBy:  ctx.String("assigned-to"),
			MentionedBy: ctx.String("mentions"),
			Labels:      labels,
			Milestones:  milestones,
			Since:       from,
			Before:      until,
			Owner:       owner,
		})

		if err != nil {
			return err
		}
	}

	if ctx.Bool("tui") || os.Getenv("TEA_ENABLE_TUI") == "1" {
		items := make([]list.Item, len(issues))
		for i, issue := range issues {
			items[i] = issueItem{issue: issue}
		}

		l := list.New(items, list.NewDefaultDelegate(), 0, 0)
		l.Title = "Issues"

		p := tea.NewProgram(issuesModel{list: l}, tea.WithAltScreen())
		_, err := p.Run()
		return err
	}

	fields, err := issueFieldsFlag.GetValues(cmd)
	if err != nil {
		return err
	}

	print.IssuesPullsList(issues, ctx.Output, fields)
	return nil
}
