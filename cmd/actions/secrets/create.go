// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package secrets

import (
	stdctx "context"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"syscall"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"

	"code.gitea.io/sdk/gitea"
	"github.com/urfave/cli/v3"
	"golang.org/x/term"
)

// CmdSecretsCreate represents a sub command to create action secrets
var CmdSecretsCreate = cli.Command{
	Name:        "create",
	Aliases:     []string{"add", "set"},
	Usage:       "Create an action secret",
	Description: "Create a secret for use in repository actions and workflows",
	ArgsUsage:   "<secret-name> [secret-value]",
	Action:      runSecretsCreate,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "file",
			Usage: "read secret value from file",
		},
		&cli.BoolFlag{
			Name:  "stdin",
			Usage: "read secret value from stdin",
		},
	}, flags.AllDefaultFlags...),
}

func runSecretsCreate(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("secret name is required")
	}

	c := context.InitCommand(cmd)
	client := c.Login.Client()

	secretName := cmd.Args().First()
	var secretValue string

	// Determine how to get the secret value
	if cmd.String("file") != "" {
		// Read from file
		content, err := os.ReadFile(cmd.String("file"))
		if err != nil {
			return fmt.Errorf("failed to read file: %w", err)
		}
		secretValue = strings.TrimSpace(string(content))
	} else if cmd.Bool("stdin") {
		// Read from stdin
		content, err := io.ReadAll(os.Stdin)
		if err != nil {
			return fmt.Errorf("failed to read from stdin: %w", err)
		}
		secretValue = strings.TrimSpace(string(content))
	} else if cmd.Args().Len() >= 2 {
		// Use provided argument
		secretValue = cmd.Args().Get(1)
	} else {
		// Interactive prompt (hidden input)
		fmt.Printf("Enter secret value for '%s': ", secretName)
		byteValue, err := term.ReadPassword(int(syscall.Stdin))
		if err != nil {
			return fmt.Errorf("failed to read secret value: %w", err)
		}
		fmt.Println() // Add newline after hidden input
		secretValue = string(byteValue)
	}

	if secretValue == "" {
		return fmt.Errorf("secret value cannot be empty")
	}

	_, err := client.CreateRepoActionSecret(c.Owner, c.Repo, gitea.CreateSecretOption{
		Name: secretName,
		Data: secretValue,
	})
	if err != nil {
		return err
	}

	fmt.Printf("Secret '%s' created successfully\n", secretName)
	return nil
}

// validateSecretName validates that a secret name follows GitHub Actions/Gitea Actions conventions
func validateSecretName(name string) error {
	if name == "" {
		return fmt.Errorf("secret name cannot be empty")
	}

	// Check for reserved prefixes
	reservedPrefixes := []string{"GITHUB_", "GITEA_"}
	for _, prefix := range reservedPrefixes {
		if strings.HasPrefix(name, prefix) {
			return fmt.Errorf("secret name cannot start with reserved prefix %s", prefix)
		}
	}

	// Secret names must be uppercase alphanumeric with underscores only
	// and cannot start with a number
	validNamePattern := regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)
	if !validNamePattern.MatchString(name) {
		return fmt.Errorf("secret name must contain only uppercase letters, numbers, and underscores, and cannot start with a number")
	}

	return nil
}

// validateSecretValue validates that a secret value is acceptable
func validateSecretValue(value string) error {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return fmt.Errorf("secret value cannot be empty or whitespace only")
	}

	// Check for reasonable size limit (64KB)
	if len(value) > 65536 {
		return fmt.Errorf("secret value is too large (maximum 64KB)")
	}

	return nil
}

// getSecretSource determines how to get the secret value and validates inputs
func getSecretSource(cmd *cli.Command, args []string) (secretName, secretValue string, needsPrompt bool, err error) {
	if len(args) == 0 {
		return "", "", false, fmt.Errorf("secret name is required")
	}

	if len(args) > 2 {
		return "", "", false, fmt.Errorf("too many arguments")
	}

	secretName = args[0]

	// Validate secret name
	if err := validateSecretName(secretName); err != nil {
		return "", "", false, err
	}

	// Determine value source
	if cmd.String("file") != "" {
		// Will read from file
		return secretName, "", false, nil
	} else if cmd.Bool("stdin") {
		// Will read from stdin
		return secretName, "", false, nil
	} else if len(args) == 2 {
		// Value provided as argument
		secretValue = args[1]
		if err := validateSecretValue(secretValue); err != nil {
			return "", "", false, err
		}
		return secretName, secretValue, false, nil
	}

	// Will need interactive prompt
	return secretName, "", true, nil
}
