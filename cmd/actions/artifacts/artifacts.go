// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package artifacts

type createArtifactRequest struct {
	WorkflowRunBackendId    string `json:"workflow_run_backend_id,omitempty"`
	WorkflowJobRunBackendId string `json:"workflow_job_run_backend_id,omitempty"`
	Name                    string `json:"name,omitempty"`
	ExpiresAt               string `json:"expires_at,omitempty"`
	Version                 int32  `json:"version,omitempty"`
	MimeType                string `json:"mime_type,omitempty"`
}

type createArtifactResponse struct {
	Ok              bool   `json:"ok,omitempty"`
	SignedUploadUrl string `json:"signedUploadUrl,omitempty"`
}

type finalizeArtifactRequest struct {
	WorkflowRunBackendId    string `json:"workflow_run_backend_id,omitempty"`
	WorkflowJobRunBackendId string `json:"workflow_job_run_backend_id,omitempty"`
	Name                    string `json:"name,omitempty"`
	Size                    int64  `json:"size,omitempty"`
	Hash                    string `json:"hash,omitempty"`
}

type finalizeArtifactResponse struct {
	Ok bool `json:"ok,omitempty"`
}

type getSignedArtifactURLRequest struct {
	WorkflowRunBackendId    string `json:"workflow_run_backend_id,omitempty"`
	WorkflowJobRunBackendId string `json:"workflow_job_run_backend_id,omitempty"`
	Name                    string `json:"name,omitempty"`
}

type getSignedArtifactURLResponse struct {
	SignedUrl string `json:"signedUrl,omitempty"`
}
