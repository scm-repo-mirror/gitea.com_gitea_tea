// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package sshkeys

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"strconv"
	"testing"

	"code.gitea.io/sdk/gitea"
	"code.gitea.io/tea/modules/config"
	"code.gitea.io/tea/modules/task"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
	"golang.org/x/crypto/ssh"
)

func setupTestLogin(t *testing.T) string {
	t.Helper()
	giteaURL := os.Getenv("GITEA_TEA_TEST_URL")
	if giteaURL == "" {
		t.Skip("GITEA_TEA_TEST_URL is not set, skipping integration test")
	}

	token := os.Getenv("GITEA_TEA_TEST_TOKEN")
	user := os.Getenv("GITEA_TEA_TEST_USERNAME")
	pass := os.Getenv("GITEA_TEA_TEST_PASSWORD")

	err := task.CreateLogin("test-sshkeys", token, user, pass, "", "", "", giteaURL, "", "", true, false, false, false)
	if err != nil {
		// Acceptable: login name or token already registered — find the existing one.
		if err.Error() == "login name 'test-sshkeys' has already been used" {
			return "test-sshkeys"
		}
		// Token already registered under a different login name — use that login.
		if existing := config.GetLoginByToken(token); existing != nil {
			return existing.Name
		}
		t.Fatal(err)
	}
	return "test-sshkeys"
}

// newTestClient returns a Gitea SDK client using token auth if GITEA_TEA_TEST_TOKEN
// is set, otherwise falls back to basic auth.
func newTestClient(t *testing.T) *gitea.Client {
	t.Helper()
	giteaURL := os.Getenv("GITEA_TEA_TEST_URL")
	token := os.Getenv("GITEA_TEA_TEST_TOKEN")
	user := os.Getenv("GITEA_TEA_TEST_USERNAME")
	pass := os.Getenv("GITEA_TEA_TEST_PASSWORD")

	var opts []gitea.ClientOption
	if token != "" {
		opts = append(opts, gitea.SetToken(token))
	} else {
		opts = append(opts, gitea.SetBasicAuth(user, pass))
	}

	client, err := gitea.NewClient(giteaURL, opts...)
	require.NoError(t, err)
	return client
}

// generateTestPublicKey creates a fresh ed25519 keypair and returns the SSH
// authorized_keys format public key string and a temp file path containing it.
func generateTestPublicKey(t *testing.T) (string, string) {
	t.Helper()

	_, priv, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)

	sshPub, err := ssh.NewPublicKey(priv.Public())
	require.NoError(t, err)

	pubKeyStr := fmt.Sprintf("ssh-ed25519 %s tea-test-key", base64.StdEncoding.EncodeToString(sshPub.Marshal()))

	f, err := os.CreateTemp(t.TempDir(), "test-*.pub")
	require.NoError(t, err)
	_, err = f.WriteString(pubKeyStr)
	require.NoError(t, err)
	require.NoError(t, f.Close())

	return pubKeyStr, f.Name()
}

func sshKeysCmd() *cli.Command {
	return &cli.Command{
		Name: "ssh-keys",
		Commands: []*cli.Command{
			&CmdSSHKeyList,
			&CmdSSHKeyAdd,
			&CmdSSHKeyDelete,
		},
	}
}

func TestSSHKeyAddAndDelete(t *testing.T) {
	loginName := setupTestLogin(t)
	_, pubKeyFile := generateTestPublicKey(t)

	cmd := sshKeysCmd()

	// Add the key
	err := cmd.Run(context.Background(), []string{
		"ssh-keys", "add", pubKeyFile,
		"--title", "tea-integration-test",
		"--login", loginName,
	})
	assert.NoError(t, err)

	// Verify via SDK that the key was registered
	client := newTestClient(t)

	keys, _, err := client.ListMyPublicKeys(gitea.ListPublicKeysOptions{
		ListOptions: gitea.ListOptions{Page: -1},
	})
	require.NoError(t, err)

	var addedKey *gitea.PublicKey
	for _, k := range keys {
		if k.Title == "tea-integration-test" {
			addedKey = k
			break
		}
	}
	require.NotNil(t, addedKey, "added key not found in key list")

	// Delete the key using --force to skip the interactive prompt
	err = cmd.Run(context.Background(), []string{
		"ssh-keys", "delete", strconv.FormatInt(addedKey.ID, 10),
		"--force",
		"--login", loginName,
	})
	assert.NoError(t, err)

	// Verify it's gone
	_, resp, err := client.GetPublicKey(addedKey.ID)
	assert.Equal(t, 404, resp.StatusCode)
	assert.Error(t, err)
}

func TestSSHKeyList(t *testing.T) {
	loginName := setupTestLogin(t)

	cmd := sshKeysCmd()
	err := cmd.Run(context.Background(), []string{
		"ssh-keys", "list",
		"--login", loginName,
	})
	assert.NoError(t, err)
}
