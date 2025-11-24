// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"code.gitea.io/sdk/gitea"
	"code.gitea.io/tea/modules/config"
	"code.gitea.io/tea/modules/context"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

const (
	testOwner = "testOwner"
	testRepo  = "testRepo"
)

func createTestIssue(comments int, isClosed bool) gitea.Issue {
	var issue = gitea.Issue{
		Index:   1,
		Title:   "Test issue",
		State:   gitea.StateOpen,
		Body:    "This is a test",
		Created: time.Date(2025, 31, 10, 23, 59, 59, 999999999, time.UTC),
		Updated: time.Date(2025, 1, 11, 0, 0, 0, 0, time.UTC),
		Labels: []*gitea.Label{
			{
				Name:        "example/Label1",
				Color:       "very red",
				Description: "This is an example label",
			},
			{
				Name:        "example/Label2",
				Color:       "hardly red",
				Description: "This is another example label",
			},
		},
		Comments: comments,
		Poster: &gitea.User{
			UserName: "testUser",
		},
		Assignees: []*gitea.User{
			{UserName: "testUser"},
			{UserName: "testUser3"},
		},
		HTMLURL: "<space holder>",
		Closed:  nil, //2025-11-10T21:20:19Z
	}

	if isClosed {
		var closed = time.Date(2025, 11, 10, 21, 20, 19, 0, time.UTC)
		issue.Closed = &closed
	}

	return issue

}

func createTestIssueComments(comments int) []gitea.Comment {
	baseID := 900
	var result []gitea.Comment

	for commentID := 0; commentID < comments; commentID++ {
		result = append(result, gitea.Comment{
			ID: int64(baseID + commentID),
			Poster: &gitea.User{
				UserName: "Freddy",
			},
			Body: fmt.Sprintf("This is a test comment #%v", commentID),
			Created: time.Date(2025, 11, 3, 12, 0, 0, 0, time.UTC).
				Add(time.Duration(commentID) * time.Hour),
		})
	}

	return result

}

func TestRunIssueDetailAsJSON(test *testing.T) {
	type TestCase struct {
		name         string
		issue        gitea.Issue
		comments     []gitea.Comment
		flagComments bool
		flagOutput   string
		flagOut      string
		closed       bool
	}

	cmd := cli.Command{
		Name: "test",
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:  "comments",
				Value: false,
			},
			&cli.StringFlag{
				Name:  "output",
				Value: "json",
			},
		},
	}

	testContext := context.TeaContext{
		Owner: testOwner,
		Repo:  testRepo,
		Login: &config.Login{
			Name: "testLogin",
			URL:  "http://127.0.0.1:8081",
		},
		Command: &cmd,
	}

	testCases := []TestCase{
		{
			name:         "Simple issue with no comments, no comments requested",
			issue:        createTestIssue(0, true),
			comments:     []gitea.Comment{},
			flagComments: false,
		},
		{
			name:         "Simple issue with no comments, comments requested",
			issue:        createTestIssue(0, true),
			comments:     []gitea.Comment{},
			flagComments: true,
		},
		{
			name:         "Simple issue with comments, no comments requested",
			issue:        createTestIssue(2, true),
			comments:     createTestIssueComments(2),
			flagComments: false,
		},
		{
			name:         "Simple issue with comments, comments requested",
			issue:        createTestIssue(2, true),
			comments:     createTestIssueComments(2),
			flagComments: true,
		},
		{
			name:         "Simple issue with comments, comments requested, not closed",
			issue:        createTestIssue(2, false),
			comments:     createTestIssueComments(2),
			flagComments: true,
		},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(test *testing.T) {
			//ToDo: setup local server here

			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				path := r.URL.Path
				if path == fmt.Sprintf("/api/v1/repos/%s/%s/issues/%d/comments", testOwner, testRepo, testCase.issue.Index) {
					jsonComments, err := json.Marshal(testCase.comments)
					if err != nil {
						require.NoError(test, err, "Testing setup failed: failed to marshal comments")
					}
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusOK)
					_, err = w.Write(jsonComments)
					require.NoError(test, err, "Testing setup failed: failed to write out comments")
				} else {
					http.NotFound(w, r)
				}
			})

			server := httptest.NewServer(handler)

			testContext.Login.URL = server.URL
			testCase.issue.HTMLURL = fmt.Sprintf("%s/%s/%s/issues/%d/", testContext.Login.URL, testOwner, testRepo, testCase.issue.Index)

			var outBuffer bytes.Buffer
			testContext.Writer = &outBuffer
			var errBuffer bytes.Buffer
			testContext.ErrWriter = &errBuffer

			if testCase.flagComments {
				_ = testContext.Command.Set("comments", "true")
			} else {
				_ = testContext.Command.Set("comments", "false")
			}

			err := runIssueDetailAsJSON(&testContext, &testCase.issue)

			server.Close()

			require.NoError(test, err, "Failed to run issue detail as JSON")

			out := outBuffer.String()
			errOut := errBuffer.String()

			require.Empty(test, errOut, "Unexpected error message returned from runIssueDetailAsJSON: %s", errOut)
			require.NotEmpty(test, out, "Unexpected empty output from runIssueDetailAsJSON")

			// Parse the output JSON
			var gotData map[string]interface{}
			err = json.Unmarshal([]byte(out), &gotData)

			require.NoError(test, err, "Unexpected error unmarshalling output from runIssueDetailAsJSON: %s", out)

			if assert.NotNil(test, gotData["issue"], "Issue not found in output") &&
				assert.IsType(test, map[string]interface{}{}, gotData["issue"], "Issue should be a map") {

				issueMap, _ := gotData["issue"].(map[string]interface{})

				if assert.NotNil(test, issueMap["index"], "Index not found in Issue") &&
					assert.IsType(test, float64(0), issueMap["index"], "Index should be a number - parsed as float64 from json") {
					index, _ := issueMap["index"].(float64)
					assert.Equal(test, testCase.issue.Index, int64(index), "Index does not match expected value")
				}

				if assert.NotNil(test, issueMap["title"], "Title not found in Issue") &&
					assert.IsType(test, "", issueMap["title"], "Title should be a string") {
					title, _ := issueMap["title"].(string)
					assert.Equal(test, testCase.issue.Title, title, "Title does not match expected value")

				}

				if assert.NotNil(test, issueMap["state"], "State not found in Issue") &&
					assert.IsType(test, "", issueMap["state"], "State should be a string") {
					state, _ := issueMap["state"].(string)
					assert.Equal(test, string(testCase.issue.State), state, "State does not match expected value")
				}

				if assert.NotNil(test, issueMap["created"], "Creation date not found in Issue") &&
					assert.IsType(test, "", issueMap["created"], "Created date should be a string") {
					created, _ := issueMap["created"].(string)
					assert.Equal(test, testCase.issue.Created.Format(time.RFC3339), created, "Created date does not match expected value")
				}

				if assert.NotNil(test, issueMap["user"], "User not found in Issue") &&
					assert.IsType(test, "", issueMap["user"], "User name should be a string") {
					user, _ := issueMap["user"].(string)
					assert.Equal(test, testCase.issue.Poster.UserName, user, "User name does not match expected value")
				}

				if assert.NotNil(test, issueMap["body"], "Body not found in Issue") &&
					assert.IsType(test, "", issueMap["body"], "Body should be a string") {
					body, _ := issueMap["body"].(string)
					assert.Equal(test, testCase.issue.Body, body, "Body does not match expected value")
				}

				if assert.NotNil(test, issueMap["url"], "URL not found in Issue") &&
					assert.IsType(test, "", issueMap["url"], "URL should be a string") {
					url, _ := issueMap["url"].(string)
					assert.Equal(test, testCase.issue.HTMLURL, url, "URL does not match expected value")
				}

				if testCase.issue.Closed != nil {

					if assert.NotNil(test, issueMap["closedAt"], "Closed date not found in closed Issue") &&
						assert.IsType(test, "", issueMap["closedAt"], "Closed date should be a string") {
						closed, _ := issueMap["closedAt"].(string)
						assert.Equal(test, testCase.issue.Closed.Format(time.RFC3339), closed, "Closed date does not match expected value")
					}

				} else {
					if assert.NotNil(test, issueMap["closedAt"], "Closed date not found in closed Issue") &&
						assert.IsType(test, "", issueMap["closedAt"], "Closed date should be a string") {
						closed, _ := issueMap["closedAt"].(string)
						assert.Equal(test, "", closed, "Closed date was set for open issue")
					}

				}

				if assert.NotNil(test, issueMap["labels"], "Labels not found in Issue") &&
					assert.IsType(test, []interface{}{}, issueMap["labels"], "Labels should be a array") &&
					assert.Equal(test, len(testCase.issue.Labels), len(issueMap["labels"].([]interface{})), "Labels array size does not match expected value") {
					labelsInterface, _ := issueMap["labels"].([]interface{})
					for labelIndex, labelInterface := range labelsInterface {
						if assert.IsType(test, map[string]interface{}{}, labelInterface, "Label %d shouldn't be a string map", labelIndex) {
							labelMap, _ := labelInterface.(map[string]interface{})

							if assert.NotNil(test, labelMap["name"], "Label %d has no name", labelIndex) &&
								assert.IsType(test, "", labelMap["name"], "Label %d name is of the wrong type", labelIndex) {
								labelName, _ := labelMap["name"].(string)
								assert.Equal(test, testCase.issue.Labels[labelIndex].Name, labelName, "Label %d does not match expected value", labelIndex)
							}

							if assert.NotNil(test, labelMap["description"], "Label %d has no description", labelIndex) &&
								assert.IsType(test, "", labelMap["description"], "Label %d description is of the wrong type", labelIndex) {
								labelDescription, _ := labelMap["description"].(string)
								assert.Equal(test, testCase.issue.Labels[labelIndex].Description, labelDescription, "Label %d does not match expected value", labelIndex)
							}

							if assert.NotNil(test, labelMap["color"], "Label %d has no color", labelIndex) &&
								assert.IsType(test, "", labelMap["color"], "Label %d color is of the wrong type", labelIndex) {
								labelColor, _ := labelMap["color"].(string)
								assert.Equal(test, testCase.issue.Labels[labelIndex].Color, labelColor, "Label %d does not match expected value", labelIndex)
							}

						}
					}
				}

				if assert.NotNil(test, issueMap["assignees"], "assignees not found in Issue") &&
					assert.IsType(test, []interface{}{}, issueMap["assignees"], "Assignees not a list") &&
					assert.Equal(test, len(testCase.issue.Assignees), len(issueMap["assignees"].([]interface{})), "Assignees array size does not match expected value") {
					assigneesInterface, _ := issueMap["assignees"].([]interface{})
					for assigneeIndex, assigneeInterface := range assigneesInterface {
						if assert.NotNil(test, assigneeInterface, "Assignee name %d should not be empty", assigneeIndex) &&
							assert.IsType(test, "", assigneeInterface, "Assignee name %d does not have expected type", assigneeIndex) {
							assigneeName, _ := assigneeInterface.(string)
							assert.Equal(test, testCase.issue.Assignees[assigneeIndex].UserName, assigneeName, "Assignee name %d does not match expected value", assigneeIndex)
						}
					}
				}
			}

			expectedCommentsLen := 0
			if testCase.flagComments {
				expectedCommentsLen = len(testCase.comments)
			}

			if assert.NotNil(test, gotData["comments"]) &&
				assert.IsType(test, []interface{}{}, gotData["comments"], "Comments not found in Issue") &&
				assert.Equal(test, expectedCommentsLen, len(gotData["comments"].([]interface{})), "Comments array size does not match expected value") {
				commentsInterface, _ := gotData["comments"].([]interface{})
				for commentIndex, commentInterface := range commentsInterface {
					if assert.NotNil(test, commentInterface, "Comment %d should not be empty", commentIndex) &&
						assert.IsType(test, map[string]interface{}{}, commentInterface, "Comment %d does not have expected type", commentIndex) {
						comment, _ := commentInterface.(map[string]interface{})

						if assert.NotNil(test, comment["id"], "Comment %d no ID", commentIndex) &&
							assert.IsType(test, float64(0), comment["id"], "Comment %d ID has the wrong type", commentIndex) {
							id, _ := comment["id"].(float64)
							assert.Equal(test, testCase.comments[commentIndex].ID, int64(id), "Comment %d ID does not match expected value", commentIndex)
						}

						if assert.NotNil(test, comment["author"], "Comment %d has no author", commentIndex) &&
							assert.IsType(test, "", comment["author"], "Comment %d author is of the wrong type", commentIndex) {
							author, _ := comment["author"].(string)
							assert.Equal(test, testCase.comments[commentIndex].Poster.UserName, author, "Comment %d author does not match expected value", commentIndex)
						}

						if assert.NotNil(test, comment["created"], "Comment %d has no creation Date", commentIndex) &&
							assert.IsType(test, "", comment["created"], "Comment %d created Date is of the wrong type", commentIndex) {
							created, _ := comment["created"].(string)
							assert.Equal(test, testCase.comments[commentIndex].Created.Format(time.RFC3339), created, "Comment %d created Date does not match expected value", commentIndex)
						}

						if assert.NotNil(test, comment["body"], "Comment %d has no body", commentIndex) &&
							assert.IsType(test, "", comment["body"], "Comment %d body is of the wrong type", commentIndex) {
							body, _ := comment["body"].(string)
							assert.Equal(test, testCase.comments[commentIndex].Body, body, "Comment %d body does not match expected value", commentIndex)
						}
					}
				}
			}

		})
	}

}
