// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package tests

import (
	stdctx "context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"code.gitea.io/sdk/gitea"
	adminusers "code.gitea.io/tea/cmd/admin/users"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

func newAdminCommand() *cli.Command {
	createCmd := adminusers.CmdUserCreate
	editCmd := adminusers.CmdUserEdit
	deleteCmd := adminusers.CmdUserDelete
	usersCmd := cli.Command{
		Name: "users",
		Commands: []*cli.Command{
			&createCmd,
			&editCmd,
			&deleteCmd,
		},
	}

	return &cli.Command{
		Name: "admin",
		Commands: []*cli.Command{
			&usersCmd,
		},
	}

}

func runAdminCommand(t *testing.T, args []string, stdin string) (string, error) {
	t.Helper()

	stdinReader, stdinWriter, err := os.Pipe()
	require.NoError(t, err)
	stdoutReader, stdoutWriter, err := os.Pipe()
	require.NoError(t, err)

	if stdin != "" {
		_, err = io.WriteString(stdinWriter, stdin)
		require.NoError(t, err)
	}
	require.NoError(t, stdinWriter.Close())

	oldStdin := os.Stdin
	oldStdout := os.Stdout
	os.Stdin = stdinReader
	os.Stdout = stdoutWriter

	defer func() {
		os.Stdin = oldStdin
		os.Stdout = oldStdout
		_ = stdinReader.Close()
		_ = stdoutReader.Close()
	}()

	cmd := newAdminCommand()
	runErr := cmd.Run(stdctx.Background(), args)

	require.NoError(t, stdoutWriter.Close())
	output, err := io.ReadAll(stdoutReader)
	require.NoError(t, err)

	return string(output), runErr
}

func setEnvLogin(t *testing.T, serverURL string) {
	t.Helper()
	t.Setenv("GITEA_INSTANCE_URL", serverURL)
	t.Setenv("GITEA_TOKEN", "test-token")
	t.Setenv("GITEA_INSTANCE_INSECURE", "false")
}

func TestAdminUsersCreateRunsMainFlow(t *testing.T) {
	var (
		gotCreate gitea.CreateUserOption
		gotEdit   gitea.EditUserOption
		requests  []string
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)

		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/admin/users":
			require.NoError(t, json.NewDecoder(r.Body).Decode(&gotCreate))
			w.Header().Set("Content-Type", "application/json")
			require.NoError(t, json.NewEncoder(w).Encode(&gitea.User{
				ID:         7,
				UserName:   "alice",
				Email:      "alice@example.com",
				Visibility: gitea.VisibleTypeLimited,
			}))
		case r.Method == http.MethodPatch && r.URL.Path == "/api/v1/admin/users/alice":
			require.NoError(t, json.NewDecoder(r.Body).Decode(&gotEdit))
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/users/alice":
			w.Header().Set("Content-Type", "application/json")
			require.NoError(t, json.NewEncoder(w).Encode(&gitea.User{
				ID:            7,
				UserName:      "alice",
				Email:         "alice@example.com",
				IsAdmin:       true,
				Restricted:    true,
				ProhibitLogin: true,
				Visibility:    gitea.VisibleTypeLimited,
			}))
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	setEnvLogin(t, server.URL)

	_, err := runAdminCommand(t, []string{
		"admin", "users", "create",
		"--username", "alice",
		"--email", "alice@example.com",
		"--password", "secret123",
		"--admin",
		"--restricted",
		"--prohibit-login",
		"--visibility", "limited",
	}, "")
	require.NoError(t, err)

	assert.Equal(t, []string{
		"POST /api/v1/admin/users",
		"PATCH /api/v1/admin/users/alice",
		"GET /api/v1/users/alice",
	}, requests)
	assert.Equal(t, "alice", gotCreate.LoginName)
	assert.Equal(t, "alice", gotCreate.Username)
	assert.Equal(t, "alice@example.com", gotCreate.Email)
	assert.Equal(t, "secret123", gotCreate.Password)
	if assert.NotNil(t, gotCreate.MustChangePassword) {
		assert.True(t, *gotCreate.MustChangePassword)
	}
	if assert.NotNil(t, gotCreate.Visibility) {
		assert.Equal(t, gitea.VisibleTypeLimited, *gotCreate.Visibility)
	}
	assert.Equal(t, "alice", gotEdit.LoginName)
	if assert.NotNil(t, gotEdit.Admin) {
		assert.True(t, *gotEdit.Admin)
	}
	if assert.NotNil(t, gotEdit.Restricted) {
		assert.True(t, *gotEdit.Restricted)
	}
	if assert.NotNil(t, gotEdit.ProhibitLogin) {
		assert.True(t, *gotEdit.ProhibitLogin)
	}
}

func TestAdminUsersCreateRejectsInvalidVisibility(t *testing.T) {
	setEnvLogin(t, "http://127.0.0.1")

	_, err := runAdminCommand(t, []string{
		"admin", "users", "create",
		"--username", "alice",
		"--email", "alice@example.com",
		"--password", "secret123",
		"--visibility", "friends-only",
	}, "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid visibility")
}

func TestAdminUsersCreateRequiresEmail(t *testing.T) {
	_, err := runAdminCommand(t, []string{
		"admin", "users", "create",
		"--username", "alice",
		"--password", "secret123",
	}, "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "email is required")
}

func TestAdminUsersEditRunsMainFlow(t *testing.T) {
	var (
		gotEdit  gitea.EditUserOption
		requests []string
		getCount int
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/users/alice":
			getCount++
			user := &gitea.User{
				ID:       7,
				UserName: "alice",
				Email:    "alice@example.com",
				IsActive: true,
			}
			if getCount > 1 {
				user.Email = "new@example.com"
				user.IsActive = false
				user.Visibility = gitea.VisibleTypePrivate
			}
			w.Header().Set("Content-Type", "application/json")
			require.NoError(t, json.NewEncoder(w).Encode(user))
		case r.Method == http.MethodPatch && r.URL.Path == "/api/v1/admin/users/alice":
			require.NoError(t, json.NewDecoder(r.Body).Decode(&gotEdit))
			w.WriteHeader(http.StatusOK)
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	setEnvLogin(t, server.URL)

	_, err := runAdminCommand(t, []string{
		"admin", "users", "edit", "alice",
		"--email", "new@example.com",
		"--inactive",
		"--allow-login",
		"--no-must-change-password",
		"--password-stdin",
		"--visibility", "private",
	}, "  new-secret  \n")
	require.NoError(t, err)

	assert.Equal(t, []string{
		"GET /api/v1/users/alice",
		"PATCH /api/v1/admin/users/alice",
		"GET /api/v1/users/alice",
	}, requests)
	assert.Equal(t, "alice", gotEdit.LoginName)
	if assert.NotNil(t, gotEdit.Email) {
		assert.Equal(t, "new@example.com", *gotEdit.Email)
	}
	assert.Equal(t, "new-secret", gotEdit.Password)
	if assert.NotNil(t, gotEdit.Active) {
		assert.False(t, *gotEdit.Active)
	}
	if assert.NotNil(t, gotEdit.ProhibitLogin) {
		assert.False(t, *gotEdit.ProhibitLogin)
	}
	if assert.NotNil(t, gotEdit.MustChangePassword) {
		assert.False(t, *gotEdit.MustChangePassword)
	}
	if assert.NotNil(t, gotEdit.Visibility) {
		assert.Equal(t, gitea.VisibleTypePrivate, *gotEdit.Visibility)
	}
}

func TestAdminUsersDeleteRequiresConfirmation(t *testing.T) {
	var requests []string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/users/alice":
			w.Header().Set("Content-Type", "application/json")
			require.NoError(t, json.NewEncoder(w).Encode(&gitea.User{
				ID:       7,
				UserName: "alice",
				Email:    "alice@example.com",
			}))
		case r.Method == http.MethodDelete && r.URL.Path == "/api/v1/admin/users/alice":
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	setEnvLogin(t, server.URL)

	output, err := runAdminCommand(t, []string{"admin", "users", "delete", "alice"}, "YES\n")
	require.NoError(t, err)

	assert.Contains(t, output, "Are you sure you want to delete user")
	assert.Contains(t, output, "deleted successfully")
	assert.Equal(t, []string{
		"GET /api/v1/users/alice",
		"DELETE /api/v1/admin/users/alice",
	}, requests)
}

func TestAdminUsersDeleteCancelsWithoutPositiveConfirmation(t *testing.T) {
	var requests []string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)

		if r.Method == http.MethodGet && r.URL.Path == "/api/v1/users/alice" {
			w.Header().Set("Content-Type", "application/json")
			require.NoError(t, json.NewEncoder(w).Encode(&gitea.User{
				ID:       7,
				UserName: "alice",
				Email:    "alice@example.com",
			}))
			return
		}

		t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
	}))
	defer server.Close()

	setEnvLogin(t, server.URL)

	output, err := runAdminCommand(t, []string{"admin", "users", "delete", "alice"}, "no\n")
	require.NoError(t, err)

	assert.Contains(t, output, "Deletion cancelled.")
	assert.Equal(t, []string{"GET /api/v1/users/alice"}, requests)
}
