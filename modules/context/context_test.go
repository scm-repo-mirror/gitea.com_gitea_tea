// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package context

import (
	"context"
	"testing"

	"code.gitea.io/sdk/gitea"
	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v3"
)

// TestGetListOptions tests the GetListOptions method by creating real CLI commands with pagination flags
func TestGetListOptions(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		expected gitea.ListOptions
	}{
		{
			name: "default values",
			args: []string{"test"},
			expected: gitea.ListOptions{
				Page:     1,  // default from flag
				PageSize: 30, // default from flag
			},
		},
		{
			name: "page only",
			args: []string{"test", "--page", "2"},
			expected: gitea.ListOptions{
				Page:     2,
				PageSize: 30, // default from flag
			},
		},
		{
			name: "limit only",
			args: []string{"test", "--limit", "10"},
			expected: gitea.ListOptions{
				Page:     1, // default from flag
				PageSize: 10,
			},
		},
		{
			name: "both page and limit",
			args: []string{"test", "--page", "3", "--limit", "15"},
			expected: gitea.ListOptions{
				Page:     3,
				PageSize: 15,
			},
		},
		{
			name: "short flags",
			args: []string{"test", "-p", "5", "--lm", "20"},
			expected: gitea.ListOptions{
				Page:     5,
				PageSize: 20,
			},
		},
		{
			name: "zero page with limit",
			args: []string{"test", "--page", "0", "--limit", "25"},
			expected: gitea.ListOptions{
				Page:     1, // should be corrected to 1
				PageSize: 25,
			},
		},
		{
			name: "negative limit should be normalized",
			args: []string{"test", "--page", "2", "--limit", "-5"},
			expected: gitea.ListOptions{
				Page:     2,
				PageSize: 0, // negative should be normalized to 0
			},
		},
		{
			name: "high values",
			args: []string{"test", "--page", "100", "--limit", "500"},
			expected: gitea.ListOptions{
				Page:     100,
				PageSize: 500,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create the pagination flags directly (same as in cmd/flags/generic.go)
			pageFlag := cli.IntFlag{
				Name:    "page",
				Aliases: []string{"p"},
				Usage:   "specify page",
				Value:   1,
			}
			limitFlag := cli.IntFlag{
				Name:    "limit",
				Aliases: []string{"lm"},
				Usage:   "specify limit of items per page",
				Value:   30,
			}

			// Create a real CLI command with the pagination flags
			app := &cli.Command{
				Flags: []cli.Flag{
					&pageFlag,
					&limitFlag,
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					// Create TeaContext and test GetListOptions
					teaCtx := &TeaContext{Command: cmd}
					result := teaCtx.GetListOptions()

					assert.Equal(t, tt.expected.Page, result.Page, "Page mismatch")
					assert.Equal(t, tt.expected.PageSize, result.PageSize, "PageSize mismatch")
					return nil
				},
			}

			// Run the command with the test arguments
			err := app.Run(context.Background(), tt.args)
			assert.NoError(t, err)
		})
	}
}
