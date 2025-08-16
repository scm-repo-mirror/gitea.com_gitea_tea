// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package variables

import (
	stdctx "context"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"code.gitea.io/tea/cmd/flags"
	"code.gitea.io/tea/modules/context"

	"github.com/urfave/cli/v3"
)

// CmdVariablesSet represents a sub command to set action variables
var CmdVariablesSet = cli.Command{
	Name:        "set",
	Aliases:     []string{"create", "update"},
	Usage:       "Set an action variable",
	Description: "Set a variable for use in repository actions and workflows",
	ArgsUsage:   "<variable-name> [variable-value]",
	Action:      runVariablesSet,
	Flags: append([]cli.Flag{
		&cli.StringFlag{
			Name:  "file",
			Usage: "read variable value from file",
		},
		&cli.BoolFlag{
			Name:  "stdin",
			Usage: "read variable value from stdin",
		},
	}, flags.AllDefaultFlags...),
}

func runVariablesSet(ctx stdctx.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("variable name is required")
	}

	c := context.InitCommand(cmd)
	client := c.Login.Client()

	variableName := cmd.Args().First()
	var variableValue string

	// Determine how to get the variable value
	if cmd.String("file") != "" {
		// Read from file
		content, err := os.ReadFile(cmd.String("file"))
		if err != nil {
			return fmt.Errorf("failed to read file: %w", err)
		}
		variableValue = strings.TrimSpace(string(content))
	} else if cmd.Bool("stdin") {
		// Read from stdin
		content, err := io.ReadAll(os.Stdin)
		if err != nil {
			return fmt.Errorf("failed to read from stdin: %w", err)
		}
		variableValue = strings.TrimSpace(string(content))
	} else if cmd.Args().Len() >= 2 {
		// Use provided argument
		variableValue = cmd.Args().Get(1)
	} else {
		// Interactive prompt
		fmt.Printf("Enter variable value for '%s': ", variableName)
		var input string
		fmt.Scanln(&input)
		variableValue = input
	}

	if variableValue == "" {
		return fmt.Errorf("variable value cannot be empty")
	}

	_, err := client.CreateRepoActionVariable(c.Owner, c.Repo, variableName, variableValue)
	if err != nil {
		return err
	}

	fmt.Printf("Variable '%s' set successfully\n", variableName)
	return nil
}

// validateVariableName validates that a variable name follows GitHub Actions/Gitea Actions conventions
func validateVariableName(name string) error {
	if name == "" {
		return fmt.Errorf("variable name cannot be empty")
	}

	// Variable names must be alphanumeric with underscores only
	// and cannot start with a number
	validNamePattern := regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)
	if !validNamePattern.MatchString(name) {
		return fmt.Errorf("variable name must contain only letters, numbers, and underscores, and cannot start with a number")
	}

	return nil
}

// validateVariableValue validates that a variable value is acceptable
func validateVariableValue(value string) error {
	// Variables can be empty or contain whitespace, unlike secrets
	
	// Check for reasonable size limit (64KB)
	if len(value) > 65536 {
		return fmt.Errorf("variable value is too large (maximum 64KB)")
	}

	return nil
}

// getVariableSource determines how to get the variable value and validates inputs
func getVariableSource(cmd *cli.Command, args []string) (variableName, variableValue string, needsPrompt bool, err error) {
	if len(args) == 0 {
		return "", "", false, fmt.Errorf("variable name is required")
	}

	if len(args) > 2 {
		return "", "", false, fmt.Errorf("too many arguments")
	}

	variableName = args[0]

	// Validate variable name
	if err := validateVariableName(variableName); err != nil {
		return "", "", false, err
	}

	// Determine value source
	if cmd.String("file") != "" {
		// Will read from file
		return variableName, "", false, nil
	} else if cmd.Bool("stdin") {
		// Will read from stdin
		return variableName, "", false, nil
	} else if len(args) == 2 {
		// Value provided as argument
		variableValue = args[1]
		if err := validateVariableValue(variableValue); err != nil {
			return "", "", false, err
		}
		return variableName, variableValue, false, nil
	}

	// Will need interactive prompt
	return variableName, "", true, nil
}
