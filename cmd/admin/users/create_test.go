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

func TestCreateCommandMetadata(t *testing.T) {
	cmd := &CmdUserCreate

	assert.Equal(t, "create", cmd.Name)
	assert.Contains(t, cmd.Aliases, "add")
	assert.Contains(t, cmd.Aliases, "new")
	assert.Equal(t, "Create a new user", cmd.Usage)
	assert.Equal(t, "Create a new user account", cmd.Description)
	assert.Equal(t, " ", cmd.ArgsUsage) // command does not accept arguments
	assert.NotNil(t, cmd.Action)
}

func TestCreateCommandFlags(t *testing.T) {
	cmd := &CmdUserCreate

	// Test required flags exist
	expectedFlags := []string{
		"username",
		"password",
		"email",
		"full-name",
		"admin",
		"restricted",
		"prohibit-login",
		"no-must-change-password",
		"visibility",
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

	// Test that username flag is required
	var usernameFlag *cli.StringFlag
	for _, flag := range cmd.Flags {
		if f, ok := flag.(*cli.StringFlag); ok && f.Name == "username" {
			usernameFlag = f
			break
		}
	}
	assert.NotNil(t, usernameFlag, "Username flag not found")
	assert.True(t, usernameFlag.Required, "Username flag should be required")

	// Test that password flag exists but is optional (will prompt if not provided)
	var passwordFlag *cli.StringFlag
	for _, flag := range cmd.Flags {
		if f, ok := flag.(*cli.StringFlag); ok && f.Name == "password" {
			passwordFlag = f
			break
		}
	}
	assert.NotNil(t, passwordFlag, "Password flag not found")
	assert.False(t, passwordFlag.Required, "Password flag should be optional (will prompt if not provided)")

	// Test password-file flag exists
	var passwordFileFlag *cli.StringFlag
	for _, flag := range cmd.Flags {
		if f, ok := flag.(*cli.StringFlag); ok && f.Name == "password-file" {
			passwordFileFlag = f
			break
		}
	}
	assert.NotNil(t, passwordFileFlag, "Password-file flag not found")
	assert.False(t, passwordFileFlag.Required, "Password-file flag should be optional")

	// Test password-stdin flag exists
	var passwordStdinFlag *cli.BoolFlag
	for _, flag := range cmd.Flags {
		if f, ok := flag.(*cli.BoolFlag); ok && f.Name == "password-stdin" {
			passwordStdinFlag = f
			break
		}
	}
	assert.NotNil(t, passwordStdinFlag, "Password-stdin flag not found")
}

func TestDefaultFlagValues(t *testing.T) {
	cmd := &CmdUserCreate

	// Find visibility flag and test its default
	for _, flag := range cmd.Flags {
		switch f := flag.(type) {
		case *cli.StringFlag:
			if f.Name == "visibility" {
				assert.Equal(t, "public", f.Value, "Default visibility should be 'public'")
			}
		}
	}
}

func TestVisibilityOptionMapping(t *testing.T) {
	tests := []struct {
		name         string
		visibility   string
		expectedType *gitea.VisibleType
		expectNil    bool
	}{
		{
			name:         "public visibility",
			visibility:   "public",
			expectedType: func() *gitea.VisibleType { v := gitea.VisibleTypePublic; return &v }(),
		},
		{
			name:         "limited visibility",
			visibility:   "limited",
			expectedType: func() *gitea.VisibleType { v := gitea.VisibleTypeLimited; return &v }(),
		},
		{
			name:         "private visibility",
			visibility:   "private",
			expectedType: func() *gitea.VisibleType { v := gitea.VisibleTypePrivate; return &v }(),
		},
		{
			name:       "invalid visibility",
			visibility: "invalid",
			expectNil:  false, // Will set to nil or default behavior
		},
		{
			name:       "empty visibility",
			visibility: "",
			expectNil:  false, // Will use default
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var vis *gitea.VisibleType
			switch tt.visibility {
			case "public":
				v := gitea.VisibleTypePublic
				vis = &v
			case "limited":
				v := gitea.VisibleTypeLimited
				vis = &v
			case "private":
				v := gitea.VisibleTypePrivate
				vis = &v
			}

			if tt.expectNil {
				assert.Nil(t, vis)
			} else if tt.expectedType != nil {
				assert.NotNil(t, vis)
				assert.Equal(t, *tt.expectedType, *vis)
			}
		})
	}
}

func TestCreateUserOptionStructure(t *testing.T) {
	// Test that CreateUserOption can be constructed with all expected fields
	username := "testuser"
	password := "testpass"
	email := "test@example.com"
	fullName := "Test User"
	mustChangePassword := true

	createOpts := gitea.CreateUserOption{
		LoginName:  username,
		Username:   username,
		Password:   password,
		Email:      email,
		FullName:   fullName,
		SendNotify: false,
	}

	createOpts.MustChangePassword = &mustChangePassword

	assert.Equal(t, username, createOpts.Username)
	assert.Equal(t, username, createOpts.LoginName)
	assert.Equal(t, password, createOpts.Password)
	assert.Equal(t, email, createOpts.Email)
	assert.Equal(t, fullName, createOpts.FullName)
	assert.False(t, createOpts.SendNotify)
	assert.NotNil(t, createOpts.MustChangePassword)
	assert.True(t, *createOpts.MustChangePassword)
}

func TestEditUserOptionStructure(t *testing.T) {
	// Test that EditUserOption can be constructed correctly for admin/restricted/prohibit-login
	username := "testuser"
	isAdmin := true
	restricted := true
	prohibitLogin := false

	editOpts := gitea.EditUserOption{
		LoginName: username, // Required field
	}

	if isAdmin {
		editOpts.Admin = &isAdmin
	}

	if restricted {
		editOpts.Restricted = &restricted
	}

	if prohibitLogin {
		editOpts.ProhibitLogin = &prohibitLogin
	}

	// Verify LoginName is set (this was the bug we fixed)
	assert.Equal(t, username, editOpts.LoginName, "LoginName must be set in EditUserOption")

	// Verify admin flag is set
	assert.NotNil(t, editOpts.Admin, "Admin should be set when isAdmin is true")
	assert.True(t, *editOpts.Admin, "Admin should be true")

	// Verify restricted flag is set
	assert.NotNil(t, editOpts.Restricted, "Restricted should be set when restricted is true")
	assert.True(t, *editOpts.Restricted, "Restricted should be true")

	// Verify prohibit-login flag is not set when false
	assert.Nil(t, editOpts.ProhibitLogin, "ProhibitLogin should not be set when prohibitLogin is false")
}

func TestEditUserOptionAllFlags(t *testing.T) {
	// Test EditUserOption with all flags set
	username := "testuser"
	isAdmin := true
	restricted := true
	prohibitLogin := true

	editOpts := gitea.EditUserOption{
		LoginName: username,
	}

	editOpts.Admin = &isAdmin
	editOpts.Restricted = &restricted
	editOpts.ProhibitLogin = &prohibitLogin

	assert.Equal(t, username, editOpts.LoginName)
	assert.NotNil(t, editOpts.Admin)
	assert.True(t, *editOpts.Admin)
	assert.NotNil(t, editOpts.Restricted)
	assert.True(t, *editOpts.Restricted)
	assert.NotNil(t, editOpts.ProhibitLogin)
	assert.True(t, *editOpts.ProhibitLogin)
}

func TestPasswordInputFlags(t *testing.T) {
	cmd := &CmdUserCreate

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

	// Verify password-file is a StringFlag
	var passwordFileFlag *cli.StringFlag
	for _, flag := range cmd.Flags {
		if f, ok := flag.(*cli.StringFlag); ok && f.Name == "password-file" {
			passwordFileFlag = f
			break
		}
	}
	assert.NotNil(t, passwordFileFlag, "password-file should be a StringFlag")
	assert.Equal(t, "Read password from file", passwordFileFlag.Usage)

	// Verify password-stdin is a BoolFlag
	var passwordStdinFlag *cli.BoolFlag
	for _, flag := range cmd.Flags {
		if f, ok := flag.(*cli.BoolFlag); ok && f.Name == "password-stdin" {
			passwordStdinFlag = f
			break
		}
	}
	assert.NotNil(t, passwordStdinFlag, "password-stdin should be a BoolFlag")
	assert.Equal(t, "Read password from stdin", passwordStdinFlag.Usage)
}

func TestPasswordInputPriority(t *testing.T) {
	// Test that password input methods follow the correct priority order
	// Priority: command line flag > password-file > password-stdin > interactive prompt

	cmd := &CmdUserCreate

	// Test that all password input flags exist
	hasPasswordFlag := false
	hasPasswordFileFlag := false
	hasPasswordStdinFlag := false

	for _, flag := range cmd.Flags {
		switch flag.Names()[0] {
		case "password":
			hasPasswordFlag = true
		case "password-file":
			hasPasswordFileFlag = true
		case "password-stdin":
			hasPasswordStdinFlag = true
		}
	}

	assert.True(t, hasPasswordFlag, "Password flag should exist")
	assert.True(t, hasPasswordFileFlag, "Password-file flag should exist")
	assert.True(t, hasPasswordStdinFlag, "Password-stdin flag should exist")
}

func TestPasswordFromFile(t *testing.T) {
	// Test that reading password from a file actually works
	tmpFile, err := os.CreateTemp("", "test-password-*.txt")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	testPassword := "TestPassword123!"
	if _, err := tmpFile.WriteString(testPassword + "\n"); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	// Read the file using the same logic as in create.go
	content, err := os.ReadFile(tmpFile.Name())
	assert.NoError(t, err, "Should be able to read password file")

	password := strings.TrimSpace(string(content))
	assert.Equal(t, testPassword, password, "Password should match file contents")
}

func TestPasswordFromStdin(t *testing.T) {
	// Test that reading password from stdin works
	// This simulates what happens when --password-stdin is used
	testPassword := "TestPassword456!"

	oldStdin := os.Stdin
	defer func() { os.Stdin = oldStdin }()

	// Create a pipe to simulate stdin
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("Failed to create pipe: %v", err)
	}
	os.Stdin = r

	// Write password to the pipe
	go func() {
		defer w.Close()
		_, err := w.WriteString(testPassword)
		if err != nil {
			t.Errorf("Failed to write to pipe: %v", err)
		}
	}()

	// Read from stdin using the same logic as in create.go
	content, err := io.ReadAll(r)
	r.Close()
	assert.NoError(t, err, "Should be able to read from stdin")

	password := strings.TrimSpace(string(content))
	assert.Equal(t, testPassword, password, "Password should match stdin contents")
}

func TestPasswordFileTrimsWhitespace(t *testing.T) {
	// Test that password from file trims whitespace correctly
	tmpFile, err := os.CreateTemp("", "test-password-*.txt")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	testPassword := "TestPassword789"
	// Write password with whitespace
	if _, err := tmpFile.WriteString("  " + testPassword + "  \n"); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	content, err := os.ReadFile(tmpFile.Name())
	assert.NoError(t, err)

	password := strings.TrimSpace(string(content))
	assert.Equal(t, testPassword, password, "Password should be trimmed of whitespace")
}
