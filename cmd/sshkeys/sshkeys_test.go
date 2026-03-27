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
	"time"

	"code.gitea.io/sdk/gitea"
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

	user := os.Getenv("GITEA_TEA_TEST_USERNAME")
	pass := os.Getenv("GITEA_TEA_TEST_PASSWORD")
	token := os.Getenv("GITEA_TEA_TEST_TOKEN")

	err := task.CreateLogin("test-sshkeys", token, user, pass, "", "", "", giteaURL, "", "", true, false, false, false)
	if err != nil && err.Error() != "login name 'test-sshkeys' has already been used" {
		t.Fatal(err)
	}
	return "test-sshkeys"
}

func newTestClient(t *testing.T) *gitea.Client {
	t.Helper()
	giteaURL := os.Getenv("GITEA_TEA_TEST_URL")
	user := os.Getenv("GITEA_TEA_TEST_USERNAME")
	pass := os.Getenv("GITEA_TEA_TEST_PASSWORD")

	client, err := gitea.NewClient(giteaURL, gitea.SetBasicAuth(user, pass))
	require.NoError(t, err)
	return client
}

// generateTestPublicKey creates a fresh ed25519 keypair and returns a temp
// file path containing the public key in authorized_keys format.
func generateTestPublicKey(t *testing.T) string {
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

	return f.Name()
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
	pubKeyFile := generateTestPublicKey(t)
	keyTitle := fmt.Sprintf("tea-test-%d", time.Now().Unix())

	cmd := sshKeysCmd()
	client := newTestClient(t)

	// Add the key
	err := cmd.Run(context.Background(), []string{
		"ssh-keys", "add", pubKeyFile,
		"--title", keyTitle,
		"--login", loginName,
	})
	require.NoError(t, err)

	// Find the added key via SDK
	keys, _, err := client.ListMyPublicKeys(gitea.ListPublicKeysOptions{
		ListOptions: gitea.ListOptions{Page: -1},
	})
	require.NoError(t, err)

	var addedKey *gitea.PublicKey
	for _, k := range keys {
		if k.Title == keyTitle {
			addedKey = k
			break
		}
	}
	require.NotNil(t, addedKey, "added key not found in key list")

	// Ensure cleanup even if assertions below fail
	t.Cleanup(func() {
		client.DeletePublicKey(addedKey.ID) //nolint:errcheck
	})

	// Delete the key using --confirm/-y to skip the interactive prompt
	err = cmd.Run(context.Background(), []string{
		"ssh-keys", "delete", strconv.FormatInt(addedKey.ID, 10),
		"--confirm",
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
