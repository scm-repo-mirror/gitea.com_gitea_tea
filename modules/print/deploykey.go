// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package print

import (
	"fmt"
	"strconv"
	"strings"

	"code.gitea.io/sdk/gitea"
)

// DeployKeysList prints a listing of deploy keys
func DeployKeysList(keys []*gitea.DeployKey, output string) {
	t := tableWithHeader(
		"ID",
		"Title",
		"Fingerprint",
		"Read Only",
		"Created",
	)

	for _, key := range keys {
		readOnly := "✗"
		if key.ReadOnly {
			readOnly = "✓"
		}

		t.addRow(
			strconv.FormatInt(key.ID, 10),
			key.Title,
			key.Fingerprint,
			readOnly,
			FormatTime(key.Created, false),
		)
	}

	t.print(output)
}

// DeployKeyDetails prints detailed information about a deploy key
func DeployKeyDetails(key *gitea.DeployKey) {
	fmt.Printf("# Deploy Key %d\n\n", key.ID)
	fmt.Printf("- **Title**: %s\n", key.Title)
	fmt.Printf("- **Fingerprint**: %s\n", key.Fingerprint)
	fmt.Printf("- **Read Only**: %t\n", key.ReadOnly)
	fmt.Printf("- **Created**: %s\n", FormatTime(key.Created, false))

	if key.Key != "" {
		// Show first and last part of the key for identification
		keyParts := strings.Fields(key.Key)
		if len(keyParts) >= 2 {
			keyType := keyParts[0]
			keyContent := keyParts[1]
			if len(keyContent) > 20 {
				keyContent = keyContent[:10] + "..." + keyContent[len(keyContent)-10:]
			}
			fmt.Printf("- **Key**: %s %s", keyType, keyContent)
			if len(keyParts) >= 3 {
				fmt.Printf(" %s", keyParts[2])
			}
			fmt.Println()
		}
	}
}
