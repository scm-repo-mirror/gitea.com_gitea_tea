// Copyright 2023 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package task

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"code.gitea.io/tea/modules/config"
	"code.gitea.io/tea/modules/context"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetDefaultPRTitle(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "Add new feature", want: "Add New Feature"},
		{input: "update-docs: Fix typo", want: "Fix Typo"},
		{input: "remove_long-string", want: "Remove Long String"},
		{input: "Replace_Underscores_With_Spaces", want: "Replace Underscores With Spaces"},
		{input: "  leading-and-trailing-spaces ", want: "Leading And Trailing Spaces"},
		{input: "-----No--Upper--Case-----", want: "No Upper Case"},
		{input: "", want: ""},
	}
	for _, test := range tests {
		got := GetDefaultPRTitle(test.input)
		if got != test.want {
			t.Errorf("GetDefaultPRTitle(%q) = %q, want %q", test.input, got, test.want)
		}
	}
}

func TestCreatePullRequestIncludesDraft(t *testing.T) {
	t.Parallel()

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/api/v1/repos/octo/repo/pulls", r.URL.Path)
		assert.Equal(t, "token test-token", r.Header.Get("Authorization"))

		var payload map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&payload))
		assert.Equal(t, true, payload["draft"])
		assert.Equal(t, "feature", payload["head"])
		assert.Equal(t, "main", payload["base"])

		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(`{"number":1,"title":"Test draft","draft":true}`))
		require.NoError(t, err)
	}))
	defer server.Close()

	ctx := &context.TeaContext{
		Login: &config.Login{
			URL:      server.URL,
			Token:    "test-token",
			Insecure: true,
		},
		Owner: "octo",
		Repo:  "repo",
	}

	pr, err := createPullRequest(ctx, createPullRequestOption{
		Head:  "feature",
		Base:  "main",
		Title: "Test draft",
		Draft: true,
	})
	require.NoError(t, err)
	assert.True(t, pr.Draft)
	assert.Equal(t, int64(1), pr.Index)
}

func TestCreatePullRequestReturnsAPIError(t *testing.T) {
	t.Parallel()

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(`{"message":"validation failed"}`))
		require.NoError(t, err)
	}))
	defer server.Close()

	ctx := &context.TeaContext{
		Login: &config.Login{
			URL:      server.URL,
			Token:    "test-token",
			Insecure: true,
		},
		Owner: "octo",
		Repo:  "repo",
	}

	_, err := createPullRequest(ctx, createPullRequestOption{Head: "feature", Base: "main", Title: "Broken draft", Draft: true})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "validation failed")
}
