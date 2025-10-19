// Copyright 2020 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	stdctx "context"
	"fmt"
	"os"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/print"

	"code.gitea.io/sdk/gitea"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbletea"
	"github.com/urfave/cli/v3"
)

var pullFieldsFlag = flags.FieldsFlag(print.PullFields, []string{
	"index", "title", "state", "author", "milestone", "updated", "labels",
})

var tuiFlag = &cli.BoolFlag{
	Name:  "tui",
	Usage: "Use TUI to display the list interactively",
}

type pullItem struct {
	pull *gitea.PullRequest
}

func (p pullItem) FilterValue() string {
	return p.pull.Title
}

func (p pullItem) Title() string {
	return fmt.Sprintf("#%d %s", p.pull.Index, p.pull.Title)
}

func (p pullItem) Description() string {
	state := "open"
	if p.pull.State == gitea.StateClosed {
		state = "closed"
	}
	return fmt.Sprintf("State: %s | Author: %s", state, p.pull.Poster.FullName)
}

type pullsModel struct {
	list list.Model
}

func (m pullsModel) Init() tea.Cmd {
	return nil
}

func (m pullsModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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

func (m pullsModel) View() string {
	return m.list.View()
}

// CmdPullsList represents a sub command of issues to list pulls
var CmdPullsList = cli.Command{
	Name:        "list",
	Aliases:     []string{"ls"},
	Usage:       "List pull requests of the repository",
	Description: `List pull requests of the repository (use --tui for interactive mode or set TEA_ENABLE_TUI=1)`,
	ArgsUsage:   " ", // command does not accept arguments
	Action:      RunPullsList,
	Flags:       append([]cli.Flag{pullFieldsFlag, tuiFlag}, flags.PRListingFlags...),
}

// RunPullsList return list of pulls
func RunPullsList(_ stdctx.Context, cmd *cli.Command) error {
	ctx := context.InitCommand(cmd)
	ctx.Ensure(context.CtxRequirement{RemoteRepo: true})

	state := gitea.StateOpen
	switch ctx.String("state") {
	case "all":
		state = gitea.StateAll
	case "open":
		state = gitea.StateOpen
	case "closed":
		state = gitea.StateClosed
	}

	prs, _, err := ctx.Login.Client().ListRepoPullRequests(ctx.Owner, ctx.Repo, gitea.ListPullRequestsOptions{
		State: state,
	})

	if err != nil {
		return err
	}

	if ctx.Bool("tui") || os.Getenv("TEA_ENABLE_TUI") == "1" {
		items := make([]list.Item, len(prs))
		for i, pr := range prs {
			items[i] = pullItem{pull: pr}
		}

		l := list.New(items, list.NewDefaultDelegate(), 0, 0)
		l.Title = "Pull Requests"

		p := tea.NewProgram(pullsModel{list: l}, tea.WithAltScreen())
		_, err := p.Run()
		return err
	}

	fields, err := pullFieldsFlag.GetValues(cmd)
	if err != nil {
		return err
	}

	print.PullsList(prs, ctx.Output, fields)
	return nil
}
