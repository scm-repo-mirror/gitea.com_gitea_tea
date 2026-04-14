// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package tests

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
	"time"

	runnerv1 "code.gitea.io/actions-proto-go/runner/v1"
	"code.gitea.io/sdk/gitea"
	"code.gitea.io/tea/cmd/actions/artifacts"
	"code.gitea.io/tea/cmd/repos"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/task"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

func TestArtifactUpload(t *testing.T) {
	giteaURL := os.Getenv("GITEA_TEA_TEST_URL")
	if giteaURL == "" {
		t.Skip("GITEA_TEA_TEST_URL is not set, skipping test")
	}

	giteaUserName := os.Getenv("GITEA_TEA_TEST_USERNAME")
	giteaUserPassword := os.Getenv("GITEA_TEA_TEST_PASSWORD")

	err := task.CreateLogin("test", "", giteaUserName, giteaUserPassword, "", "", "", giteaURL, "", "", true, false, false, false)
	if err != nil && err.Error() != "login name 'test' has already been used" && err.Error() != "login name 'test' already exists" {
		t.Fatal(err)
	}

	t.Run("create repo", func(t *testing.T) {
		reposCmd := &cli.Command{
			Name:     "repos",
			Commands: []*cli.Command{&repos.CmdRepoCreate},
		}
		args := []string{"repos", "create", "--init", "--login", "test", "--name", "test-runner"}

		_ = reposCmd.Run(t.Context(), args)
	})

	var userToken *gitea.RegistrationToken

	t.Run("create runner token", func(t *testing.T) {
		reposCmd := &cli.Command{
			Name:     "repos",
			Commands: []*cli.Command{&repos.CmdRepoCreate},
		}

		ctx, err := context.InitCommand(reposCmd)
		assert.NoError(t, err)

		client := ctx.Login.Client()

		userToken, _, err = client.CreateUserActionRunnerRegistrationToken()
		require.NoError(t, err)

		_, _, _ = client.DeleteRepoBranch(ctx.Login.User, "test-runner", "test-branch")

		client.ChangeFiles(ctx.Login.User, "test-runner", gitea.ChangeFilesOptions{
			Files: []*gitea.ChangeFileOperation{
				{
					Operation: "create",
					Path:      ".gitea/workflows/test.yml",
					Content: base64.StdEncoding.EncodeToString([]byte(`
on: push
jobs:
  _:
    runs-on: test-runner
    steps:
    - run: echo 0
`)),
				},
			},
			Message:   "Add workflow",
			NewBranch: "test-branch",
		})
	})

	runner := newMockRunner()

	t.Run("register runner", func(t *testing.T) {
		runner.doRegister(t, "test-runner", userToken.Token, []string{"test-runner"}, true)
	})

	var rtask *runnerv1.Task

	t.Run("fetch", func(t *testing.T) {
		rtask = runner.fetchTask(t, 10*time.Second)
	})

	require.NotEmpty(t, rtask)
	defer runner.execTask(t, rtask, &mockTaskOutcome{
		result: runnerv1.Result_RESULT_SUCCESS,
	})

	gitea_runtime_token := rtask.Context.AsMap()["gitea_runtime_token"].(string)

	os.Setenv("ACTIONS_RESULTS_URL", giteaURL)
	os.Setenv("ACTIONS_RUNTIME_TOKEN", gitea_runtime_token)

	cmd := artifacts.CmdArtifactUpload

	p, err := filepath.Abs("artifact_test.go")
	require.NoError(t, err)

	cmd.Set("file", p)

	err = artifacts.RunArtifactUpload(t.Context(), &cmd)
	require.NoError(t, err)

	cmd = artifacts.CmdArtifactDownload

	p, err = filepath.Abs(filepath.Join(t.TempDir(), "artifact_test.go"))
	require.NoError(t, err)

	cmd.Set("file", p)

	err = artifacts.RunArtifactDownload(t.Context(), &cmd)
	require.NoError(t, err)
}
