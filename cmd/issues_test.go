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
	"github.com/urfave/cli/v3"
)

const (
	testOwner = "testOwner"
	testRepo  = "testRepo"
)

func createTestIssue(comments int) gitea.Issue {
	return gitea.Issue{
		Index:   1,
		Title:   "Test issue",
		State:   gitea.StateOpen,
		Body:    "This is a test",
		Created: time.Date(2025, 31, 10, 23, 59, 59, 999999999, time.UTC),
		Updated: time.Date(2025, 1, 11, 0, 0, 0, 0, time.UTC),
		Labels: []*gitea.Label{
			{
				Name: "example/Label1",
			},
			{
				Name: "example/Label2",
			},
		},
		Comments: comments,
		Poster: &gitea.User{
			UserName: "testUser",
		},
	}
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

func TestRunIssueDetailAsJSON(t *testing.T) {
	type test struct {
		name         string
		issue        gitea.Issue
		comments     []gitea.Comment
		flagComments bool
		flagOutput   string
		flagOut      string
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

	testCases := []test{
		{
			name:         "Simple issue with no comments, no comments requested",
			issue:        createTestIssue(0),
			comments:     []gitea.Comment{},
			flagComments: false,
		},
		{
			name:         "Simple issue with no comments, comments requested",
			issue:        createTestIssue(0),
			comments:     []gitea.Comment{},
			flagComments: true,
		},
		{
			name:         "Simple issue with comments, no comments requested",
			issue:        createTestIssue(2),
			comments:     createTestIssueComments(2),
			flagComments: false,
		},
		{
			name:         "Simple issue with comments, comments requested",
			issue:        createTestIssue(2),
			comments:     createTestIssueComments(2),
			flagComments: true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			//ToDo: setup local server here

			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				path := r.URL.Path
				if path == fmt.Sprintf("/api/v1/repos/%s/%s/issues/%d/comments", testOwner, testRepo, testCase.issue.Index) {
					jsonComments, err := json.Marshal(testCase.comments)
					if err != nil {
						t.Fatalf("failed to marshal comments: %v", err)
					}
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusOK)
					_, err = w.Write(jsonComments)
					if err != nil {
						println(err.Error())
					}
				} else {
					http.NotFound(w, r)
				}
			})

			server := httptest.NewServer(handler)

			testContext.Login.URL = server.URL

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

			if err != nil {
				t.Fatalf("runIssueDetailAsJSON: %v", err)
			}

			out := outBuffer.String()
			errOut := errBuffer.String()

			if errOut != "" {
				t.Fatalf("runIssueDetailAsJSON: %v", errOut)
			}

			// Parse the output JSON
			var gotData map[string]interface{}
			err = json.Unmarshal([]byte(out), &gotData)
			if err != nil {
				t.Fatalf("failed to unmarshal output: %v", err)
			}

			// Check top-level keys
			issueInterface, ok := gotData["issue"]
			if !ok {
				t.Error("missing 'issue' key")
			}
			commentsInterface, ok := gotData["comments"]
			if !ok {
				t.Error("missing 'comments' key")
			}

			// Check issue
			issueMap, ok := issueInterface.(map[string]interface{})
			if !ok {
				t.Fatal("issue is not a map")
			}

			// Check issue fields
			if index, ok := issueMap["index"].(float64); !ok || int64(index) != testCase.issue.Index {
				t.Errorf("issue index = %v, want %v", index, testCase.issue.Index)
			}
			if title, ok := issueMap["title"].(string); !ok || title != testCase.issue.Title {
				t.Errorf("issue title = %q, want %q", title, testCase.issue.Title)
			}
			if state, ok := issueMap["state"].(string); !ok || state != string(testCase.issue.State) {
				t.Errorf("issue state = %q, want %q", state, string(testCase.issue.State))
			}
			if created, ok := issueMap["created"].(string); !ok || created != testCase.issue.Created.Format(time.RFC3339) {
				t.Errorf("issue created = %q, want %q", created, testCase.issue.Created.Format(time.RFC3339))
			}
			if user, ok := issueMap["user"].(string); !ok || user != testCase.issue.Poster.UserName {
				t.Errorf("issue user = %q, want %q", user, testCase.issue.Poster.UserName)
			}
			if body, ok := issueMap["body"].(string); !ok || body != testCase.issue.Body {
				t.Errorf("issue body = %q, want %q", body, testCase.issue.Body)
			}

			// Check labels
			labelsInterface, ok := issueMap["labels"].([]interface{})
			if !ok {
				t.Fatal("labels is not a slice")
			}
			if len(labelsInterface) != len(testCase.issue.Labels) {
				t.Errorf("labels len = %d, want %d", len(labelsInterface), len(testCase.issue.Labels))
			}
			for i, labelInterface := range labelsInterface {
				label, ok := labelInterface.(string)
				if !ok || label != testCase.issue.Labels[i].Name {
					t.Errorf("label[%d] = %q, want %q", i, label, testCase.issue.Labels[i].Name)
				}
			}

			// Check comments
			commentsSlice, ok := commentsInterface.([]interface{})
			if !ok {
				t.Fatal("comments is not a slice")
			}

			expectedCommentsLen := 0
			if testCase.flagComments {
				expectedCommentsLen = len(testCase.comments)
			}
			if len(commentsSlice) != expectedCommentsLen {
				t.Errorf("comments len = %d, want %d", len(commentsSlice), expectedCommentsLen)
			}

			for i := 0; i < expectedCommentsLen; i++ {
				commentMap, ok := commentsSlice[i].(map[string]interface{})
				if !ok {
					t.Fatalf("comment[%d] is not a map", i)
				}

				if id, ok := commentMap["id"].(float64); !ok || int64(id) != testCase.comments[i].ID {
					t.Errorf("comment[%d] id = %v, want %v", i, id, testCase.comments[i].ID)
				}
				if author, ok := commentMap["author"].(string); !ok || author != testCase.comments[i].Poster.UserName {
					t.Errorf("comment[%d] author = %q, want %q", i, author, testCase.comments[i].Poster.UserName)
				}
				if created, ok := commentMap["created"].(string); !ok || created != testCase.comments[i].Created.Format(time.RFC3339) {
					t.Errorf("comment[%d] created = %q, want %q", i, created, testCase.comments[i].Created.Format(time.RFC3339))
				}
				if body, ok := commentMap["body"].(string); !ok || body != testCase.comments[i].Body {
					t.Errorf("comment[%d] body = %q, want %q", i, body, testCase.comments[i].Body)
				}
			}

		})
	}

}
