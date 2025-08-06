// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package print

import (
	"fmt"
	"strconv"

	"code.gitea.io/sdk/gitea"
)

// CollaboratorsList prints a listing of collaborators
func CollaboratorsList(collaborators []*gitea.User, output string) {
	t := tableWithHeader(
		"ID",
		"Username",
		"Full Name",
		"Email",
	)

	for _, user := range collaborators {
		t.addRow(
			strconv.FormatInt(user.ID, 10),
			user.UserName,
			user.FullName,
			user.Email,
		)
	}

	t.print(output)
}

// CollaboratorPermission prints detailed information about a collaborator's permissions
func CollaboratorPermission(username string, permission *gitea.CollaboratorPermissionResult) {
	fmt.Printf("# Collaborator: %s\n\n", username)
	fmt.Printf("- **Permission**: %s\n", permission.Permission)
	fmt.Printf("- **Role**: %s\n", permission.Role)
}
