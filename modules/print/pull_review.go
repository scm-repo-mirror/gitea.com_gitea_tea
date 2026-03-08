// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package print

import (
	"fmt"
	"strings"

	"code.gitea.io/sdk/gitea"
)

// PullReviewFields are all available fields to print with PullReviewsList()
var PullReviewFields = []string{
	"id",
	"reviewer",
	"state",
	"body",
	"comments",
	"official",
	"dismissed",
	"stale",
	"submitted",
	"commit",
}

// PullReviewsList prints a table of pull request reviews
func PullReviewsList(reviews []*gitea.PullReview, output string, fields []string) {
	printables := make([]printable, len(reviews))
	for i, r := range reviews {
		printables[i] = &printablePullReview{r}
	}
	t := tableFromItems(fields, printables, isMachineReadable(output))
	t.print(output)
}

// PullReviewDetails renders a single review and its inline code comments to stdout
func PullReviewDetails(review *gitea.PullReview, codeComments []*gitea.PullReviewComment) {
	reviewer := "unknown"
	if review.Reviewer != nil {
		reviewer = review.Reviewer.UserName
	} else if review.ReviewerTeam != nil {
		reviewer = review.ReviewerTeam.Name
	}

	out := fmt.Sprintf(
		"---\n\n**@%s** reviewed (%s) on %s:\n\n%s\n",
		reviewer,
		review.State,
		FormatTime(review.Submitted, false),
		review.Body,
	)

	if len(codeComments) > 0 {
		out += "\n### Code Comments\n\n"
		for _, c := range codeComments {
			commenter := "unknown"
			if c.Reviewer != nil {
				commenter = c.Reviewer.UserName
			}
			out += fmt.Sprintf(
				"---\n**@%s** on `%s` (line %d) at %s:\n\n```\n%s\n```\n\n%s\n",
				commenter,
				c.Path,
				c.LineNum,
				FormatTime(c.Created, false),
				strings.TrimSpace(c.DiffHunk),
				c.Body,
			)
		}
	}

	_ = outputMarkdown(out, "")
}

type printablePullReview struct {
	*gitea.PullReview
}

func (r printablePullReview) FormatField(field string, machineReadable bool) string {
	switch field {
	case "id":
		return fmt.Sprintf("%d", r.ID)
	case "reviewer":
		if r.Reviewer != nil {
			return formatUserName(r.Reviewer)
		}
		if r.ReviewerTeam != nil {
			return r.ReviewerTeam.Name
		}
		return ""
	case "state":
		return string(r.State)
	case "body":
		return r.Body
	case "comments":
		return fmt.Sprintf("%d", r.CodeCommentsCount)
	case "official":
		if machineReadable {
			return fmt.Sprintf("%v", r.Official)
		}
		if r.Official {
			return "✓"
		}
		return ""
	case "dismissed":
		if machineReadable {
			return fmt.Sprintf("%v", r.Dismissed)
		}
		if r.Dismissed {
			return "✓"
		}
		return ""
	case "stale":
		if machineReadable {
			return fmt.Sprintf("%v", r.Stale)
		}
		if r.Stale {
			return "⚠"
		}
		return ""
	case "submitted":
		return FormatTime(r.Submitted, machineReadable)
	case "commit":
		if len(r.CommitID) >= 8 {
			return r.CommitID[:8]
		}
		return r.CommitID
	}
	return ""
}
