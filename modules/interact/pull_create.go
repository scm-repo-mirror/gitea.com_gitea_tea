// Copyright 2020 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package interact

import (
	"code.gitea.io/sdk/gitea"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/task"

	"github.com/AlecAivazis/survey/v2"
)

// CreatePull interactively creates a PR
func CreatePull(ctx *context.TeaContext) (err error) {
	var (
		base, head           string
		allowMaintainerEdits bool
		agit                 bool
	)

	// owner, repo
	if ctx.Owner, ctx.Repo, err = promptRepoSlug(ctx.Owner, ctx.Repo); err != nil {
		return err
	}

	// base
	if base, err = task.GetDefaultPRBase(ctx.Login, ctx.Owner, ctx.Repo); err != nil {
		return err
	}
	promptC := &survey.Confirm{Message: "Do you want to create an agit flow pull request?", Default: false}
	if err := survey.AskOne(promptC, &agit); err != nil {
		return err
	}
	promptI := &survey.Input{Message: "Target branch:", Default: base}
	if err := survey.AskOne(promptI, &base); err != nil {
		return err
	}

	// head
	var headOwner, headBranch string
	promptOpts := survey.WithValidator(survey.Required)

	if ctx.LocalRepo != nil {
		headOwner, headBranch, err = task.GetDefaultPRHead(ctx.LocalRepo)
		if err == nil {
			promptOpts = nil
		}
	}

	if agit {
		var (
			topic      string
			baseRemote string
		)

		topic = headBranch

		head = "HEAD"
		baseRemote = "origin"

		promptI = &survey.Input{Message: "Source repo remote:", Default: baseRemote}
		if err := survey.AskOne(promptI, &baseRemote); err != nil {
			return err
		}
		promptI = &survey.Input{Message: "Topic branch:", Default: topic}
		if err := survey.AskOne(promptI, &topic, promptOpts); err != nil {
			return err
		}
		promptI = &survey.Input{Message: "Head branch:", Default: head}
		if err := survey.AskOne(promptI, &head, promptOpts); err != nil {
			return err
		}

		opts := gitea.CreateIssueOption{Title: task.GetDefaultPRTitle(head)}
		if err = promptIssueProperties(ctx.Login, ctx.Owner, ctx.Repo, &opts); err != nil {
			return err
		}

		return task.CreateAgitFlowPull(
			ctx,
			baseRemote,
			head,
			base,
			topic,
			&opts,
			PromptPassword,
		)
	}

	promptI = &survey.Input{Message: "Source repo owner:", Default: headOwner}
	if err := survey.AskOne(promptI, &headOwner); err != nil {
		return err
	}
	promptI = &survey.Input{Message: "Source branch:", Default: headBranch}
	if err := survey.AskOne(promptI, &headBranch, promptOpts); err != nil {
		return err
	}

	promptC = &survey.Confirm{Message: "Allow Maintainers to push to the base branch", Default: true}
	if err := survey.AskOne(promptC, &allowMaintainerEdits); err != nil {
		return err
	}

	head = task.GetHeadSpec(headOwner, headBranch, ctx.Owner)

	opts := gitea.CreateIssueOption{Title: task.GetDefaultPRTitle(head)}
	if err = promptIssueProperties(ctx.Login, ctx.Owner, ctx.Repo, &opts); err != nil {
		return err
	}

	return task.CreatePull(
		ctx,
		base,
		head,
		&allowMaintainerEdits,
		&opts)
}
