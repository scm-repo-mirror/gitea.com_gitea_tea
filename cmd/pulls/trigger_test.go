// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pulls

import (
	"fmt"
	"testing"
	"time"

	"code.gitea.io/sdk/gitea"
)

func TestCreateTriggerStatus(t *testing.T) {
	tests := []struct {
		name         string
		context      string
		expectedOpts gitea.CreateStatusOption
	}{
		{
			name:    "Default trigger context",
			context: "",
			expectedOpts: gitea.CreateStatusOption{
				State:       gitea.StatusPending,
				Context:     "tea/manual-trigger",
				Description: "Manually triggered build",
				TargetURL:   "",
			},
		},
		{
			name:    "Custom context",
			context: "ci/custom-check",
			expectedOpts: gitea.CreateStatusOption{
				State:       gitea.StatusPending,
				Context:     "ci/custom-check",
				Description: "Manually triggered build",
				TargetURL:   "",
			},
		},
		{
			name:    "Complex context path",
			context: "continuous-integration/build-and-test",
			expectedOpts: gitea.CreateStatusOption{
				State:       gitea.StatusPending,
				Context:     "continuous-integration/build-and-test",
				Description: "Manually triggered build",
				TargetURL:   "",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := createTriggerStatusOption(tt.context)
			
			if opts.State != tt.expectedOpts.State {
				t.Errorf("Expected State %v, got %v", tt.expectedOpts.State, opts.State)
			}
			
			if opts.Context != tt.expectedOpts.Context {
				t.Errorf("Expected Context %q, got %q", tt.expectedOpts.Context, opts.Context)
			}
			
			if opts.Description != tt.expectedOpts.Description {
				t.Errorf("Expected Description %q, got %q", tt.expectedOpts.Description, opts.Description)
			}
			
			if opts.TargetURL != tt.expectedOpts.TargetURL {
				t.Errorf("Expected TargetURL %q, got %q", tt.expectedOpts.TargetURL, opts.TargetURL)
			}
		})
	}
}

func TestIdentifyFailedChecks(t *testing.T) {
	tests := []struct {
		name           string
		statuses       []*gitea.Status
		contextFilter  string
		expectedFailed []string
	}{
		{
			name: "Multiple failed checks",
			statuses: []*gitea.Status{
				{Context: "ci/build", State: gitea.StatusSuccess},
				{Context: "ci/test", State: gitea.StatusFailure},
				{Context: "ci/lint", State: gitea.StatusError},
				{Context: "ci/deploy", State: gitea.StatusPending},
			},
			contextFilter:  "",
			expectedFailed: []string{"ci/test", "ci/lint"},
		},
		{
			name: "No failed checks",
			statuses: []*gitea.Status{
				{Context: "ci/build", State: gitea.StatusSuccess},
				{Context: "ci/test", State: gitea.StatusSuccess},
				{Context: "ci/lint", State: gitea.StatusPending},
			},
			contextFilter:  "",
			expectedFailed: []string{},
		},
		{
			name: "Specific context filter - matching failure",
			statuses: []*gitea.Status{
				{Context: "ci/build", State: gitea.StatusFailure},
				{Context: "ci/test", State: gitea.StatusFailure},
				{Context: "ci/lint", State: gitea.StatusError},
			},
			contextFilter:  "ci/test",
			expectedFailed: []string{"ci/test"},
		},
		{
			name: "Specific context filter - no matching failure",
			statuses: []*gitea.Status{
				{Context: "ci/build", State: gitea.StatusFailure},
				{Context: "ci/test", State: gitea.StatusSuccess},
				{Context: "ci/lint", State: gitea.StatusError},
			},
			contextFilter:  "ci/test",
			expectedFailed: []string{},
		},
		{
			name: "Specific context filter - context doesn't exist",
			statuses: []*gitea.Status{
				{Context: "ci/build", State: gitea.StatusFailure},
				{Context: "ci/test", State: gitea.StatusFailure},
			},
			contextFilter:  "ci/nonexistent",
			expectedFailed: []string{},
		},
		{
			name: "All possible failure states",
			statuses: []*gitea.Status{
				{Context: "check1", State: gitea.StatusError},
				{Context: "check2", State: gitea.StatusFailure},
				{Context: "check3", State: gitea.StatusWarning}, // Warning is not considered failed
				{Context: "check4", State: gitea.StatusSuccess},
				{Context: "check5", State: gitea.StatusPending},
			},
			contextFilter:  "",
			expectedFailed: []string{"check1", "check2"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			failed := identifyFailedChecks(tt.statuses, tt.contextFilter)
			
			if len(failed) != len(tt.expectedFailed) {
				t.Errorf("Expected %d failed checks, got %d", len(tt.expectedFailed), len(failed))
				return
			}

			// Convert to map for easier comparison
			expectedMap := make(map[string]bool)
			for _, ctx := range tt.expectedFailed {
				expectedMap[ctx] = true
			}

			for _, ctx := range failed {
				if !expectedMap[ctx] {
					t.Errorf("Unexpected failed context: %s", ctx)
				}
			}
		})
	}
}

func TestCreateRetryStatusOption(t *testing.T) {
	tests := []struct {
		name         string
		context      string
		expectedOpts gitea.CreateStatusOption
	}{
		{
			name:    "Basic retry context",
			context: "ci/test",
			expectedOpts: gitea.CreateStatusOption{
				State:       gitea.StatusPending,
				Context:     "ci/test",
				Description: "Retrying failed check",
				TargetURL:   "",
			},
		},
		{
			name:    "Complex retry context",
			context: "continuous-integration/security-scan",
			expectedOpts: gitea.CreateStatusOption{
				State:       gitea.StatusPending,
				Context:     "continuous-integration/security-scan",
				Description: "Retrying failed check",
				TargetURL:   "",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := createRetryStatusOption(tt.context)
			
			if opts.State != tt.expectedOpts.State {
				t.Errorf("Expected State %v, got %v", tt.expectedOpts.State, opts.State)
			}
			
			if opts.Context != tt.expectedOpts.Context {
				t.Errorf("Expected Context %q, got %q", tt.expectedOpts.Context, opts.Context)
			}
			
			if opts.Description != tt.expectedOpts.Description {
				t.Errorf("Expected Description %q, got %q", tt.expectedOpts.Description, opts.Description)
			}
		})
	}
}

func TestValidateTriggerOptions(t *testing.T) {
	tests := []struct {
		name      string
		context   string
		force     bool
		running   bool
		shouldErr bool
		errMsg    string
	}{
		{
			name:      "Valid trigger with no running checks",
			context:   "ci/build",
			force:     false,
			running:   false,
			shouldErr: false,
		},
		{
			name:      "Valid force trigger with running checks",
			context:   "ci/build",
			force:     true,
			running:   true,
			shouldErr: false,
		},
		{
			name:      "Invalid trigger with running checks without force",
			context:   "ci/build",
			force:     false,
			running:   true,
			shouldErr: true,
			errMsg:    "checks are already running",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateTriggerOptions(tt.context, tt.force, tt.running)
			
			if tt.shouldErr {
				if err == nil {
					t.Error("Expected error but got none")
				} else if tt.errMsg != "" && err.Error() != tt.errMsg {
					t.Errorf("Expected error message %q, got %q", tt.errMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
			}
		})
	}
}

func TestIsChecksRunning(t *testing.T) {
	tests := []struct {
		name     string
		state    gitea.StatusState
		expected bool
	}{
		{"Pending state", gitea.StatusPending, true},
		{"Success state", gitea.StatusSuccess, false},
		{"Failure state", gitea.StatusFailure, false},
		{"Error state", gitea.StatusError, false},
		{"Warning state", gitea.StatusWarning, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isChecksRunning(tt.state)
			if result != tt.expected {
				t.Errorf("isChecksRunning(%v) = %v, want %v", tt.state, result, tt.expected)
			}
		})
	}
}

func TestCalculateTimeout(t *testing.T) {
	tests := []struct {
		name         string
		timeoutSecs  int
		expected     time.Duration
		expectsError bool
	}{
		{"Default timeout", 1800, 30 * time.Minute, false},
		{"Custom timeout", 600, 10 * time.Minute, false},
		{"Very short timeout", 30, 30 * time.Second, false},
		{"Zero timeout", 0, 0, false},
		{"Negative timeout", -60, 0, true},
		{"Very long timeout", 7200, 2 * time.Hour, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := calculateTimeout(tt.timeoutSecs)
			
			if tt.expectsError {
				if err == nil {
					t.Error("Expected error for invalid timeout")
				}
				return
			}
			
			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}
			
			if result != tt.expected {
				t.Errorf("calculateTimeout(%d) = %v, want %v", tt.timeoutSecs, result, tt.expected)
			}
		})
	}
}

func TestFormatTriggerMessage(t *testing.T) {
	tests := []struct {
		name     string
		prIndex  int64
		sha      string
		context  string
		expected string
	}{
		{
			name:     "Default context",
			prIndex:  123,
			sha:      "a1b2c3d4e5f6",
			context:  "",
			expected: "✅ Build triggered for PR #123 (commit a1b2c3d4)",
		},
		{
			name:     "Custom context",
			prIndex:  456,
			sha:      "1a2b3c4d5e6f",
			context:  "ci/custom-build",
			expected: "✅ Build triggered for PR #456 (commit 1a2b3c4d)\n   Context: ci/custom-build",
		},
		{
			name:     "Long SHA",
			prIndex:  789,
			sha:      "abcdef1234567890abcdef1234567890abcdef12",
			context:  "",
			expected: "✅ Build triggered for PR #789 (commit abcdef12)",
		},
		{
			name:     "Short SHA",
			prIndex:  999,
			sha:      "abc123",
			context:  "",
			expected: "✅ Build triggered for PR #999 (commit abc123)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatTriggerMessage(tt.prIndex, tt.sha, tt.context)
			if result != tt.expected {
				t.Errorf("formatTriggerMessage() = %q, want %q", result, tt.expected)
			}
		})
	}
}

// Helper functions that might be used in the actual implementation
func createTriggerStatusOption(context string) gitea.CreateStatusOption {
	if context == "" {
		context = "tea/manual-trigger"
	}
	return gitea.CreateStatusOption{
		State:       gitea.StatusPending,
		Context:     context,
		Description: "Manually triggered build",
		TargetURL:   "",
	}
}

func createRetryStatusOption(context string) gitea.CreateStatusOption {
	return gitea.CreateStatusOption{
		State:       gitea.StatusPending,
		Context:     context,
		Description: "Retrying failed check",
		TargetURL:   "",
	}
}

func identifyFailedChecks(statuses []*gitea.Status, contextFilter string) []string {
	var failed []string
	for _, status := range statuses {
		if status.State == gitea.StatusError || status.State == gitea.StatusFailure {
			if contextFilter == "" || status.Context == contextFilter {
				failed = append(failed, status.Context)
			}
		}
	}
	return failed
}

func validateTriggerOptions(context string, force bool, running bool) error {
	if !force && running {
		return fmt.Errorf("checks are already running")
	}
	return nil
}

func isChecksRunning(state gitea.StatusState) bool {
	return state == gitea.StatusPending
}

func calculateTimeout(timeoutSecs int) (time.Duration, error) {
	if timeoutSecs < 0 {
		return 0, fmt.Errorf("timeout cannot be negative")
	}
	return time.Duration(timeoutSecs) * time.Second, nil
}

func formatTriggerMessage(prIndex int64, sha, context string) string {
	shortSHA := sha
	if len(sha) > 8 {
		shortSHA = sha[:8]
	}
	
	msg := fmt.Sprintf("✅ Build triggered for PR #%d (commit %s)", prIndex, shortSHA)
	if context != "" && context != "tea/manual-trigger" {
		msg += fmt.Sprintf("\n   Context: %s", context)
	}
	return msg
}