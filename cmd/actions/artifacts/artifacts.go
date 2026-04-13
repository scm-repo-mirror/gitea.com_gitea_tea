// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package artifacts

type CreateArtifactRequest struct {
	WorkflowRunBackendId    string `json:"workflow_run_backend_id,omitempty"`
	WorkflowJobRunBackendId string `json:"workflow_job_run_backend_id,omitempty"`
	Name                    string `json:"name,omitempty"`
	ExpiresAt               string `json:"expires_at,omitempty"`
	Version                 int32  `json:"version,omitempty"`
	MimeType                string `json:"mime_type,omitempty"`
}

type CreateArtifactResponse struct {
	Ok              bool   `json:"ok,omitempty"`
	SignedUploadUrl string `json:"signedUploadUrl,omitempty"`
}

type FinalizeArtifactRequest struct {
	WorkflowRunBackendId    string `json:"workflow_run_backend_id,omitempty"`
	WorkflowJobRunBackendId string `json:"workflow_job_run_backend_id,omitempty"`
	Name                    string `json:"name,omitempty"`
	Size                    int64  `json:"size,omitempty"`
	Hash                    string `json:"hash,omitempty"`
}

type FinalizeArtifactResponse struct {
	Ok         bool  `json:"ok,omitempty"`
	ArtifactId int64 `json:"artifact_id,omitempty"`
}

type ListArtifactsRequest struct {
	WorkflowRunBackendId    string `json:"workflow_run_backend_id,omitempty"`
	WorkflowJobRunBackendId string `json:"workflow_job_run_backend_id,omitempty"`
	NameFilter              string `json:"name_filter,omitempty"`
	IdFilter                int64  `json:"id_filter,omitempty"`
}

type ListArtifactsResponse struct {
	Artifacts []*ListArtifactsResponse_MonolithArtifact `json:"artifacts,omitempty"`
}

type ListArtifactsResponse_MonolithArtifact struct {
	WorkflowRunBackendId    string `json:"workflow_run_backend_id,omitempty"`
	WorkflowJobRunBackendId string `json:"workflow_job_run_backend_id,omitempty"`
	DatabaseId              int64  `json:"database_id,omitempty"`
	Name                    string `json:"name,omitempty"`
	Size                    int64  `json:"size,omitempty"`
	CreatedAt               string `json:"created_at,omitempty"`
}

type GetSignedArtifactURLRequest struct {
	WorkflowRunBackendId    string `json:"workflow_run_backend_id,omitempty"`
	WorkflowJobRunBackendId string `json:"workflow_job_run_backend_id,omitempty"`
	Name                    string `json:"name,omitempty"`
}

type GetSignedArtifactURLResponse struct {
	SignedUrl string `json:"signed_url,omitempty"`
}

type DeleteArtifactRequest struct {
	WorkflowRunBackendId    string `json:"workflow_run_backend_id,omitempty"`
	WorkflowJobRunBackendId string `json:"workflow_job_run_backend_id,omitempty"`
	Name                    string `json:"name,omitempty"`
}

type DeleteArtifactResponse struct {
	Ok         bool  `json:"ok,omitempty"`
	ArtifactId int64 `json:"artifact_id,omitempty"`
}
