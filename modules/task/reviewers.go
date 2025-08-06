// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package task

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"code.gitea.io/sdk/gitea"
	"code.gitea.io/tea/modules/context"
)

// CodeOwner represents a code owner entry
type CodeOwner struct {
	Pattern string
	Owners  []string
}

// ReviewAssignmentConfig represents the configuration for automatic reviewer assignment
type ReviewAssignmentConfig struct {
	EnableAutoAssignment bool
	RequiredReviewers    int
	UseCodeOwners        bool
	DefaultReviewers     []string
	TeamReviewers        []string
}

var codeOwnersPath = []string{
	".gitea/CODEOWNERS",
	".github/CODEOWNERS",
	"CODEOWNERS",
	"docs/CODEOWNERS",
}

// LoadCodeOwners loads CODEOWNERS file from repository
func LoadCodeOwners(ctx *context.TeaContext) ([]*CodeOwner, error) {
	var codeOwners []*CodeOwner

	if ctx.LocalRepo == nil {
		return codeOwners, nil
	}

	// Get repository working directory
	worktree, err := ctx.LocalRepo.Repository.Worktree()
	if err != nil {
		return codeOwners, err
	}
	repoPath := worktree.Filesystem.Root()

	// Try each possible CODEOWNERS location
	for _, ownerPath := range codeOwnersPath {
		fullPath := filepath.Join(repoPath, ownerPath)
		if owners, err := parseCodeOwners(fullPath); err == nil && len(owners) > 0 {
			codeOwners = append(codeOwners, owners...)
			break // Use the first CODEOWNERS file found
		}
	}

	return codeOwners, nil
}

// parseCodeOwners parses a CODEOWNERS file
func parseCodeOwners(filePath string) ([]*CodeOwner, error) {
	var codeOwners []*CodeOwner

	file, err := os.Open(filePath)
	if err != nil {
		return codeOwners, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Parse the line: pattern owner1 owner2 ...
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}

		pattern := parts[0]
		owners := parts[1:]

		// Clean up owners (remove @ prefix if present)
		for i, owner := range owners {
			owners[i] = strings.TrimPrefix(owner, "@")
		}

		codeOwners = append(codeOwners, &CodeOwner{
			Pattern: pattern,
			Owners:  owners,
		})
	}

	return codeOwners, scanner.Err()
}

// FindCodeOwnersForFiles finds code owners for specific files
func FindCodeOwnersForFiles(codeOwners []*CodeOwner, files []string) []string {
	ownerSet := make(map[string]bool)
	var owners []string

	for _, file := range files {
		for _, owner := range codeOwners {
			if matchesPattern(owner.Pattern, file) {
				for _, ownerName := range owner.Owners {
					if !ownerSet[ownerName] {
						ownerSet[ownerName] = true
						owners = append(owners, ownerName)
					}
				}
			}
		}
	}

	return owners
}

// matchesPattern checks if a file matches a CODEOWNERS pattern
func matchesPattern(pattern, file string) bool {
	// Handle special patterns
	if pattern == "*" {
		return true
	}

	// Convert CODEOWNERS pattern to regex
	regexPattern := codeownersPatternToRegex(pattern)
	matched, err := regexp.MatchString(regexPattern, file)
	if err != nil {
		// If regex fails, fall back to simple prefix/suffix matching
		if strings.HasSuffix(pattern, "*") {
			prefix := strings.TrimSuffix(pattern, "*")
			return strings.HasPrefix(file, prefix)
		}
		if strings.HasPrefix(pattern, "*") {
			suffix := strings.TrimPrefix(pattern, "*")
			return strings.HasSuffix(file, suffix)
		}
		return file == pattern
	}
	return matched
}

// codeownersPatternToRegex converts a CODEOWNERS pattern to regex
func codeownersPatternToRegex(pattern string) string {
	// Escape special regex characters except * and ?
	escaped := regexp.QuoteMeta(pattern)
	
	// Replace escaped wildcards with regex equivalents
	escaped = strings.ReplaceAll(escaped, "\\*", ".*")
	escaped = strings.ReplaceAll(escaped, "\\?", ".")
	
	// Handle directory patterns
	if strings.HasSuffix(pattern, "/") {
		escaped = "^" + escaped + ".*"
	} else if strings.HasPrefix(pattern, "/") {
		escaped = "^" + escaped[1:] + "$"
	} else {
		escaped = "^.*" + escaped + "$"
	}
	
	return escaped
}

// GetChangedFiles gets the list of changed files in a PR
func GetChangedFiles(ctx *context.TeaContext, prIndex int64) ([]string, error) {
	client := ctx.Login.Client()
	
	// Get PR diff files
	files, _, err := client.ListPullRequestFiles(ctx.Owner, ctx.Repo, prIndex, gitea.ListPullRequestFilesOptions{})
	if err != nil {
		return nil, err
	}

	var changedFiles []string
	for _, file := range files {
		changedFiles = append(changedFiles, file.Filename)
	}

	return changedFiles, nil
}

// AssignReviewers assigns reviewers to a PR based on CODEOWNERS and configuration
func AssignReviewers(ctx *context.TeaContext, prIndex int64, config *ReviewAssignmentConfig) error {
	client := ctx.Login.Client()
	
	var reviewers []string
	
	if config.UseCodeOwners {
		// Get changed files
		changedFiles, err := GetChangedFiles(ctx, prIndex)
		if err != nil {
			return fmt.Errorf("failed to get changed files: %v", err)
		}
		
		// Load CODEOWNERS
		codeOwners, err := LoadCodeOwners(ctx)
		if err != nil {
			return fmt.Errorf("failed to load CODEOWNERS: %v", err)
		}
		
		// Find code owners for changed files
		if len(codeOwners) > 0 {
			owners := FindCodeOwnersForFiles(codeOwners, changedFiles)
			reviewers = append(reviewers, owners...)
		}
	}
	
	// Add default reviewers if not enough found
	if len(reviewers) < config.RequiredReviewers {
		for _, defaultReviewer := range config.DefaultReviewers {
			// Avoid duplicates
			found := false
			for _, existing := range reviewers {
				if existing == defaultReviewer {
					found = true
					break
				}
			}
			if !found {
				reviewers = append(reviewers, defaultReviewer)
			}
			if len(reviewers) >= config.RequiredReviewers {
				break
			}
		}
	}
	
	// Assign reviewers to the PR
	if len(reviewers) > 0 || len(config.TeamReviewers) > 0 {
		_, err := client.CreateReviewRequests(ctx.Owner, ctx.Repo, prIndex, gitea.PullReviewRequestOptions{
			Reviewers:     reviewers,
			TeamReviewers: config.TeamReviewers,
		})
		if err != nil {
			return fmt.Errorf("failed to assign reviewers: %v", err)
		}
		
		if len(reviewers) > 0 {
			fmt.Printf("Assigned reviewers to PR #%d: %v\n", prIndex, reviewers)
		}
		if len(config.TeamReviewers) > 0 {
			fmt.Printf("Assigned team reviewers to PR #%d: %v\n", prIndex, config.TeamReviewers)
		}
	}
	
	return nil
}

// GetDefaultReviewAssignmentConfig returns a default configuration
func GetDefaultReviewAssignmentConfig() *ReviewAssignmentConfig {
	return &ReviewAssignmentConfig{
		EnableAutoAssignment: true,
		RequiredReviewers:    1,
		UseCodeOwners:        true,
		DefaultReviewers:     []string{},
		TeamReviewers:        []string{},
	}
}