// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	"testing"

	"code.gitea.io/sdk/gitea"
)

func TestIsPRRelatedHook(t *testing.T) {
	tests := []struct {
		name     string
		hook     *gitea.Hook
		expected bool
	}{
		{
			name:     "Nil hook",
			hook:     nil,
			expected: false,
		},
		{
			name: "Hook with no events",
			hook: &gitea.Hook{
				ID:     1,
				Events: nil,
			},
			expected: false,
		},
		{
			name: "Hook with empty events",
			hook: &gitea.Hook{
				ID:     2,
				Events: []string{},
			},
			expected: false,
		},
		{
			name: "Hook with pull_request event",
			hook: &gitea.Hook{
				ID:     3,
				Events: []string{"pull_request"},
			},
			expected: true,
		},
		{
			name: "Hook with multiple PR events",
			hook: &gitea.Hook{
				ID:     4,
				Events: []string{"pull_request", "pull_request_review_approved", "push"},
			},
			expected: true,
		},
		{
			name: "Hook with PR review events",
			hook: &gitea.Hook{
				ID:     5,
				Events: []string{"pull_request_review_approved", "pull_request_comment"},
			},
			expected: true,
		},
		{
			name: "Hook with non-PR events",
			hook: &gitea.Hook{
				ID:     6,
				Events: []string{"push", "issues", "create"},
			},
			expected: false,
		},
		{
			name: "Hook with pull in event name",
			hook: &gitea.Hook{
				ID:     7,
				Events: []string{"pull_request_sync"},
			},
			expected: true,
		},
		{
			name: "Hook with pr in event name",
			hook: &gitea.Hook{
				ID:     8,
				Events: []string{"pr_opened"},
			},
			expected: true,
		},
		{
			name: "Hook with case variations",
			hook: &gitea.Hook{
				ID:     9,
				Events: []string{"Pull_Request", "PR_COMMENT"},
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isPRRelatedHook(tt.hook)
			if result != tt.expected {
				t.Errorf("isPRRelatedHook() = %v, expected %v", result, tt.expected)
			}
		})
	}
}

func TestHasPREvents(t *testing.T) {
	tests := []struct {
		name     string
		events   []string
		expected bool
	}{
		{
			name:     "Empty events",
			events:   []string{},
			expected: false,
		},
		{
			name:     "Nil events",
			events:   nil,
			expected: false,
		},
		{
			name:     "Events with pull_request",
			events:   []string{"pull_request"},
			expected: true,
		},
		{
			name:     "Events with PR variations",
			events:   []string{"pr_opened", "pr_closed"},
			expected: true,
		},
		{
			name:     "Events with pull variations",
			events:   []string{"pull_request_sync", "pull_review"},
			expected: true,
		},
		{
			name:     "Events without PR",
			events:   []string{"push", "issues", "create"},
			expected: false,
		},
		{
			name:     "Mixed events with PR",
			events:   []string{"push", "pull_request", "issues"},
			expected: true,
		},
		{
			name:     "Case insensitive matching",
			events:   []string{"PULL_REQUEST", "PR_COMMENT"},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := hasPREvents(tt.events)
			if result != tt.expected {
				t.Errorf("hasPREvents() = %v, expected %v", result, tt.expected)
			}
		})
	}
}

func TestGetPRWebhookTemplate(t *testing.T) {
	tests := []struct {
		name     string
		template string
		expected []string
	}{
		{
			name:     "CI-CD template",
			template: "ci-cd",
			expected: []string{
				"pull_request",
				"pull_request_sync",
				"pull_request_review_approved",
			},
		},
		{
			name:     "CICD template variant",
			template: "cicd",
			expected: []string{
				"pull_request",
				"pull_request_sync",
				"pull_request_review_approved",
			},
		},
		{
			name:     "Notification template",
			template: "notification",
			expected: []string{
				"pull_request",
				"pull_request_comment",
				"pull_request_review_approved",
				"pull_request_review_rejected",
				"pull_request_assigned",
			},
		},
		{
			name:     "Notify template variant",
			template: "notify",
			expected: []string{
				"pull_request",
				"pull_request_comment",
				"pull_request_review_approved",
				"pull_request_review_rejected",
				"pull_request_assigned",
			},
		},
		{
			name:     "Integration template",
			template: "integration",
			expected: []string{
				"pull_request",
				"pull_request_sync",
				"pull_request_comment",
				"pull_request_review_approved",
				"pull_request_review_rejected",
				"pull_request_assigned",
				"pull_request_label",
				"pull_request_milestone",
			},
		},
		{
			name:     "Auto template variant",
			template: "auto",
			expected: []string{
				"pull_request",
				"pull_request_sync",
				"pull_request_comment",
				"pull_request_review_approved",
				"pull_request_review_rejected",
				"pull_request_assigned",
				"pull_request_label",
				"pull_request_milestone",
			},
		},
		{
			name:     "Minimal template",
			template: "minimal",
			expected: []string{"pull_request"},
		},
		{
			name:     "Min template variant",
			template: "min",
			expected: []string{"pull_request"},
		},
		{
			name:     "Unknown template",
			template: "unknown",
			expected: []string{"pull_request"},
		},
		{
			name:     "Empty template",
			template: "",
			expected: []string{"pull_request"},
		},
		{
			name:     "Case insensitive template",
			template: "CI-CD",
			expected: []string{
				"pull_request",
				"pull_request_sync",
				"pull_request_review_approved",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := getPRWebhookTemplate(tt.template)
			if len(result) != len(tt.expected) {
				t.Errorf("getPRWebhookTemplate() returned %d events, expected %d", len(result), len(tt.expected))
				return
			}

			for i, event := range result {
				if event != tt.expected[i] {
					t.Errorf("getPRWebhookTemplate() event[%d] = %s, expected %s", i, event, tt.expected[i])
				}
			}
		})
	}
}

func TestParseWebhookID(t *testing.T) {
	tests := []struct {
		name        string
		idStr       string
		expectedID  int64
		expectedErr bool
	}{
		{
			name:        "Valid positive ID",
			idStr:       "123",
			expectedID:  123,
			expectedErr: false,
		},
		{
			name:        "Valid single digit ID",
			idStr:       "1",
			expectedID:  1,
			expectedErr: false,
		},
		{
			name:        "Valid large ID",
			idStr:       "999999",
			expectedID:  999999,
			expectedErr: false,
		},
		{
			name:        "Empty ID string",
			idStr:       "",
			expectedID:  0,
			expectedErr: true,
		},
		{
			name:        "Zero ID",
			idStr:       "0",
			expectedID:  0,
			expectedErr: true,
		},
		{
			name:        "Negative ID",
			idStr:       "-1",
			expectedID:  0,
			expectedErr: true,
		},
		{
			name:        "Non-numeric ID",
			idStr:       "abc",
			expectedID:  0,
			expectedErr: true,
		},
		{
			name:        "Mixed alphanumeric ID",
			idStr:       "123abc",
			expectedID:  0,
			expectedErr: true,
		},
		{
			name:        "Float ID",
			idStr:       "123.456",
			expectedID:  0,
			expectedErr: true,
		},
		{
			name:        "Whitespace ID",
			idStr:       "   ",
			expectedID:  0,
			expectedErr: true,
		},
		{
			name:        "ID with leading zeros",
			idStr:       "0123",
			expectedID:  123,
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseWebhookID(tt.idStr)

			if tt.expectedErr {
				if err == nil {
					t.Errorf("parseWebhookID() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("parseWebhookID() unexpected error: %v", err)
				return
			}

			if result != tt.expectedID {
				t.Errorf("parseWebhookID() = %d, expected %d", result, tt.expectedID)
			}
		})
	}
}

func TestWebhookTemplateCompleteness(t *testing.T) {
	// Ensure all templates return at least one event
	templates := []string{"ci-cd", "cicd", "notification", "notify", "integration", "auto", "minimal", "min", "unknown", ""}

	for _, template := range templates {
		t.Run("Template_"+template, func(t *testing.T) {
			events := getPRWebhookTemplate(template)
			if len(events) == 0 {
				t.Errorf("Template %s returned no events", template)
			}

			// Ensure all returned events are PR-related
			if !hasPREvents(events) {
				t.Errorf("Template %s returned non-PR events: %v", template, events)
			}

			// Ensure all events contain pull_request as base event
			found := false
			for _, event := range events {
				if event == "pull_request" {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("Template %s doesn't include base pull_request event", template)
			}
		})
	}
}

func TestWebhookEventValidation(t *testing.T) {
	// Test that common PR event names are recognized
	prEvents := []string{
		"pull_request",
		"pull_request_opened",
		"pull_request_closed",
		"pull_request_sync",
		"pull_request_comment",
		"pull_request_review_approved",
		"pull_request_review_rejected",
		"pull_request_assigned",
		"pull_request_label",
		"pull_request_milestone",
		"pr_opened",
		"pr_closed",
		"pr_comment",
		"PR_OPENED",
		"Pull_Request",
	}

	for _, event := range prEvents {
		t.Run("Event_"+event, func(t *testing.T) {
			if !hasPREvents([]string{event}) {
				t.Errorf("Event %s should be recognized as PR-related", event)
			}
		})
	}

	// Test that non-PR events are not recognized
	nonPREvents := []string{
		"push",
		"issues",
		"create",
		"delete",
		"fork",
		"release",
		"wiki",
		"repository",
	}

	for _, event := range nonPREvents {
		t.Run("NonPREvent_"+event, func(t *testing.T) {
			if hasPREvents([]string{event}) {
				t.Errorf("Event %s should not be recognized as PR-related", event)
			}
		})
	}
}

func TestWebhookHookStructure(t *testing.T) {
	// Test with realistic hook structure
	hook := &gitea.Hook{
		ID:       123,
		Type:     "gitea",
		Config:   map[string]string{"url": "https://example.com/webhook"},
		Events:   []string{"pull_request", "push"},
		Active:   true,
	}

	if !isPRRelatedHook(hook) {
		t.Error("Hook with pull_request event should be recognized as PR-related")
	}

	// Test hook with only non-PR events
	hook.Events = []string{"push", "issues"}
	if isPRRelatedHook(hook) {
		t.Error("Hook without PR events should not be recognized as PR-related")
	}
}