// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package task

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"code.gitea.io/sdk/gitea"
	"code.gitea.io/tea/modules/context"
	"gopkg.in/yaml.v3"
)

// PRTemplate represents a pull request template
type PRTemplate struct {
	Name        string
	About       string
	Title       string
	Labels      []string
	Assignees   []string
	Body        string
	FilePath    string
	DisplayName string
}

// PRTemplateMetadata represents the YAML frontmatter of a PR template
type PRTemplateMetadata struct {
	Name      string   `yaml:"name"`
	About     string   `yaml:"about"`
	Title     string   `yaml:"title"`
	Labels    []string `yaml:"labels"`
	Assignees []string `yaml:"assignees"`
}

var prTemplatePaths = []string{
	".gitea/pull_request_template.md",
	".gitea/PULL_REQUEST_TEMPLATE.md",
	".github/pull_request_template.md",
	".github/PULL_REQUEST_TEMPLATE.md",
	"pull_request_template.md",
	"PULL_REQUEST_TEMPLATE.md",
	"docs/pull_request_template.md",
	"docs/PULL_REQUEST_TEMPLATE.md",
}

var prTemplateDirectories = []string{
	".gitea/pull_request_template/",
	".gitea/PULL_REQUEST_TEMPLATE/",
	".github/pull_request_template/",
	".github/PULL_REQUEST_TEMPLATE/",
}

// FindPRTemplates searches for PR templates in the repository
func FindPRTemplates(ctx *context.TeaContext) ([]*PRTemplate, error) {
	var templates []*PRTemplate

	if ctx.LocalRepo == nil {
		return templates, nil
	}

	// Get repository working directory
	worktree, err := ctx.LocalRepo.Repository.Worktree()
	if err != nil {
		return templates, err
	}
	repoPath := worktree.Filesystem.Root()

	// Check for single template files
	for _, templatePath := range prTemplatePaths {
		fullPath := filepath.Join(repoPath, templatePath)
		if template, err := loadPRTemplate(fullPath); err == nil && template != nil {
			templates = append(templates, template)
		}
	}

	// Check for template directories
	for _, templateDir := range prTemplateDirectories {
		fullDirPath := filepath.Join(repoPath, templateDir)
		if dirTemplates, err := loadPRTemplatesFromDir(fullDirPath); err == nil {
			templates = append(templates, dirTemplates...)
		}
	}

	return templates, nil
}

// loadPRTemplate loads a single PR template file
func loadPRTemplate(filePath string) (*PRTemplate, error) {
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, err
	}

	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	template := &PRTemplate{
		FilePath:    filePath,
		DisplayName: filepath.Base(filePath),
	}

	scanner := bufio.NewScanner(file)
	var frontmatterContent strings.Builder
	var bodyContent strings.Builder
	inFrontmatter := false
	frontmatterEnded := false

	for scanner.Scan() {
		line := scanner.Text()

		if line == "---" {
			if !inFrontmatter {
				inFrontmatter = true
				continue
			} else {
				frontmatterEnded = true
				continue
			}
		}

		if inFrontmatter && !frontmatterEnded {
			frontmatterContent.WriteString(line + "\n")
		} else if frontmatterEnded {
			bodyContent.WriteString(line + "\n")
		} else {
			// No frontmatter, treat as body
			bodyContent.WriteString(line + "\n")
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	// Parse frontmatter if present
	if frontmatterContent.Len() > 0 {
		var metadata PRTemplateMetadata
		if err := yaml.Unmarshal([]byte(frontmatterContent.String()), &metadata); err == nil {
			template.Name = metadata.Name
			template.About = metadata.About
			template.Title = metadata.Title
			template.Labels = metadata.Labels
			template.Assignees = metadata.Assignees
		}
	}

	template.Body = strings.TrimSpace(bodyContent.String())

	// Use filename as name if not specified in frontmatter
	if template.Name == "" {
		name := filepath.Base(filePath)
		name = strings.TrimSuffix(name, filepath.Ext(name))
		template.Name = strings.ReplaceAll(name, "_", " ")
		template.Name = strings.Title(strings.ToLower(template.Name))
	}

	return template, nil
}

// loadPRTemplatesFromDir loads all PR templates from a directory
func loadPRTemplatesFromDir(dirPath string) ([]*PRTemplate, error) {
	var templates []*PRTemplate

	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		return templates, err
	}

	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return templates, err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		if strings.HasSuffix(strings.ToLower(entry.Name()), ".md") {
			fullPath := filepath.Join(dirPath, entry.Name())
			if template, err := loadPRTemplate(fullPath); err == nil && template != nil {
				templates = append(templates, template)
			}
		}
	}

	return templates, nil
}

// SelectPRTemplate allows the user to select from available templates
func SelectPRTemplate(templates []*PRTemplate) *PRTemplate {
	if len(templates) == 0 {
		return nil
	}

	if len(templates) == 1 {
		return templates[0]
	}

	fmt.Printf("Multiple PR templates found:\n")
	for i, template := range templates {
		about := template.About
		if about == "" {
			about = "No description available"
		}
		fmt.Printf("%d. %s - %s\n", i+1, template.Name, about)
	}
	fmt.Printf("%d. None (empty PR)\n", len(templates)+1)

	fmt.Printf("Select template (1-%d): ", len(templates)+1)
	var choice int
	if _, err := fmt.Scanf("%d", &choice); err != nil {
		return nil
	}

	if choice < 1 || choice > len(templates)+1 {
		return nil
	}

	if choice == len(templates)+1 {
		return nil
	}

	return templates[choice-1]
}

// ApplyPRTemplate applies a template to the PR options
func ApplyPRTemplate(template *PRTemplate, opts *gitea.CreateIssueOption, ctx *context.TeaContext) error {
	if template == nil {
		return nil
	}

	// Apply template body if no body is set
	if opts.Body == "" {
		opts.Body = template.Body
	}

	// Apply template title if no title is set
	if opts.Title == "" && template.Title != "" {
		opts.Title = template.Title
	}

	// Resolve template labels to IDs and merge with existing labels
	if len(template.Labels) > 0 {
		client := ctx.Login.Client()
		
		// Convert existing label IDs to a set for deduplication
		labelSet := make(map[int64]bool)
		for _, labelID := range opts.Labels {
			labelSet[labelID] = true
		}
		
		// Resolve template label names to IDs
		resolvedLabels, err := ResolveLabelNames(client, ctx.Owner, ctx.Repo, template.Labels)
		if err != nil {
			return fmt.Errorf("failed to resolve template labels: %v", err)
		}
		
		// Add resolved labels to the set
		for _, labelID := range resolvedLabels {
			if !labelSet[labelID] {
				opts.Labels = append(opts.Labels, labelID)
			}
		}
	}

	// Merge template assignees with existing assignees
	if len(template.Assignees) > 0 {
		assigneeMap := make(map[string]bool)
		for _, assignee := range opts.Assignees {
			assigneeMap[assignee] = true
		}
		for _, assignee := range template.Assignees {
			if !assigneeMap[assignee] {
				opts.Assignees = append(opts.Assignees, assignee)
			}
		}
	}
	
	return nil
}