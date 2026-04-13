// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package artifacts

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/urfave/cli/v3"
)

func toProtoJSON(m any) io.Reader {
	resp, _ := json.Marshal(m)
	buf := bytes.Buffer{}
	buf.Write(resp)
	return &buf
}

func ParseScp(token string) (string, string, error) {
	parsedToken, _, err := jwt.NewParser().ParseUnverified(token, jwt.MapClaims{})
	if err != nil {
		return "", "", err
	}
	c, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok {
		return "", "", fmt.Errorf("invalid token")
	} else {
		scps := strings.Split((c)["scp"].(string), ",")
		for _, scp := range scps {
			if strings.HasPrefix(scp, "Actions.Results:") {
				sxp := strings.Split(scp, ":")
				return sxp[1], sxp[2], nil
			}
		}
		return "", "", fmt.Errorf("invalid scp")
	}
}

// CmdArtifactUpload represents a sub command to artifacts
var CmdArtifactUpload = cli.Command{
	Name:        "upload",
	Aliases:     []string{"upload", "u"},
	Usage:       "List repository workflows",
	Description: "List workflows in the repository with their status",
	Action:      RunArtifactUpload,
	Flags: []cli.Flag{
		&cli.StringFlag{Name: "name", Value: "artifact"},
		&cli.StringFlag{Name: "file", Value: "", Required: true},
		&cli.StringFlag{Name: "mime", Value: "application/zip"},
	},
}

// RunArtifactUpload uploads actions artifacts
func RunArtifactUpload(ctx context.Context, cmd *cli.Command) error {
	return uploadArtifact(cmd.String("name"), cmd.String("file"), cmd.String("mime"))
}

func uploadArtifact(name, file, mime string) error {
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
	runid, jobid, err := ParseScp(token)
	if err != nil {
		return err
	}
	var version int32 = 4
	if mime != "application/zip" {
		version = 7
	}
	req, err := http.NewRequest("POST", results+"twirp/github.actions.results.api.v1.ArtifactService/CreateArtifact", toProtoJSON(&CreateArtifactRequest{
		Version:                 version,
		Name:                    name,
		WorkflowRunBackendId:    runid,
		WorkflowJobRunBackendId: jobid,
		MimeType:                mime,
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
	var uploadResp CreateArtifactResponse
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	err = json.Unmarshal(data, &uploadResp)
	if err != nil {
		return err
	}
	// get upload url
	url := uploadResp.SignedUploadUrl + "&comp=block&blockId=" + base64.RawURLEncoding.EncodeToString([]byte("main"))

	// upload artifact chunk
	hash := sha256.New()
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	st, err := f.Stat()
	if err != nil {
		return err
	}

	req, err = http.NewRequest("PUT", url, io.TeeReader(f, hash))
	if err != nil {
		return err
	}
	req.ContentLength = st.Size()
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusOK {
		return errors.New("failed to upload artifact")
	}

	sha := hash.Sum(nil)

	// confirm artifact upload
	req, err = http.NewRequest("POST", results+"twirp/github.actions.results.api.v1.ArtifactService/FinalizeArtifact", toProtoJSON(&FinalizeArtifactRequest{
		Name:                    "artifact",
		Size:                    st.Size(),
		Hash:                    "sha256:" + hex.EncodeToString(sha[:]),
		WorkflowRunBackendId:    runid,
		WorkflowJobRunBackendId: jobid,
	}))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return errors.New("failed to finalize artifact")
	}
	var finalizeResp FinalizeArtifactResponse
	data, err = io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	err = json.Unmarshal(data, &finalizeResp)
	if err != nil {
		return err
	}
	return nil
}
