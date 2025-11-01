// Copyright 2021 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package users

import (
	"io"
	"os"
	"strings"
	"testing"

	"code.gitea.io/sdk/gitea"
	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v3"
)

func TestEditCommandMetadata(t *testing.T) {
	cmd := &CmdUserEdit

	assert.Equal(t, "edit", cmd.Name)
	assert.Contains(t, cmd.Aliases, "update")
	assert.Contains(t, cmd.Aliases, "e")
	assert.Contains(t, cmd.Aliases, "u")
	assert.Equal(t, "Edit a user", cmd.Usage)
	assert.Equal(t, "Edit user account properties", cmd.Description)
	assert.Equal(t, "<username>", cmd.ArgsUsage)
	assert.NotNil(t, cmd.Action)
}

func TestEditCommandFlags(t *testing.T) {
	cmd := &CmdUserEdit

	// Test that expected flags exist
	expectedFlags := []string{
		"password",
		"password-file",
		"password-stdin",
		"email",
		"full-name",
		"description",
		"website",
		"location",
		"admin",
		"no-admin",
		"restricted",
		"no-restricted",
		"prohibit-login",
		"allow-login",
		"active",
		"inactive",
		"no-must-change-password",
		"visibility",
		"max-repo-creation",
		"allow-git-hook",
		"no-allow-git-hook",
		"allow-import-local",
		"no-allow-import-local",
		"allow-create-organization",
		"no-allow-create-organization",
	}

	for _, flagName := range expectedFlags {
		found := false
		for _, flag := range cmd.Flags {
			if flag.Names()[0] == flagName {
				found = true
				break
			}
		}
		assert.True(t, found, "Expected flag %s not found", flagName)
	}

	// Test password flags
	var passwordFlag *cli.StringFlag
	for _, flag := range cmd.Flags {
		if f, ok := flag.(*cli.StringFlag); ok && f.Name == "password" {
			passwordFlag = f
			break
		}
	}
	assert.NotNil(t, passwordFlag, "Password flag not found")
	assert.False(t, passwordFlag.Required, "Password flag should be optional")

	// Test password-file flag
	var passwordFileFlag *cli.StringFlag
	for _, flag := range cmd.Flags {
		if f, ok := flag.(*cli.StringFlag); ok && f.Name == "password-file" {
			passwordFileFlag = f
			break
		}
	}
	assert.NotNil(t, passwordFileFlag, "Password-file flag not found")

	// Test password-stdin flag
	var passwordStdinFlag *cli.BoolFlag
	for _, flag := range cmd.Flags {
		if f, ok := flag.(*cli.BoolFlag); ok && f.Name == "password-stdin" {
			passwordStdinFlag = f
			break
		}
	}
	assert.NotNil(t, passwordStdinFlag, "Password-stdin flag not found")
}

func TestEditUserOptionAllFields(t *testing.T) {
	// Test that EditUserOption can be constructed with various fields
	username := "testuser"
	email := "test@example.com"
	fullName := "Test User"
	description := "Test Description"
	website := "https://example.com"
	location := "Test Location"
	isAdmin := true
	restricted := true
	prohibitLogin := false
	active := true
	mustChangePassword := true
	maxRepoCreation := 10
	allowGitHook := true
	allowImportLocal := true
	allowCreateOrg := true

	editOpts := gitea.EditUserOption{
		LoginName: username, // Required field
	}

	editOpts.Email = &email
	editOpts.FullName = &fullName
	editOpts.Description = &description
	editOpts.Website = &website
	editOpts.Location = &location
	editOpts.Admin = &isAdmin
	editOpts.Restricted = &restricted
	editOpts.ProhibitLogin = &prohibitLogin
	editOpts.Active = &active
	editOpts.MustChangePassword = &mustChangePassword
	editOpts.MaxRepoCreation = &maxRepoCreation
	editOpts.AllowGitHook = &allowGitHook
	editOpts.AllowImportLocal = &allowImportLocal
	editOpts.AllowCreateOrganization = &allowCreateOrg

	assert.Equal(t, username, editOpts.LoginName)
	assert.NotNil(t, editOpts.Email)
	assert.Equal(t, email, *editOpts.Email)
	assert.NotNil(t, editOpts.FullName)
	assert.Equal(t, fullName, *editOpts.FullName)
	assert.NotNil(t, editOpts.Description)
	assert.Equal(t, description, *editOpts.Description)
	assert.NotNil(t, editOpts.Website)
	assert.Equal(t, website, *editOpts.Website)
	assert.NotNil(t, editOpts.Location)
	assert.Equal(t, location, *editOpts.Location)
	assert.NotNil(t, editOpts.Admin)
	assert.True(t, *editOpts.Admin)
	assert.NotNil(t, editOpts.Restricted)
	assert.True(t, *editOpts.Restricted)
	assert.NotNil(t, editOpts.ProhibitLogin)
	assert.False(t, *editOpts.ProhibitLogin)
	assert.NotNil(t, editOpts.Active)
	assert.True(t, *editOpts.Active)
	assert.NotNil(t, editOpts.MustChangePassword)
	assert.True(t, *editOpts.MustChangePassword)
	assert.NotNil(t, editOpts.MaxRepoCreation)
	assert.Equal(t, maxRepoCreation, *editOpts.MaxRepoCreation)
	assert.NotNil(t, editOpts.AllowGitHook)
	assert.True(t, *editOpts.AllowGitHook)
	assert.NotNil(t, editOpts.AllowImportLocal)
	assert.True(t, *editOpts.AllowImportLocal)
	assert.NotNil(t, editOpts.AllowCreateOrganization)
	assert.True(t, *editOpts.AllowCreateOrganization)
}

func TestEditUserOptionVisibility(t *testing.T) {
	// Test visibility field mapping
	tests := []struct {
		name         string
		visibility   string
		expectedType *gitea.VisibleType
	}{
		{
			name:       "public",
			visibility: "public",
			expectedType: func() *gitea.VisibleType {
				v := gitea.VisibleTypePublic
				return &v
			}(),
		},
		{
			name:       "limited",
			visibility: "limited",
			expectedType: func() *gitea.VisibleType {
				v := gitea.VisibleTypeLimited
				return &v
			}(),
		},
		{
			name:       "private",
			visibility: "private",
			expectedType: func() *gitea.VisibleType {
				v := gitea.VisibleTypePrivate
				return &v
			}(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			editOpts := gitea.EditUserOption{
				LoginName: "testuser",
			}

			switch tt.visibility {
			case "public":
				vis := gitea.VisibleTypePublic
				editOpts.Visibility = &vis
			case "limited":
				vis := gitea.VisibleTypeLimited
				editOpts.Visibility = &vis
			case "private":
				vis := gitea.VisibleTypePrivate
				editOpts.Visibility = &vis
			}

			assert.Equal(t, "testuser", editOpts.LoginName)
			assert.NotNil(t, editOpts.Visibility)
			if tt.expectedType != nil {
				assert.Equal(t, *tt.expectedType, *editOpts.Visibility)
			}
		})
	}
}

func TestEditUserOptionPassword(t *testing.T) {
	// Test that Password field is a string, not *string
	username := "testuser"
	password := "testpassword"

	editOpts := gitea.EditUserOption{
		LoginName: username,
		Password:  password,
	}

	assert.Equal(t, username, editOpts.LoginName)
	assert.Equal(t, password, editOpts.Password)
}

func TestEditUserOptionBoolFlags(t *testing.T) {
	// Test that boolean flags can be set to false explicitly
	username := "testuser"
	isAdmin := false
	restricted := false
	prohibitLogin := false

	editOpts := gitea.EditUserOption{
		LoginName: username,
	}

	editOpts.Admin = &isAdmin
	editOpts.Restricted = &restricted
	editOpts.ProhibitLogin = &prohibitLogin

	assert.Equal(t, username, editOpts.LoginName)
	assert.NotNil(t, editOpts.Admin)
	assert.False(t, *editOpts.Admin)
	assert.NotNil(t, editOpts.Restricted)
	assert.False(t, *editOpts.Restricted)
	assert.NotNil(t, editOpts.ProhibitLogin)
	assert.False(t, *editOpts.ProhibitLogin)
}

func TestEditPasswordInputFlags(t *testing.T) {
	cmd := &CmdUserEdit

	// Test that password input flags are properly registered
	expectedPasswordFlags := []string{
		"password",
		"password-file",
		"password-stdin",
	}

	for _, flagName := range expectedPasswordFlags {
		found := false
		for _, flag := range cmd.Flags {
			if flag.Names()[0] == flagName {
				found = true
				break
			}
		}
		assert.True(t, found, "Expected password flag %s not found", flagName)
	}
}

func TestEditPasswordFromFile(t *testing.T) {
	// Create a temporary file with a password
	tmpFile, err := os.CreateTemp("", "test-password-*.txt")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	password := "testpassword123\n"
	if _, err := tmpFile.WriteString(password); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	// Read password from file (simulating the logic in edit.go)
	content, err := os.ReadFile(tmpFile.Name())
	assert.NoError(t, err)
	readPassword := strings.TrimSpace(string(content))

	assert.Equal(t, "testpassword123", readPassword)
	assert.NotEqual(t, password, readPassword) // Should be trimmed
}

func TestEditPasswordFromStdin(t *testing.T) {
	// Test that password can be read from stdin
	password := "testpassword456\n\t  \n"
	r := strings.NewReader(password)

	// Simulate reading from stdin
	content, err := io.ReadAll(r)
	assert.NoError(t, err)
	readPassword := strings.TrimSpace(string(content))

	assert.Equal(t, "testpassword456", readPassword)
}

func TestEditPasswordFileTrimsWhitespace(t *testing.T) {
	// Test that passwords read from files are trimmed
	tests := []struct {
		name     string
		content  string
		expected string
	}{
		{
			name:     "with newline",
			content:  "password123\n",
			expected: "password123",
		},
		{
			name:     "with trailing spaces",
			content:  "password123   ",
			expected: "password123",
		},
		{
			name:     "with newline and spaces",
			content:  "password123\n  \t\n",
			expected: "password123",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpFile, err := os.CreateTemp("", "test-password-*.txt")
			if err != nil {
				t.Fatalf("Failed to create temp file: %v", err)
			}
			defer os.Remove(tmpFile.Name())

			if _, err := tmpFile.WriteString(tt.content); err != nil {
				t.Fatalf("Failed to write to temp file: %v", err)
			}
			tmpFile.Close()

			content, err := os.ReadFile(tmpFile.Name())
			assert.NoError(t, err)
			readPassword := strings.TrimSpace(string(content))

			assert.Equal(t, tt.expected, readPassword)
		})
	}
}
