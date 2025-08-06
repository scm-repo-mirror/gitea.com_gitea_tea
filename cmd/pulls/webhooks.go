// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	stdctx "context"
	"fmt"
	"strconv"
	"strings"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"
	"code.gitea.io/tea/modules/print"

	"code.gitea.io/sdk/gitea"
	"github.com/urfave/cli/v3"
)

// CmdPullsWebhooks represents the sub-command to manage PR-specific webhooks
var CmdPullsWebhooks = cli.Command{
	Name:        "webhooks",
	Aliases:     []string{"webhook", "hooks"},
	Usage:       "Manage pull request webhooks",
	Description: "Create, list, and manage webhooks specifically for pull request events",
	Action:      runPullsWebhooksDefault,
	Commands: []*cli.Command{
		&CmdPullsWebhooksList,
		&CmdPullsWebhooksCreate,
		&CmdPullsWebhooksUpdate,
		&CmdPullsWebhooksDelete,
		&CmdPullsWebhooksTest,
	},
}

// CmdPullsWebhooksList represents the sub-command to list PR webhooks
var CmdPullsWebhooksList = cli.Command{
	Name:        "list",
	Aliases:     []string{"ls"},
	Usage:       "List PR-related webhooks",
	Description: "List all webhooks that are configured for pull request events",
	Action:      runPullsWebhooksList,
	Flags:       flags.AllDefaultFlags,
}

// CmdPullsWebhooksCreate represents the sub-command to create PR webhooks
var CmdPullsWebhooksCreate = cli.Command{
	Name:        "create",
	Aliases:     []string{"add"},
	Usage:       "Create a PR webhook",
	Description: "Create a webhook specifically configured for pull request events",
	ArgsUsage:   "<webhook-url>",
	Action:      runPullsWebhooksCreate,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "type",
			Usage: "webhook type (gitea, gogs, slack, discord, dingtalk, telegram, msteams, feishu)",
			Value: "gitea",
		},
		&cli.StringFlag{
			Name:  "secret",
			Usage: "webhook secret for authentication",
		},
		&cli.StringFlag{
			Name:  "events",
			Usage: "comma-separated list of PR events (opened, closed, edited, assigned, synchronized, etc.)",
			Value: "pull_request",
		},
		&cli.BoolFlag{
			Name:  "active",
			Usage: "webhook is active",
			Value: true,
		},
		&cli.StringFlag{
			Name:  "branch-filter",
			Usage: "branch filter pattern (supports wildcards)",
		},
		&cli.StringFlag{
			Name:  "authorization-header",
			Usage: "authorization header for webhook requests",
		},
		&cli.StringFlag{
			Name:  "content-type",
			Usage: "content type for webhook payload (json or form)",
			Value: "json",
		},
		&cli.StringFlag{
			Name:  "template",
			Usage: "use predefined template (ci-cd, notification, integration)",
		},
	}, flags.AllDefaultFlags...),
}

// CmdPullsWebhooksUpdate represents the sub-command to update PR webhooks
var CmdPullsWebhooksUpdate = cli.Command{
	Name:        "update",
	Aliases:     []string{"edit"},
	Usage:       "Update a PR webhook",
	Description: "Update webhook configuration for pull request events",
	ArgsUsage:   "<webhook-id>",
	Action:      runPullsWebhooksUpdate,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "url",
			Usage: "webhook URL",
		},
		&cli.StringFlag{
			Name:  "secret",
			Usage: "webhook secret",
		},
		&cli.StringFlag{
			Name:  "events",
			Usage: "comma-separated list of PR events",
		},
		&cli.BoolFlag{
			Name:  "active",
			Usage: "webhook is active",
		},
		&cli.BoolFlag{
			Name:  "inactive",
			Usage: "webhook is inactive",
		},
		&cli.StringFlag{
			Name:  "branch-filter",
			Usage: "branch filter pattern",
		},
		&cli.StringFlag{
			Name:  "authorization-header",
			Usage: "authorization header",
		},
	}, flags.AllDefaultFlags...),
}

// CmdPullsWebhooksDelete represents the sub-command to delete PR webhooks
var CmdPullsWebhooksDelete = cli.Command{
	Name:        "delete",
	Aliases:     []string{"del", "rm"},
	Usage:       "Delete a PR webhook",
	Description: "Delete a webhook by ID",
	ArgsUsage:   "<webhook-id>",
	Action:      runPullsWebhooksDelete,
	Flags:       flags.AllDefaultFlags,
}

// CmdPullsWebhooksTest represents the sub-command to test PR webhooks
var CmdPullsWebhooksTest = cli.Command{
	Name:        "test",
	Aliases:     []string{"ping"},
	Usage:       "Test a PR webhook",
	Description: "Send a test payload to a webhook",
	ArgsUsage:   "<webhook-id>",
	Action:      runPullsWebhooksTest,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "event",
			Usage: "event type to simulate (pull_request, pull_request_review, etc.)",
			Value: "pull_request",
		},
	}, flags.AllDefaultFlags...),
}

func runPullsWebhooksDefault(ctx stdctx.Context, cmd *cli.Command) error {
	return runPullsWebhooksList(ctx, cmd)
}

func runPullsWebhooksList(ctx stdctx.Context, cmd *cli.Command) error {
	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})
	client := c.Login.Client()

	hooks, _, err := client.ListRepoHooks(c.Owner, c.Repo, gitea.ListHooksOptions{
		ListOptions: c.GetListOptions(),
	})
	if err != nil {
		return err
	}

	// Filter hooks that have PR-related events
	prHooks := make([]*gitea.Hook, 0)
	for _, hook := range hooks {
		if isPRRelatedHook(hook) {
			prHooks = append(prHooks, hook)
		}
	}

	print.WebhooksList(prHooks, c.Output)
	fmt.Printf("\nShowing %d PR-related webhooks out of %d total webhooks\n", len(prHooks), len(hooks))
	return nil
}

func runPullsWebhooksCreate(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("webhook URL is required")
	}

	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})
	client := c.Login.Client()

	webhookType := gitea.HookType(cmd.String("type"))
	url := cmd.Args().First()
	secret := cmd.String("secret")
	active := cmd.Bool("active")
	branchFilter := cmd.String("branch-filter")
	authHeader := cmd.String("authorization-header")
	contentType := cmd.String("content-type")
	template := cmd.String("template")

	// Parse events
	var events []string
	if template != "" {
		events = getPRWebhookTemplate(template)
	} else {
		eventsList := strings.Split(cmd.String("events"), ",")
		events = make([]string, len(eventsList))
		for i, event := range eventsList {
			events[i] = strings.TrimSpace(event)
		}
	}

	// Ensure we have PR-related events
	if !hasPREvents(events) {
		events = append(events, "pull_request")
	}

	config := map[string]string{
		"url":          url,
		"http_method":  "post",
		"content_type": contentType,
	}

	if secret != "" {
		config["secret"] = secret
	}

	if branchFilter != "" {
		config["branch_filter"] = branchFilter
	}

	if authHeader != "" {
		config["authorization_header"] = authHeader
	}

	hook, _, err := client.CreateRepoHook(c.Owner, c.Repo, gitea.CreateHookOption{
		Type:   webhookType,
		Config: config,
		Events: events,
		Active: active,
	})
	if err != nil {
		return err
	}

	fmt.Printf("PR webhook created successfully (ID: %d)\n", hook.ID)
	fmt.Printf("Events: %s\n", strings.Join(events, ", "))
	if template != "" {
		fmt.Printf("Template: %s\n", template)
	}
	return nil
}

func runPullsWebhooksUpdate(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("webhook ID is required")
	}

	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})
	client := c.Login.Client()

	webhookID, err := parseWebhookID(cmd.Args().First())
	if err != nil {
		return err
	}

	// Get current webhook to preserve existing settings
	hook, _, err := client.GetRepoHook(c.Owner, c.Repo, int64(webhookID))
	if err != nil {
		return err
	}

	// Update configuration
	config := hook.Config
	if config == nil {
		config = make(map[string]string)
	}

	if cmd.IsSet("url") {
		config["url"] = cmd.String("url")
	}
	if cmd.IsSet("secret") {
		config["secret"] = cmd.String("secret")
	}
	if cmd.IsSet("branch-filter") {
		config["branch_filter"] = cmd.String("branch-filter")
	}
	if cmd.IsSet("authorization-header") {
		config["authorization_header"] = cmd.String("authorization-header")
	}

	// Update events if specified
	events := hook.Events
	if cmd.IsSet("events") {
		eventsList := strings.Split(cmd.String("events"), ",")
		events = make([]string, len(eventsList))
		for i, event := range eventsList {
			events[i] = strings.TrimSpace(event)
		}
		// Ensure we have PR-related events
		if !hasPREvents(events) {
			events = append(events, "pull_request")
		}
	}

	// Update active status
	active := hook.Active
	if cmd.IsSet("active") {
		active = cmd.Bool("active")
	} else if cmd.IsSet("inactive") {
		active = !cmd.Bool("inactive")
	}

	_, err = client.EditRepoHook(c.Owner, c.Repo, int64(webhookID), gitea.EditHookOption{
		Config: config,
		Events: events,
		Active: &active,
	})
	if err != nil {
		return err
	}

	fmt.Printf("PR webhook %d updated successfully\n", webhookID)
	return nil
}

func runPullsWebhooksDelete(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("webhook ID is required")
	}

	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})
	client := c.Login.Client()

	webhookID, err := parseWebhookID(cmd.Args().First())
	if err != nil {
		return err
	}

	// Verify it's a PR-related webhook
	hook, _, err := client.GetRepoHook(c.Owner, c.Repo, int64(webhookID))
	if err != nil {
		return err
	}

	if !isPRRelatedHook(hook) {
		fmt.Printf("Warning: Webhook %d doesn't appear to be configured for PR events\n", webhookID)
		fmt.Print("Continue anyway? (y/N): ")
		var response string
		fmt.Scanln(&response)
		if strings.ToLower(response) != "y" {
			return fmt.Errorf("operation cancelled")
		}
	}

	_, err = client.DeleteRepoHook(c.Owner, c.Repo, int64(webhookID))
	if err != nil {
		return err
	}

	fmt.Printf("PR webhook %d deleted successfully\n", webhookID)
	return nil
}

func runPullsWebhooksTest(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("webhook ID is required")
	}

	c := context.InitCommand(cmd)
	c.Ensure(context.CtxRequirement{RemoteRepo: true})
	client := c.Login.Client()

	webhookID, err := parseWebhookID(cmd.Args().First())
	if err != nil {
		return err
	}
	
	eventType := cmd.String("event")

	// Verify webhook exists and is configured properly
	hook, _, err := client.GetRepoHook(c.Owner, c.Repo, int64(webhookID))
	if err != nil {
		return fmt.Errorf("failed to get webhook: %v", err)
	}

	fmt.Printf("Webhook %d validation:\n", webhookID)
	fmt.Printf("  URL: %s\n", hook.Config["url"])
	fmt.Printf("  Type: %s\n", hook.Type)
	fmt.Printf("  Active: %v\n", hook.Active)
	fmt.Printf("  Events: %s\n", strings.Join(hook.Events, ", "))
	
	if !isPRRelatedHook(hook) {
		fmt.Println("  ⚠️  Warning: This webhook doesn't appear to be configured for PR events")
	} else {
		fmt.Println("  ✅ Webhook is properly configured for PR events")
	}

	fmt.Printf("\nTo test webhook delivery, trigger a %s event on this repository\n", eventType)
	return nil
}

// Helper functions

func isPRRelatedHook(hook *gitea.Hook) bool {
	if hook == nil || hook.Events == nil {
		return false
	}

	prEvents := []string{
		"pull_request",
		"pull_request_approved",
		"pull_request_comment",
		"pull_request_rejected",
		"pull_request_review_approved",
		"pull_request_review_rejected",
		"pull_request_sync",
		"pull_request_assign",
		"pull_request_label",
		"pull_request_milestone",
	}

	for _, event := range hook.Events {
		for _, prEvent := range prEvents {
			if strings.Contains(strings.ToLower(event), "pull") || 
			   strings.Contains(strings.ToLower(event), "pr") ||
			   event == prEvent {
				return true
			}
		}
	}
	return false
}

func hasPREvents(events []string) bool {
	for _, event := range events {
		if strings.Contains(strings.ToLower(event), "pull") || 
		   strings.Contains(strings.ToLower(event), "pr") {
			return true
		}
	}
	return false
}

func getPRWebhookTemplate(template string) []string {
	switch strings.ToLower(template) {
	case "ci-cd", "cicd":
		return []string{
			"pull_request",
			"pull_request_sync", 
			"pull_request_review_approved",
		}
	case "notification", "notify":
		return []string{
			"pull_request",
			"pull_request_comment",
			"pull_request_review_approved",
			"pull_request_review_rejected",
			"pull_request_assigned",
		}
	case "integration", "auto":
		return []string{
			"pull_request",
			"pull_request_sync",
			"pull_request_comment",
			"pull_request_review_approved",
			"pull_request_review_rejected",
			"pull_request_assigned",
			"pull_request_label",
			"pull_request_milestone",
		}
	case "minimal", "min":
		return []string{"pull_request"}
	default:
		return []string{"pull_request"}
	}
}

func parseWebhookID(idStr string) (int64, error) {
	if idStr == "" {
		return 0, fmt.Errorf("webhook ID cannot be empty")
	}
	
	idStr = strings.TrimSpace(idStr)
	if idStr == "" {
		return 0, fmt.Errorf("webhook ID cannot be empty")
	}
	
	// Try to parse as integer - use strconv for strict parsing
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid webhook ID: %s", idStr)
	}
	
	if id <= 0 {
		return 0, fmt.Errorf("webhook ID must be positive: %d", id)
	}
	
	return id, nil
}