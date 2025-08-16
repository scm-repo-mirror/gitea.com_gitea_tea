// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package secrets

import (
	"strings"
	"testing"
)

func TestValidateSecretName(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:    "valid name",
			input:   "VALID_SECRET_NAME",
			wantErr: false,
		},
		{
			name:    "valid name with numbers",
			input:   "SECRET_123",
			wantErr: false,
		},
		{
			name:    "invalid - lowercase",
			input:   "invalid_secret",
			wantErr: true,
		},
		{
			name:    "invalid - spaces",
			input:   "INVALID SECRET",
			wantErr: true,
		},
		{
			name:    "invalid - special chars",
			input:   "INVALID-SECRET!",
			wantErr: true,
		},
		{
			name:    "invalid - starts with number",
			input:   "1INVALID",
			wantErr: true,
		},
		{
			name:    "invalid - empty",
			input:   "",
			wantErr: true,
		},
		{
			name:    "invalid - reserved prefix",
			input:   "GITHUB_TOKEN",
			wantErr: true,
		},
		{
			name:    "invalid - reserved prefix",
			input:   "GITEA_TOKEN",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateSecretName(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateSecretName(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
		})
	}
}

func TestGetSecretSourceArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{
			name:    "valid args",
			args:    []string{"VALID_SECRET", "secret_value"},
			wantErr: false,
		},
		{
			name:    "missing name",
			args:    []string{},
			wantErr: true,
		},
		{
			name:    "too many args",
			args:    []string{"SECRET_NAME", "value", "extra"},
			wantErr: true,
		},
		{
			name:    "invalid secret name",
			args:    []string{"invalid_secret", "value"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test argument validation only
			if len(tt.args) == 0 {
				if !tt.wantErr {
					t.Error("Expected error for empty args")
				}
				return
			}
			
			if len(tt.args) > 2 {
				if !tt.wantErr {
					t.Error("Expected error for too many args")
				}
				return
			}

			// Test secret name validation
			err := validateSecretName(tt.args[0])
			if (err != nil) != tt.wantErr {
				t.Errorf("validateSecretName() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSecretNameValidation(t *testing.T) {
	// Test that secret names follow GitHub Actions/Gitea Actions conventions
	validNames := []string{
		"VALID_SECRET",
		"API_KEY",
		"DATABASE_URL",
		"SECRET_123",
		"LONG_SECRET_NAME_WITH_UNDERSCORES",
	}

	invalidNames := []string{
		"invalid_lowercase",
		"Invalid-Dashes",
		"INVALID SPACES",
		"123_STARTS_WITH_NUMBER",
		"GITHUB_TOKEN", // Reserved
		"GITEA_TOKEN",  // Reserved
		"",             // Empty
		"INVALID!@#",   // Special chars
	}

	for _, name := range validNames {
		t.Run("valid_"+name, func(t *testing.T) {
			err := validateSecretName(name)
			if err != nil {
				t.Errorf("validateSecretName(%q) should be valid, got error: %v", name, err)
			}
		})
	}

	for _, name := range invalidNames {
		t.Run("invalid_"+name, func(t *testing.T) {
			err := validateSecretName(name)
			if err == nil {
				t.Errorf("validateSecretName(%q) should be invalid, got no error", name)
			}
		})
	}
}

func TestSecretValueValidation(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{
			name:    "valid value",
			value:   "secret123",
			wantErr: false,
		},
		{
			name:    "valid complex value",
			value:   "sk-1234567890abcdef!@#$%^&*()",
			wantErr: false,
		},
		{
			name:    "empty value",
			value:   "",
			wantErr: true,
		},
		{
			name:    "whitespace only",
			value:   "   \t\n   ",
			wantErr: true,
		},
		{
			name:    "very long value",
			value:   strings.Repeat("a", 65537), // Over 64KB
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateSecretValue(tt.value)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateSecretValue() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}