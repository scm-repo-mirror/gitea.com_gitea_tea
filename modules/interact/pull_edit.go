// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package interact

import (
	"code.gitea.io/tea/modules/config"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/theme"

	"github.com/charmbracelet/huh"
)

// EditPullTitle opens a prompt to edit the PR title and returns the new title.
func EditPullTitle(ctx context.TeaContext, index int64) (*string, error) {
	c := ctx.Login.Client()
	pr, _, err := c.GetPullRequest(ctx.Owner, ctx.Repo, index)
	if err != nil {
		return nil, err
	}
	var t string = pr.Title
	if err := huh.NewInput().
		Title("Pull title:").
		Value(&t).
		Validate(huh.ValidateNotEmpty()).
		WithTheme(theme.GetTheme()).
		Run(); err != nil {
		return nil, err
	}
	return &t, nil
}

// EditPullBody opens the external editor seeded with the PR body and returns the new body.
func EditPullBody(ctx context.TeaContext, index int64) (*string, error) {
	c := ctx.Login.Client()
	pr, _, err := c.GetPullRequest(ctx.Owner, ctx.Repo, index)
	if err != nil {
		return nil, err
	}
	var b string = pr.Body
	if err := huh.NewForm(
		huh.NewGroup(
			huh.NewText().
				Title("Pull description (markdown):").
				ExternalEditor(config.GetPreferences().Editor).
				EditorExtension("md").
				Value(&b),
		),
	).WithTheme(theme.GetTheme()).Run(); err != nil {
		return nil, err
	}
	return &b, nil
}
