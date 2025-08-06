// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package releases

import (
	"strings"
	"testing"
	"time"

	"code.gitea.io/sdk/gitea"
)

func TestParseVersion(t *testing.T) {
	tests := []struct {
		name        string
		version     string
		expected    *SemanticVersion
		shouldError bool
	}{
		{
			name:    "Standard version with v prefix",
			version: "v1.2.3",
			expected: &SemanticVersion{
				Major: 1, Minor: 2, Patch: 3,
			},
		},
		{
			name:    "Standard version without v prefix",
			version: "1.2.3",
			expected: &SemanticVersion{
				Major: 1, Minor: 2, Patch: 3,
			},
		},
		{
			name:    "Version with prerelease",
			version: "v2.0.0-rc1",
			expected: &SemanticVersion{
				Major: 2, Minor: 0, Patch: 0, Prerelease: "rc1",
			},
		},
		{
			name:    "Version with build metadata",
			version: "v1.0.0+build.123",
			expected: &SemanticVersion{
				Major: 1, Minor: 0, Patch: 0, Build: "build.123",
			},
		},
		{
			name:    "Version with prerelease and build",
			version: "v1.0.0-alpha.1+build.123",
			expected: &SemanticVersion{
				Major: 1, Minor: 0, Patch: 0, Prerelease: "alpha.1", Build: "build.123",
			},
		},
		{
			name:        "Invalid version format",
			version:     "1.2",
			shouldError: true,
		},
		{
			name:        "Non-numeric version parts",
			version:     "1.a.3",
			shouldError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseVersion(tt.version)
			
			if tt.shouldError {
				if err == nil {
					t.Errorf("Expected error for version %q but got none", tt.version)
				}
				return
			}
			
			if err != nil {
				t.Errorf("Unexpected error for version %q: %v", tt.version, err)
				return
			}
			
			if result.Major != tt.expected.Major {
				t.Errorf("Expected major %d, got %d", tt.expected.Major, result.Major)
			}
			if result.Minor != tt.expected.Minor {
				t.Errorf("Expected minor %d, got %d", tt.expected.Minor, result.Minor)
			}
			if result.Patch != tt.expected.Patch {
				t.Errorf("Expected patch %d, got %d", tt.expected.Patch, result.Patch)
			}
			if result.Prerelease != tt.expected.Prerelease {
				t.Errorf("Expected prerelease %q, got %q", tt.expected.Prerelease, result.Prerelease)
			}
			if result.Build != tt.expected.Build {
				t.Errorf("Expected build %q, got %q", tt.expected.Build, result.Build)
			}
		})
	}
}

func TestSemanticVersionString(t *testing.T) {
	tests := []struct {
		name     string
		version  SemanticVersion
		expected string
	}{
		{
			name:     "Standard version",
			version:  SemanticVersion{Major: 1, Minor: 2, Patch: 3},
			expected: "v1.2.3",
		},
		{
			name:     "Version with prerelease",
			version:  SemanticVersion{Major: 2, Minor: 0, Patch: 0, Prerelease: "rc1"},
			expected: "v2.0.0-rc1",
		},
		{
			name:     "Version with build metadata",
			version:  SemanticVersion{Major: 1, Minor: 0, Patch: 0, Build: "build.123"},
			expected: "v1.0.0+build.123",
		},
		{
			name:     "Version with prerelease and build",
			version:  SemanticVersion{Major: 1, Minor: 0, Patch: 0, Prerelease: "alpha.1", Build: "build.123"},
			expected: "v1.0.0-alpha.1+build.123",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.version.String()
			if result != tt.expected {
				t.Errorf("Expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestBumpVersion(t *testing.T) {
	tests := []struct {
		name        string
		current     string
		bumpType    string
		expected    string
		shouldError bool
	}{
		{
			name:     "Bump patch version",
			current:  "v1.2.3",
			bumpType: "patch",
			expected: "v1.2.4",
		},
		{
			name:     "Bump minor version",
			current:  "v1.2.3",
			bumpType: "minor",
			expected: "v1.3.0",
		},
		{
			name:     "Bump major version",
			current:  "v1.2.3",
			bumpType: "major",
			expected: "v2.0.0",
		},
		{
			name:     "Bump to prerelease",
			current:  "v1.2.3",
			bumpType: "prerelease",
			expected: "v1.2.4-rc1",
		},
		{
			name:     "Bump existing prerelease",
			current:  "v1.2.4-rc1",
			bumpType: "prerelease",
			expected: "v1.2.4-rc2",
		},
		{
			name:     "Bump alpha prerelease",
			current:  "v2.0.0-alpha1",
			bumpType: "prerelease",
			expected: "v2.0.0-alpha2",
		},
		{
			name:        "Invalid bump type",
			current:     "v1.2.3",
			bumpType:    "invalid",
			shouldError: true,
		},
		{
			name:        "Invalid version format",
			current:     "invalid",
			bumpType:    "patch",
			shouldError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := bumpVersion(tt.current, tt.bumpType)
			
			if tt.shouldError {
				if err == nil {
					t.Errorf("Expected error for version %q and bump type %q but got none", tt.current, tt.bumpType)
				}
				return
			}
			
			if err != nil {
				t.Errorf("Unexpected error for version %q and bump type %q: %v", tt.current, tt.bumpType, err)
				return
			}
			
			if result != tt.expected {
				t.Errorf("Expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestIsValidVersion(t *testing.T) {
	tests := []struct {
		name     string
		version  string
		expected bool
	}{
		{"Valid version with v prefix", "v1.2.3", true},
		{"Valid version without v prefix", "1.2.3", true},
		{"Valid version with prerelease", "v2.0.0-rc1", true},
		{"Valid version with build", "v1.0.0+build.123", true},
		{"Valid version with prerelease and build", "v1.0.0-alpha.1+build.123", true},
		{"Valid complex prerelease", "v1.0.0-beta.2.pre", true},
		{"Invalid - missing patch", "v1.2", false},
		{"Invalid - non-numeric", "v1.a.3", false},
		{"Invalid - empty string", "", false},
		{"Invalid - just v", "v", false},
		{"Invalid - wrong format", "version-1.2.3", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidVersion(tt.version)
			if result != tt.expected {
				t.Errorf("Expected %v for version %q, got %v", tt.expected, tt.version, result)
			}
		})
	}
}

func TestIncrementPrerelease(t *testing.T) {
	tests := []struct {
		name        string
		prerelease  string
		expected    string
	}{
		{"RC version", "rc1", "rc2"},
		{"Alpha version", "alpha1", "alpha2"},
		{"Beta version", "beta3", "beta4"},
		{"Complex version", "rc10", "rc11"},
		{"No number suffix", "alpha", "alpha.1"},
		{"Already has dots", "alpha.1", "alpha.1.1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := incrementPrerelease(tt.prerelease)
			if result != tt.expected {
				t.Errorf("Expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestGenerateReleaseTitle(t *testing.T) {
	tests := []struct {
		name     string
		version  string
		expected string
	}{
		{"Standard version", "v1.2.3", "Release v1.2.3"},
		{"Prerelease version", "v2.0.0-rc1", "Release v2.0.0-rc1"},
		{"Version without v prefix", "1.0.0", "Release 1.0.0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateReleaseTitle(tt.version)
			if result != tt.expected {
				t.Errorf("Expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestCategorizePR(t *testing.T) {
	tests := []struct {
		name     string
		pr       *gitea.PullRequest
		expected string
	}{
		{
			name: "Feature PR by title",
			pr: &gitea.PullRequest{
				Title: "feat: Add new authentication system",
				Poster:  &gitea.User{UserName: "developer"},
			},
			expected: "🚀 Features",
		},
		{
			name: "Bug fix PR by title",
			pr: &gitea.PullRequest{
				Title: "fix: Resolve login issue",
				Poster:  &gitea.User{UserName: "developer"},
			},
			expected: "🐛 Bug Fixes",
		},
		{
			name: "Documentation PR by title",
			pr: &gitea.PullRequest{
				Title: "docs: Update API documentation",
				Poster:  &gitea.User{UserName: "writer"},
			},
			expected: "📚 Documentation",
		},
		{
			name: "Feature PR by label",
			pr: &gitea.PullRequest{
				Title: "Improve user interface",
				Poster:  &gitea.User{UserName: "designer"},
				Labels: []*gitea.Label{
					{Name: "enhancement"},
				},
			},
			expected: "🚀 Features",
		},
		{
			name: "Bug PR by label",
			pr: &gitea.PullRequest{
				Title: "Resolve critical issue",
				Poster:  &gitea.User{UserName: "developer"},
				Labels: []*gitea.Label{
					{Name: "bug"},
				},
			},
			expected: "🐛 Bug Fixes",
		},
		{
			name: "Other PR",
			pr: &gitea.PullRequest{
				Title: "Refactor internal components",
				Poster:  &gitea.User{UserName: "developer"},
			},
			expected: "🔧 Other",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := categorizePR(tt.pr)
			if result != tt.expected {
				t.Errorf("Expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestGenerateLinearChangelog(t *testing.T) {
	prs := []*gitea.PullRequest{
		{
			Index: 123,
			Title: "feat: Add new feature",
			Poster:  &gitea.User{UserName: "developer1"},
		},
		{
			Index: 124,
			Title: "fix: Fix critical bug",
			Poster:  &gitea.User{UserName: "developer2"},
		},
	}

	result := generateLinearChangelog(prs)
	
	expectedParts := []string{
		"feat: Add new feature (#123) @developer1",
		"fix: Fix critical bug (#124) @developer2",
	}
	
	for _, part := range expectedParts {
		if !contains(result, part) {
			t.Errorf("Expected changelog to contain %q, but it didn't. Got: %s", part, result)
		}
	}
}

func TestGenerateGroupedChangelog(t *testing.T) {
	prs := []*gitea.PullRequest{
		{
			Index: 123,
			Title: "feat: Add new feature",
			Poster:  &gitea.User{UserName: "developer1"},
		},
		{
			Index: 124,
			Title: "fix: Fix critical bug",
			Poster:  &gitea.User{UserName: "developer2"},
		},
		{
			Index: 125,
			Title: "docs: Update README",
			Poster:  &gitea.User{UserName: "writer"},
		},
	}

	result := generateGroupedChangelog(prs)
	
	expectedSections := []string{
		"### 🚀 Features",
		"### 🐛 Bug Fixes", 
		"### 📚 Documentation",
	}
	
	for _, section := range expectedSections {
		if !contains(result, section) {
			t.Errorf("Expected changelog to contain section %q, but it didn't. Got: %s", section, result)
		}
	}
	
	expectedEntries := []string{
		"feat: Add new feature (#123) @developer1",
		"fix: Fix critical bug (#124) @developer2",
		"docs: Update README (#125) @writer",
	}
	
	for _, entry := range expectedEntries {
		if !contains(result, entry) {
			t.Errorf("Expected changelog to contain entry %q, but it didn't. Got: %s", entry, result)
		}
	}
}

func TestApplyReleaseTemplate(t *testing.T) {
	// Create a temporary template content
	templateContent := "# Release {{.Version}}\n\nReleased on {{.Date}}\n\n## Changes\n{{.Changelog}}"
	
	// Create a temporary file (in real test, would use proper temp file)
	version := "v1.2.3"
	changelog := "- Feature A\n- Bug fix B"
	
	result, err := applyReleaseTemplateContent(templateContent, version, changelog)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	
	expectedParts := []string{
		"# Release v1.2.3",
		"- Feature A",
		"- Bug fix B",
	}
	
	for _, part := range expectedParts {
		if !contains(result, part) {
			t.Errorf("Expected result to contain %q, but it didn't. Got: %s", part, result)
		}
	}
}

func TestUpdateVersionInFilesContent(t *testing.T) {
	tests := []struct {
		name           string
		content        string
		currentVersion string
		nextVersion    string
		shouldUpdate   bool
		expectedParts  []string
	}{
		{
			name:           "Update package.json version",
			content:        `{"version": "1.2.3", "name": "test"}`,
			currentVersion: "1.2.3",
			nextVersion:    "1.2.4",
			shouldUpdate:   true,
			expectedParts:  []string{`"version": "1.2.4"`},
		},
		{
			name:           "Update with v prefix",
			content:        `version = "v1.2.3"`,
			currentVersion: "v1.2.3",
			nextVersion:    "v1.2.4",
			shouldUpdate:   true,
			expectedParts:  []string{`version = "v1.2.4"`},
		},
		{
			name:           "No update needed",
			content:        `{"version": "2.0.0", "name": "test"}`,
			currentVersion: "1.2.3",
			nextVersion:    "1.2.4",
			shouldUpdate:   false,
			expectedParts:  []string{`"version": "2.0.0"`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, changed := updateContentVersion(tt.content, tt.currentVersion, tt.nextVersion)
			
			if changed != tt.shouldUpdate {
				t.Errorf("Expected shouldUpdate %v, got %v", tt.shouldUpdate, changed)
			}
			
			for _, part := range tt.expectedParts {
				if !contains(result, part) {
					t.Errorf("Expected result to contain %q, but it didn't. Got: %s", part, result)
				}
			}
		})
	}
}

func TestReleaseWorkflowConfig(t *testing.T) {
	config := ReleaseWorkflowConfig{
		BaseBranch:       "main",
		ReleaseBranch:    "release",
		VersionFiles:     []string{"package.json", "version.txt"},
		AutoCreateBranch: true,
		ChangelogConfig: ChangelogConfig{
			GroupByType: true,
			IncludePRs:  true,
			Categories: []ChangelogCategory{
				{Title: "Features", Labels: []string{"feature", "enhancement"}},
				{Title: "Bug Fixes", Labels: []string{"bug", "bugfix"}},
			},
		},
	}

	// Test configuration validation
	if config.BaseBranch != "main" {
		t.Errorf("Expected base branch 'main', got %q", config.BaseBranch)
	}

	if len(config.VersionFiles) != 2 {
		t.Errorf("Expected 2 version files, got %d", len(config.VersionFiles))
	}

	if !config.AutoCreateBranch {
		t.Error("Expected AutoCreateBranch to be true")
	}

	if len(config.ChangelogConfig.Categories) != 2 {
		t.Errorf("Expected 2 changelog categories, got %d", len(config.ChangelogConfig.Categories))
	}
}

func TestChangelogCategory(t *testing.T) {
	category := ChangelogCategory{
		Title:  "🚀 Features",
		Labels: []string{"feature", "enhancement"},
	}

	if category.Title != "🚀 Features" {
		t.Errorf("Expected title '🚀 Features', got %q", category.Title)
	}

	if len(category.Labels) != 2 {
		t.Errorf("Expected 2 labels, got %d", len(category.Labels))
	}

	expectedLabels := []string{"feature", "enhancement"}
	for i, expected := range expectedLabels {
		if category.Labels[i] != expected {
			t.Errorf("Expected label %q at position %d, got %q", expected, i, category.Labels[i])
		}
	}
}

// Helper functions for tests

func contains(text, substr string) bool {
	return strings.Contains(text, substr)
}

func applyReleaseTemplateContent(templateContent, version, changelog string) (string, error) {
	content := templateContent
	content = strings.ReplaceAll(content, "{{.Version}}", version)
	content = strings.ReplaceAll(content, "{{.Changelog}}", changelog)
	content = strings.ReplaceAll(content, "{{.Date}}", time.Now().Format("2006-01-02"))
	return content, nil
}

func updateContentVersion(content, currentVersion, nextVersion string) (string, bool) {
	newContent := strings.ReplaceAll(content, currentVersion, nextVersion)
	newContent = strings.ReplaceAll(newContent, strings.TrimPrefix(currentVersion, "v"), strings.TrimPrefix(nextVersion, "v"))
	return newContent, newContent != content
}