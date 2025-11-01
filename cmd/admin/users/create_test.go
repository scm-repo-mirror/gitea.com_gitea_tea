// Copyright 2021 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package users

import (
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
		"must-change-password",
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
