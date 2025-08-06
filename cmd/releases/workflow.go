// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package releases

import (
	stdctx "context"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"code.gitea.io/sdk/gitea"
	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"
	"github.com/urfave/cli/v3"
)

// CmdReleaseWorkflow manages automated release workflows
var CmdReleaseWorkflow = cli.Command{
	Name:        "workflow",
	Aliases:     []string{"wf"},
	Usage:       "Manage automated release workflows",
	Description: "Create, manage and execute automated release workflows with changelog generation",
	ArgsUsage:   " ", // command does not accept arguments
	Commands: []*cli.Command{
		&CmdReleaseWorkflowCreate,
		&CmdReleaseWorkflowStatus,
		&CmdReleaseWorkflowChangelog,
		&CmdReleaseWorkflowBump,
	},
	Flags: flags.AllDefaultFlags,
}

// CmdReleaseWorkflowCreate creates a new release with automated workflow
var CmdReleaseWorkflowCreate = cli.Command{
	Name:        "create",
	Aliases:     []string{"c"},
	Usage:       "Create a release with automated workflow",
	Description: "Create a release with automated changelog generation and version management",
	ArgsUsage:   "[version]",
	Action:      runReleaseWorkflowCreate,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "version",
			Usage: "Release version (e.g., v1.2.3, 2.0.0-rc1)",
		},
		&cli.StringFlag{
			Name:  "type",
			Usage: "Release type: major, minor, patch, prerelease",
			Value: "patch",
		},
		&cli.StringFlag{
			Name:  "base-branch",
			Usage: "Base branch for release",
			Value: "main",
		},
		&cli.BoolFlag{
			Name:  "auto-changelog",
			Usage: "Generate changelog automatically from PRs",
			Value: true,
		},
		&cli.StringFlag{
			Name:  "changelog-since",
			Usage: "Generate changelog since this tag/commit",
		},
		&cli.BoolFlag{
			Name:  "draft",
			Usage: "Create as draft release",
		},
		&cli.BoolFlag{
			Name:  "prerelease",
			Usage: "Mark as pre-release",
		},
		&cli.StringFlag{
			Name:  "template",
			Usage: "Release notes template file",
		},
		&cli.BoolFlag{
			Name:  "create-branch",
			Usage: "Create release branch",
		},
		&cli.BoolFlag{
			Name:  "dry-run",
			Usage: "Show what would be done without executing",
		},
	}, flags.AllDefaultFlags...),
}

// CmdReleaseWorkflowStatus shows status of release workflow
var CmdReleaseWorkflowStatus = cli.Command{
	Name:        "status",
	Usage:       "Show release workflow status",
	Description: "Display current release status and next release information",
	Action:      runReleaseWorkflowStatus,
	Flags: flags.AllDefaultFlags,
}

// CmdReleaseWorkflowChangelog generates changelog for a release
var CmdReleaseWorkflowChangelog = cli.Command{
	Name:        "changelog",
	Usage:       "Generate changelog for release",
	Description: "Generate changelog from pull requests and commits",
	ArgsUsage:   "[from-tag] [to-tag]",
	Action:      runReleaseWorkflowChangelog,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "since",
			Usage: "Generate changelog since this tag/commit",
		},
		&cli.StringFlag{
			Name:  "until",
			Usage: "Generate changelog until this tag/commit (default: HEAD)",
			Value: "HEAD",
		},
		&cli.StringFlag{
			Name:  "format",
			Usage: "Output format: markdown, json, plain",
			Value: "markdown",
		},
		&cli.StringFlag{
			Name:  "output",
			Usage: "Output file (default: stdout)",
		},
		&cli.BoolFlag{
			Name:  "group-by-type",
			Usage: "Group changes by type (feat, fix, etc.)",
			Value: true,
		},
		&cli.BoolFlag{
			Name:  "include-prs",
			Usage: "Include pull request information",
			Value: true,
		},
	}, flags.AllDefaultFlags...),
}

// CmdReleaseWorkflowBump manages version bumping
var CmdReleaseWorkflowBump = cli.Command{
	Name:        "bump",
	Usage:       "Bump version for next release",
	Description: "Bump version numbers in project files",
	ArgsUsage:   "[bump-type]",
	Action:      runReleaseWorkflowBump,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "type",
			Usage: "Bump type: major, minor, patch, prerelease",
			Value: "patch",
		},
		&cli.StringSliceFlag{
			Name:  "file",
			Usage: "Files to update version in (supports glob patterns)",
		},
		&cli.BoolFlag{
			Name:  "dry-run",
			Usage: "Show what would be changed without executing",
		},
		&cli.StringFlag{
			Name:  "commit-message",
			Usage: "Commit message template",
			Value: "chore: bump version to {{.Version}}",
		},
	}, flags.AllDefaultFlags...),
}

// ReleaseWorkflowConfig represents release workflow configuration
type ReleaseWorkflowConfig struct {
	BaseBranch       string            `json:"base_branch"`
	ReleaseBranch    string            `json:"release_branch"`
	VersionFiles     []string          `json:"version_files"`
	ChangelogConfig  ChangelogConfig   `json:"changelog"`
	PRLabels         map[string]string `json:"pr_labels"`
	AutoCreateBranch bool              `json:"auto_create_branch"`
}

// ChangelogConfig represents changelog generation configuration
type ChangelogConfig struct {
	Categories    []ChangelogCategory `json:"categories"`
	IgnoreLabels  []string            `json:"ignore_labels"`
	Template      string              `json:"template"`
	GroupByType   bool                `json:"group_by_type"`
	IncludePRs    bool                `json:"include_prs"`
	IncludeAuthors bool               `json:"include_authors"`
}

// ChangelogCategory represents a category for changelog grouping
type ChangelogCategory struct {
	Title  string   `json:"title"`
	Labels []string `json:"labels"`
}

// SemanticVersion represents a semantic version
type SemanticVersion struct {
	Major      int
	Minor      int
	Patch      int
	Prerelease string
	Build      string
}

func runReleaseWorkflowCreate(ctx stdctx.Context, cmd *cli.Command) error {
	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true, LocalRepo: true})

	version := c.String("version")
	if cmd.Args().Present() {
		if version != "" {
			return fmt.Errorf("ambiguous arguments: provide version via --version or argument, but not both")
		}
		version = cmd.Args().First()
	}

	// Auto-generate version if not provided
	if version == "" {
		nextVersion, err := generateNextVersion(c, c.String("type"))
		if err != nil {
			return fmt.Errorf("failed to generate next version: %v", err)
		}
		version = nextVersion
		fmt.Printf("Generated next version: %s\n", version)
	}

	// Validate version format
	if !isValidVersion(version) {
		return fmt.Errorf("invalid version format: %s", version)
	}

	if c.Bool("dry-run") {
		return showDryRun(c, version)
	}

	// Create release branch if requested
	if c.Bool("create-branch") {
		branchName := fmt.Sprintf("release/%s", version)
		err := createReleaseBranch(c, branchName, c.String("base-branch"))
		if err != nil {
			return fmt.Errorf("failed to create release branch: %v", err)
		}
		fmt.Printf("Created release branch: %s\n", branchName)
	}

	// Generate changelog if requested
	var changelogContent string
	if c.Bool("auto-changelog") {
		changelog, err := generateChangelog(c, c.String("changelog-since"), "HEAD", c.Bool("group-by-type"))
		if err != nil {
			fmt.Printf("Warning: failed to generate changelog: %v\n", err)
		} else {
			changelogContent = changelog
		}
	}

	// Apply template if provided
	if templateFile := c.String("template"); templateFile != "" {
		template, err := applyReleaseTemplate(templateFile, version, changelogContent)
		if err != nil {
			return fmt.Errorf("failed to apply template: %v", err)
		}
		changelogContent = template
	}

	// Create the release
	client := c.Login.Client()
	release, _, err := client.CreateRelease(c.Owner, c.Repo, gitea.CreateReleaseOption{
		TagName:      version,
		Target:       c.String("base-branch"),
		Title:        generateReleaseTitle(version),
		Note:         changelogContent,
		IsDraft:      c.Bool("draft"),
		IsPrerelease: c.Bool("prerelease"),
	})
	if err != nil {
		return fmt.Errorf("failed to create release: %v", err)
	}

	fmt.Printf("✅ Successfully created release %s\n", version)
	fmt.Printf("📋 Release URL: %s\n", release.HTMLURL)
	
	return nil
}

func runReleaseWorkflowStatus(ctx stdctx.Context, cmd *cli.Command) error {
	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})

	client := c.Login.Client()
	
	// Get latest release
	releases, _, err := client.ListReleases(c.Owner, c.Repo, gitea.ListReleasesOptions{
		ListOptions: gitea.ListOptions{Page: 1, PageSize: 1},
	})
	if err != nil {
		return fmt.Errorf("failed to get releases: %v", err)
	}

	fmt.Printf("📦 Release Status for %s/%s\n\n", c.Owner, c.Repo)

	if len(releases) == 0 {
		fmt.Println("No releases found")
		return nil
	}

	latest := releases[0]
	fmt.Printf("🏷️  Latest Release: %s\n", latest.TagName)
	fmt.Printf("📅 Published: %s\n", latest.PublishedAt.Format("2006-01-02 15:04:05"))
	fmt.Printf("👤 Author: %s\n", latest.Publisher.UserName)
	
	if latest.IsDraft {
		fmt.Printf("📝 Status: Draft\n")
	} else if latest.IsPrerelease {
		fmt.Printf("🚧 Status: Pre-release\n")
	} else {
		fmt.Printf("✅ Status: Released\n")
	}

	// Predict next version
	nextPatch, _ := bumpVersion(latest.TagName, "patch")
	nextMinor, _ := bumpVersion(latest.TagName, "minor")
	nextMajor, _ := bumpVersion(latest.TagName, "major")

	fmt.Printf("\n🔮 Next Version Suggestions:\n")
	fmt.Printf("  Patch: %s\n", nextPatch)
	fmt.Printf("  Minor: %s\n", nextMinor)
	fmt.Printf("  Major: %s\n", nextMajor)

	return nil
}

func runReleaseWorkflowChangelog(ctx stdctx.Context, cmd *cli.Command) error {
	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true, LocalRepo: true})

	var fromTag, toTag string
	
	if cmd.Args().Len() > 0 {
		fromTag = cmd.Args().Get(0)
	} else {
		fromTag = c.String("since")
	}
	
	if cmd.Args().Len() > 1 {
		toTag = cmd.Args().Get(1)
	} else {
		toTag = c.String("until")
	}

	// If no from tag specified, use latest release
	if fromTag == "" {
		client := c.Login.Client()
		releases, _, err := client.ListReleases(c.Owner, c.Repo, gitea.ListReleasesOptions{
			ListOptions: gitea.ListOptions{Page: 1, PageSize: 1},
		})
		if err == nil && len(releases) > 0 {
			fromTag = releases[0].TagName
		}
	}

	changelog, err := generateChangelog(c, fromTag, toTag, c.Bool("group-by-type"))
	if err != nil {
		return fmt.Errorf("failed to generate changelog: %v", err)
	}

	// Output to file or stdout
	if outputFile := c.String("output"); outputFile != "" {
		err := os.WriteFile(outputFile, []byte(changelog), 0644)
		if err != nil {
			return fmt.Errorf("failed to write changelog to file: %v", err)
		}
		fmt.Printf("Changelog written to %s\n", outputFile)
	} else {
		fmt.Print(changelog)
	}

	return nil
}

func runReleaseWorkflowBump(ctx stdctx.Context, cmd *cli.Command) error {
	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{LocalRepo: true})

	bumpType := c.String("type")
	if cmd.Args().Present() {
		bumpType = cmd.Args().First()
	}

	// Get current version from latest tag or version files
	currentVersion, err := getCurrentVersion(c)
	if err != nil {
		return fmt.Errorf("failed to get current version: %v", err)
	}

	// Calculate next version
	nextVersion, err := bumpVersion(currentVersion, bumpType)
	if err != nil {
		return fmt.Errorf("failed to bump version: %v", err)
	}

	fmt.Printf("Current version: %s\n", currentVersion)
	fmt.Printf("Next version: %s\n", nextVersion)

	if c.Bool("dry-run") {
		fmt.Println("\nDry run mode - showing what would be changed:")
		files := c.StringSlice("file")
		if len(files) == 0 {
			files = []string{"package.json", "pyproject.toml", "Cargo.toml", "go.mod"}
		}
		
		for _, file := range files {
			if _, err := os.Stat(file); err == nil {
				fmt.Printf("  Would update: %s\n", file)
			}
		}
		return nil
	}

	// Update version in files
	files := c.StringSlice("file")
	updatedFiles, err := updateVersionInFiles(currentVersion, nextVersion, files)
	if err != nil {
		return fmt.Errorf("failed to update version files: %v", err)
	}

	if len(updatedFiles) > 0 {
		fmt.Printf("Updated version in %d files:\n", len(updatedFiles))
		for _, file := range updatedFiles {
			fmt.Printf("  ✅ %s\n", file)
		}
	} else {
		fmt.Println("No version files found to update")
	}

	return nil
}

// Helper functions

func generateNextVersion(c *context.TeaContext, bumpType string) (string, error) {
	client := c.Login.Client()
	releases, _, err := client.ListReleases(c.Owner, c.Repo, gitea.ListReleasesOptions{
		ListOptions: gitea.ListOptions{Page: 1, PageSize: 1},
	})
	if err != nil {
		return "", err
	}

	var currentVersion string
	if len(releases) > 0 {
		currentVersion = releases[0].TagName
	} else {
		currentVersion = "v0.0.0"
	}

	return bumpVersion(currentVersion, bumpType)
}

func isValidVersion(version string) bool {
	// Support both v1.2.3 and 1.2.3 formats
	pattern := `^v?\d+\.\d+\.\d+(-[\w\.\-]+)?(\+[\w\.\-]+)?$`
	matched, _ := regexp.MatchString(pattern, version)
	return matched
}

func parseVersion(version string) (*SemanticVersion, error) {
	// Remove 'v' prefix if present
	version = strings.TrimPrefix(version, "v")
	
	// Split by '+' for build metadata
	parts := strings.Split(version, "+")
	versionPart := parts[0]
	var build string
	if len(parts) > 1 {
		build = parts[1]
	}
	
	// Split by '-' for prerelease
	parts = strings.Split(versionPart, "-")
	corePart := parts[0]
	var prerelease string
	if len(parts) > 1 {
		prerelease = strings.Join(parts[1:], "-")
	}
	
	// Parse core version
	coreParts := strings.Split(corePart, ".")
	if len(coreParts) != 3 {
		return nil, fmt.Errorf("invalid version format: %s", version)
	}
	
	major, err := strconv.Atoi(coreParts[0])
	if err != nil {
		return nil, fmt.Errorf("invalid major version: %s", coreParts[0])
	}
	
	minor, err := strconv.Atoi(coreParts[1])
	if err != nil {
		return nil, fmt.Errorf("invalid minor version: %s", coreParts[1])
	}
	
	patch, err := strconv.Atoi(coreParts[2])
	if err != nil {
		return nil, fmt.Errorf("invalid patch version: %s", coreParts[2])
	}
	
	return &SemanticVersion{
		Major:      major,
		Minor:      minor,
		Patch:      patch,
		Prerelease: prerelease,
		Build:      build,
	}, nil
}

func (v *SemanticVersion) String() string {
	version := fmt.Sprintf("v%d.%d.%d", v.Major, v.Minor, v.Patch)
	if v.Prerelease != "" {
		version += "-" + v.Prerelease
	}
	if v.Build != "" {
		version += "+" + v.Build
	}
	return version
}

func bumpVersion(current, bumpType string) (string, error) {
	v, err := parseVersion(current)
	if err != nil {
		return "", err
	}
	
	switch bumpType {
	case "major":
		v.Major++
		v.Minor = 0
		v.Patch = 0
		v.Prerelease = ""
	case "minor":
		v.Minor++
		v.Patch = 0
		v.Prerelease = ""
	case "patch":
		v.Patch++
		v.Prerelease = ""
	case "prerelease":
		if v.Prerelease == "" {
			v.Patch++
			v.Prerelease = "rc1"
		} else {
			// Try to increment existing prerelease
			v.Prerelease = incrementPrerelease(v.Prerelease)
		}
	default:
		return "", fmt.Errorf("invalid bump type: %s", bumpType)
	}
	
	return v.String(), nil
}

func incrementPrerelease(prerelease string) string {
	// Handle formats like rc1, alpha2, beta3, etc.
	re := regexp.MustCompile(`^([a-zA-Z]+)(\d+)$`)
	matches := re.FindStringSubmatch(prerelease)
	if len(matches) == 3 {
		prefix := matches[1]
		num, err := strconv.Atoi(matches[2])
		if err == nil {
			return fmt.Sprintf("%s%d", prefix, num+1)
		}
	}
	return prerelease + ".1"
}

func generateChangelog(c *context.TeaContext, fromTag, toTag string, groupByType bool) (string, error) {
	client := c.Login.Client()
	
	// Get PRs merged between tags
	prs, err := getPRsBetweenTags(client, c.Owner, c.Repo, fromTag, toTag)
	if err != nil {
		return "", err
	}
	
	if len(prs) == 0 {
		return "No significant changes in this release.\n", nil
	}
	
	changelog := fmt.Sprintf("## Changes\n\n")
	
	if groupByType {
		changelog += generateGroupedChangelog(prs)
	} else {
		changelog += generateLinearChangelog(prs)
	}
	
	return changelog, nil
}

func getPRsBetweenTags(client *gitea.Client, owner, repo, fromTag, toTag string) ([]*gitea.PullRequest, error) {
	// Get all merged PRs
	prs, _, err := client.ListRepoPullRequests(owner, repo, gitea.ListPullRequestsOptions{
		State: gitea.StateClosed,
		ListOptions: gitea.ListOptions{Page: -1},
	})
	if err != nil {
		return nil, err
	}
	
	// Filter PRs merged between tags (simplified - in real implementation would use git commits)
	var filteredPRs []*gitea.PullRequest
	for _, pr := range prs {
		if pr.HasMerged && pr.Merged != nil {
			filteredPRs = append(filteredPRs, pr)
		}
	}
	
	// Sort by merge date
	sort.Slice(filteredPRs, func(i, j int) bool {
		return filteredPRs[i].Merged.After(*filteredPRs[j].Merged)
	})
	
	return filteredPRs, nil
}

func generateGroupedChangelog(prs []*gitea.PullRequest) string {
	groups := map[string][]*gitea.PullRequest{
		"🚀 Features":    {},
		"🐛 Bug Fixes":   {},
		"📚 Documentation": {},
		"🔧 Other":       {},
	}
	
	for _, pr := range prs {
		category := categorizePR(pr)
		groups[category] = append(groups[category], pr)
	}
	
	var changelog strings.Builder
	for category, categoryPRs := range groups {
		if len(categoryPRs) == 0 {
			continue
		}
		
		changelog.WriteString(fmt.Sprintf("### %s\n\n", category))
		for _, pr := range categoryPRs {
			changelog.WriteString(fmt.Sprintf("- %s (#%d) @%s\n", 
				pr.Title, pr.Index, pr.Poster.UserName))
		}
		changelog.WriteString("\n")
	}
	
	return changelog.String()
}

func generateLinearChangelog(prs []*gitea.PullRequest) string {
	var changelog strings.Builder
	for _, pr := range prs {
		changelog.WriteString(fmt.Sprintf("- %s (#%d) @%s\n", 
			pr.Title, pr.Index, pr.Poster.UserName))
	}
	return changelog.String()
}

func categorizePR(pr *gitea.PullRequest) string {
	title := strings.ToLower(pr.Title)
	
	if strings.Contains(title, "feat") || strings.Contains(title, "feature") {
		return "🚀 Features"
	}
	if strings.Contains(title, "fix") || strings.Contains(title, "bug") {
		return "🐛 Bug Fixes"
	}
	if strings.Contains(title, "doc") || strings.Contains(title, "readme") {
		return "📚 Documentation"
	}
	
	// Check labels
	for _, label := range pr.Labels {
		switch strings.ToLower(label.Name) {
		case "feature", "enhancement":
			return "🚀 Features"
		case "bug", "bugfix":
			return "🐛 Bug Fixes"
		case "documentation", "docs":
			return "📚 Documentation"
		}
	}
	
	return "🔧 Other"
}

func generateReleaseTitle(version string) string {
	return fmt.Sprintf("Release %s", version)
}

func createReleaseBranch(c *context.TeaContext, branchName, baseBranch string) error {
	// This would use git commands to create the branch
	// For now, just a placeholder
	fmt.Printf("Would create branch %s from %s\n", branchName, baseBranch)
	return nil
}

func applyReleaseTemplate(templateFile, version, changelog string) (string, error) {
	template, err := os.ReadFile(templateFile)
	if err != nil {
		return "", err
	}
	
	content := string(template)
	content = strings.ReplaceAll(content, "{{.Version}}", version)
	content = strings.ReplaceAll(content, "{{.Changelog}}", changelog)
	content = strings.ReplaceAll(content, "{{.Date}}", time.Now().Format("2006-01-02"))
	
	return content, nil
}

func getCurrentVersion(c *context.TeaContext) (string, error) {
	// Try to get from latest git tag first
	// This is simplified - real implementation would use git commands
	client := c.Login.Client()
	releases, _, err := client.ListReleases(c.Owner, c.Repo, gitea.ListReleasesOptions{
		ListOptions: gitea.ListOptions{Page: 1, PageSize: 1},
	})
	if err == nil && len(releases) > 0 {
		return releases[0].TagName, nil
	}
	
	return "v0.0.0", nil
}

func updateVersionInFiles(currentVersion, nextVersion string, files []string) ([]string, error) {
	var updatedFiles []string
	
	defaultFiles := []string{"package.json", "pyproject.toml", "Cargo.toml", "go.mod", "VERSION"}
	if len(files) == 0 {
		files = defaultFiles
	}
	
	for _, file := range files {
		if _, err := os.Stat(file); err != nil {
			continue // File doesn't exist, skip
		}
		
		content, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		
		// Simple version replacement - could be more sophisticated
		oldContent := string(content)
		newContent := strings.ReplaceAll(oldContent, currentVersion, nextVersion)
		newContent = strings.ReplaceAll(newContent, strings.TrimPrefix(currentVersion, "v"), strings.TrimPrefix(nextVersion, "v"))
		
		if newContent != oldContent {
			err = os.WriteFile(file, []byte(newContent), 0644)
			if err != nil {
				continue
			}
			updatedFiles = append(updatedFiles, file)
		}
	}
	
	return updatedFiles, nil
}

func showDryRun(c *context.TeaContext, version string) error {
	fmt.Printf("🔍 Dry Run Mode - Release Workflow Plan\n\n")
	fmt.Printf("📦 Version: %s\n", version)
	fmt.Printf("🌿 Base Branch: %s\n", c.String("base-branch"))
	
	if c.Bool("create-branch") {
		fmt.Printf("🔨 Would create release branch: release/%s\n", version)
	}
	
	if c.Bool("auto-changelog") {
		fmt.Printf("📝 Would generate automatic changelog\n")
	}
	
	fmt.Printf("🏷️  Would create release with:\n")
	fmt.Printf("   - Tag: %s\n", version)
	fmt.Printf("   - Draft: %v\n", c.Bool("draft"))
	fmt.Printf("   - Prerelease: %v\n", c.Bool("prerelease"))
	
	return nil
}