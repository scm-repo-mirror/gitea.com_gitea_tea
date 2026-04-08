// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package print

import (
	"fmt"
	"strings"

	"code.gitea.io/sdk/gitea"
)

// PullReviewCommentFields are all available fields to print with PullReviewCommentsList()
var PullReviewCommentFields = []string{
	"id",
	"body",
	"reviewer",
	"resolver",
	"path",
	"line",
	"diff_hunk",
	"created",
	"updated",
	"url",
}

// PullReviewCommentsList prints a listing of pull review comments
func PullReviewCommentsList(comments []*gitea.PullReviewComment, output string, fields []string) error {
	if isMachineReadable(output) {
		// Use table format for machine-readable output
		printables := make([]printable, len(comments))
		for i, c := range comments {
			printables[i] = &printablePullReviewComment{c}
		}
		t := tableFromItems(fields, printables, true)
		return t.print(output)
	}

	// Use enhanced review format for human-readable output
	for _, comment := range comments {
		printReviewComment(comment)
	}
	return nil
}

// printReviewComment prints a single review comment with code context
func printReviewComment(comment *gitea.PullReviewComment) {
	fmt.Printf("\n")
	fmt.Printf("Comment #%d by @%s\n", comment.ID, formatUserName(comment.Reviewer))
	fmt.Printf("File: %s (line %d)\n", comment.Path, comment.LineNum)
	fmt.Printf("URL: %s\n", comment.HTMLURL)
	fmt.Printf("Created: %s\n", FormatTime(comment.Created, false))
	if comment.Resolver != nil {
		fmt.Printf("Resolved by: @%s\n", formatUserName(comment.Resolver))
	}
	fmt.Printf("\n")
	
	// Print the diff hunk
	if comment.DiffHunk != "" {
		fmt.Printf("Code:\n")
		fmt.Printf("%s\n", comment.DiffHunk)
		fmt.Printf("\n")
	}
	
	// Print the comment
	fmt.Printf("Comment:\n")
	fmt.Printf("%s\n", comment.Body)
	
	// Separator
	fmt.Printf("\n" + strings.Repeat("=", 80) + "\n")
}

type printablePullReviewComment struct {
	*gitea.PullReviewComment
}

func (x printablePullReviewComment) FormatField(field string, machineReadable bool) string {
	switch field {
	case "id":
		return fmt.Sprintf("%d", x.ID)
	case "body":
		return x.Body
	case "reviewer":
		if x.Reviewer != nil {
			return formatUserName(x.Reviewer)
		}
		return ""
	case "path":
		return x.Path
	case "line":
		if x.LineNum != 0 {
			return fmt.Sprintf("%d", x.LineNum)
		}
		if x.OldLineNum != 0 {
			return fmt.Sprintf("%d", x.OldLineNum)
		}
		return ""
	case "diff_hunk":
		return x.DiffHunk
	case "resolver":
		if x.Resolver != nil {
			return formatUserName(x.Resolver)
		}
		return ""
	case "created":
		return FormatTime(x.Created, machineReadable)
	case "updated":
		return FormatTime(x.Updated, machineReadable)
	case "url":
		return x.HTMLURL
	}
	return ""
}
