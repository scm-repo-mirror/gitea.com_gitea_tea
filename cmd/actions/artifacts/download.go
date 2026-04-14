// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package artifacts

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/urfave/cli/v3"
)

// CmdArtifactDownload represents a sub command to artifacts
var CmdArtifactDownload = cli.Command{
	Name:        "download",
	Aliases:     []string{"d"},
	Usage:       "Download a single actions artifact",
	Description: "Download a single actions artifact by name and target file in an  actions step",
	Action:      RunArtifactUpload,
	Flags: []cli.Flag{
		&cli.StringFlag{Name: "name", Value: "artifact"},
		&cli.StringFlag{Name: "file", Value: "", Required: true},
	},
}

// CmdArtifactDownload downloads actions artifacts
func RunArtifactDownload(ctx context.Context, cmd *cli.Command) error {
	return downloadArtifact(cmd.String("name"), cmd.String("file"))
}

func downloadArtifact(name, file string) error {
	token, ok := os.LookupEnv("ACTIONS_RUNTIME_TOKEN")
	if !ok {
		panic("ACTIONS_RUNTIME_TOKEN not set")
	}
	results, ok := os.LookupEnv("ACTIONS_RESULTS_URL")
	if !ok {
		panic("ACTIONS_RESULTS_URL not set")
	}
	if !strings.HasSuffix(results, "/") {
		results += "/"
	}
	runid, jobid, err := parseScp(token)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", results+"twirp/github.actions.results.api.v1.ArtifactService/GetSignedArtifactURL", toProtoJSON(&getSignedArtifactURLRequest{
		Name:                    name,
		WorkflowRunBackendId:    runid,
		WorkflowJobRunBackendId: jobid,
	}))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return errors.New("failed to create upload artifact request")
	}
	var downloadResp getSignedArtifactURLResponse
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	err = json.Unmarshal(data, &downloadResp)
	if err != nil {
		return err
	}
	// get download url
	url := downloadResp.SignedUrl

	// download artifact chunk
	hash := sha256.New()
	f, err := os.Create(file)
	if err != nil {
		return err
	}
	req, err = http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusOK {
		return errors.New("failed to download artifact")
	}

	io.Copy(f, io.TeeReader(resp.Body, hash))

	sha := hash.Sum(nil)
	println(sha)
	return nil
}
