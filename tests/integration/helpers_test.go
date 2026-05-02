// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package integration

import (
	"os"
	"path/filepath"
	"testing"

	"code.gitea.io/tea/modules/config"
	"code.gitea.io/tea/modules/task"
	"github.com/stretchr/testify/require"
)

func useTempConfigPath(t *testing.T) string {
	t.Helper()

	configPath := filepath.Join(t.TempDir(), "config.yml")
	config.SetConfigPathForTesting(configPath)
	config.SetConfigForTesting(config.LocalConfig{})
	t.Cleanup(func() {
		config.SetConfigForTesting(config.LocalConfig{})
		config.SetConfigPathForTesting("")
	})

	return configPath
}

func createIntegrationLogin(t *testing.T) *config.Login {
	t.Helper()

	_ = useTempConfigPath(t)
	giteaURL := os.Getenv("GITEA_TEA_TEST_URL")
	if giteaURL == "" {
		t.Skip("GITEA_TEA_TEST_URL is not set, skipping integration test")
	}

	username := os.Getenv("GITEA_TEA_TEST_USERNAME")
	password := os.Getenv("GITEA_TEA_TEST_PASSWORD")
	require.NotEmpty(t, username, "GITEA_TEA_TEST_USERNAME is required for integration tests")
	require.NotEmpty(t, password, "GITEA_TEA_TEST_PASSWORD is required for integration tests")

	require.NoError(t, task.CreateLogin("integration", "", username, password, "", "", "", giteaURL, "", "", true, false, false, false))

	login, err := config.GetLoginByName("integration")
	require.NoError(t, err)
	require.NotNil(t, login)

	return login
}
