-- name: UpsertStorageProviderSettings :one
INSERT INTO document_sign.storage_provider_settings (
    tenant_id, provider, is_enabled, bucket, region, endpoint, access_key_id, secret_access_key,
    use_ssl, force_path_style, object_prefix, public_base_url, max_file_size_bytes,
    allowed_content_types, created_by, updated_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8,
    $9, $10, $11, $12, $13, $14, $15, $15
)
ON CONFLICT (tenant_id) WHERE inactive = FALSE DO UPDATE SET
    provider = EXCLUDED.provider,
    is_enabled = EXCLUDED.is_enabled,
    bucket = EXCLUDED.bucket,
    region = EXCLUDED.region,
    endpoint = EXCLUDED.endpoint,
    access_key_id = EXCLUDED.access_key_id,
    secret_access_key = EXCLUDED.secret_access_key,
    use_ssl = EXCLUDED.use_ssl,
    force_path_style = EXCLUDED.force_path_style,
    object_prefix = EXCLUDED.object_prefix,
    public_base_url = EXCLUDED.public_base_url,
    max_file_size_bytes = EXCLUDED.max_file_size_bytes,
    allowed_content_types = EXCLUDED.allowed_content_types,
    updated_by = EXCLUDED.updated_by
RETURNING *;

-- name: GetStorageProviderSettings :one
SELECT * FROM document_sign.storage_provider_settings
WHERE tenant_id = $1 AND inactive = FALSE
LIMIT 1;

-- name: UpdateStorageProviderTestResult :one
UPDATE document_sign.storage_provider_settings
SET last_test_status = $3,
    last_test_message = $4,
    last_tested_at = now(),
    updated_by = $5
WHERE tenant_id = $1 AND id = $2 AND inactive = FALSE
RETURNING *;

-- name: UpsertESignProviderSettings :one
INSERT INTO document_sign.e_sign_provider_settings (
    tenant_id, provider, display_name, is_enabled, environment, base_url, client_id,
    api_key, api_secret, webhook_secret, callback_url, default_signature_mode,
    max_retry_attempts, retry_backoff_seconds, metadata, created_by, updated_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11, $12,
    $13, $14, $15, $16, $16
)
ON CONFLICT (tenant_id, provider) WHERE inactive = FALSE DO UPDATE SET
    display_name = EXCLUDED.display_name,
    is_enabled = EXCLUDED.is_enabled,
    environment = EXCLUDED.environment,
    base_url = EXCLUDED.base_url,
    client_id = EXCLUDED.client_id,
    api_key = EXCLUDED.api_key,
    api_secret = EXCLUDED.api_secret,
    webhook_secret = EXCLUDED.webhook_secret,
    callback_url = EXCLUDED.callback_url,
    default_signature_mode = EXCLUDED.default_signature_mode,
    max_retry_attempts = EXCLUDED.max_retry_attempts,
    retry_backoff_seconds = EXCLUDED.retry_backoff_seconds,
    metadata = EXCLUDED.metadata,
    updated_by = EXCLUDED.updated_by
RETURNING *;

-- name: ListESignProviderSettings :many
SELECT * FROM document_sign.e_sign_provider_settings
WHERE tenant_id = $1 AND inactive = FALSE
ORDER BY display_name ASC;

-- name: GetESignProviderSettings :one
SELECT * FROM document_sign.e_sign_provider_settings
WHERE tenant_id = $1 AND id = $2 AND inactive = FALSE;

-- name: GetESignProviderSettingsByProvider :one
SELECT * FROM document_sign.e_sign_provider_settings
WHERE tenant_id = $1 AND provider = $2 AND inactive = FALSE;

-- name: UpdateESignProviderTestResult :one
UPDATE document_sign.e_sign_provider_settings
SET last_test_status = $3,
    last_test_message = $4,
    last_tested_at = now(),
    updated_by = $5
WHERE tenant_id = $1 AND id = $2 AND inactive = FALSE
RETURNING *;

-- name: UpsertESignProviderStepLink :one
INSERT INTO document_sign.e_sign_provider_step_links (
    tenant_id, workflow_step_id, provider_settings_id, provider_step_type, signature_mode,
    require_signed_document, require_audit_certificate, metadata, created_by, updated_by
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, $8, $9, $9
)
ON CONFLICT (tenant_id, workflow_step_id) WHERE inactive = FALSE DO UPDATE SET
    provider_settings_id = EXCLUDED.provider_settings_id,
    provider_step_type = EXCLUDED.provider_step_type,
    signature_mode = EXCLUDED.signature_mode,
    require_signed_document = EXCLUDED.require_signed_document,
    require_audit_certificate = EXCLUDED.require_audit_certificate,
    metadata = EXCLUDED.metadata,
    updated_by = EXCLUDED.updated_by
RETURNING *;

-- name: ListESignProviderStepLinks :many
SELECT * FROM document_sign.e_sign_provider_step_links
WHERE tenant_id = $1
  AND (sqlc.narg('workflow_step_id')::uuid IS NULL OR workflow_step_id = sqlc.narg('workflow_step_id')::uuid)
  AND inactive = FALSE
ORDER BY created_at DESC;

-- name: GetESignProviderStepLinkByWorkflowStep :one
SELECT * FROM document_sign.e_sign_provider_step_links
WHERE tenant_id = $1 AND workflow_step_id = $2 AND inactive = FALSE;

-- name: CreateESignProviderRequest :one
INSERT INTO document_sign.e_sign_provider_requests (
    tenant_id, request_id, request_step_id, provider_settings_id, provider,
    provider_reference, provider_signer_reference, status, provider_status,
    redirect_url, last_error, retry_count, next_retry_at, metadata, created_by, updated_by
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, $8, $9,
    $10, $11, $12, $13, $14, $15, $15
)
ON CONFLICT (tenant_id, request_step_id) WHERE inactive = FALSE DO UPDATE SET
    provider_settings_id = EXCLUDED.provider_settings_id,
    provider = EXCLUDED.provider,
    provider_reference = EXCLUDED.provider_reference,
    provider_signer_reference = EXCLUDED.provider_signer_reference,
    status = EXCLUDED.status,
    provider_status = EXCLUDED.provider_status,
    redirect_url = EXCLUDED.redirect_url,
    last_error = EXCLUDED.last_error,
    retry_count = EXCLUDED.retry_count,
    next_retry_at = EXCLUDED.next_retry_at,
    metadata = EXCLUDED.metadata,
    updated_by = EXCLUDED.updated_by
RETURNING *;

-- name: ListESignProviderRequestsByRequest :many
SELECT * FROM document_sign.e_sign_provider_requests
WHERE tenant_id = $1 AND request_id = $2 AND inactive = FALSE
ORDER BY created_at DESC;

-- name: GetESignProviderRequestByStep :one
SELECT * FROM document_sign.e_sign_provider_requests
WHERE tenant_id = $1 AND request_step_id = $2 AND inactive = FALSE;

-- name: GetESignProviderRequestByReference :one
SELECT * FROM document_sign.e_sign_provider_requests
WHERE provider = $1 AND provider_reference = $2 AND inactive = FALSE
LIMIT 1;

-- name: UpdateESignProviderRequestStatus :one
UPDATE document_sign.e_sign_provider_requests
SET status = $4,
    provider_status = $5,
    redirect_url = $6,
    signed_artifact_id = $7,
    audit_artifact_id = $8,
    last_error = $9,
    retry_count = $10,
    next_retry_at = $11,
    completed_at = CASE WHEN $4 = 'completed' THEN now() ELSE completed_at END,
    metadata = $12,
    updated_by = $13
WHERE tenant_id = $1 AND id = $2 AND request_step_id = $3 AND inactive = FALSE
RETURNING *;

-- name: CreateESignProviderWebhookEvent :one
INSERT INTO document_sign.e_sign_provider_webhook_events (
    tenant_id, provider_settings_id, provider_request_id, request_id, request_step_id,
    provider, provider_reference, event_type, signature_valid, received_signature,
    payload, processed_at, processing_error, created_by, updated_by
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, $8, $9, $10,
    $11, $12, $13, $14, $14
)
RETURNING *;

-- name: ListESignProviderWebhookEvents :many
SELECT * FROM document_sign.e_sign_provider_webhook_events
WHERE tenant_id = $1
  AND (sqlc.narg('request_id')::uuid IS NULL OR request_id = sqlc.narg('request_id')::uuid)
  AND inactive = FALSE
ORDER BY created_at DESC;

-- name: CreateTemplate :one
INSERT INTO document_sign.templates (
    tenant_id, code, name, description, document_type, subject, body_html,
    default_workflow_id, metadata, is_active, created_by, updated_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11, $11
)
RETURNING *;

-- name: ListTemplates :many
SELECT * FROM document_sign.templates
WHERE tenant_id = $1
  AND inactive = FALSE
  AND (sqlc.narg('document_type')::text IS NULL OR document_type = sqlc.narg('document_type')::text)
  AND (sqlc.narg('search')::text IS NULL OR name ILIKE '%' || sqlc.narg('search')::text || '%' OR code ILIKE '%' || sqlc.narg('search')::text || '%')
ORDER BY name ASC;

-- name: GetTemplate :one
SELECT * FROM document_sign.templates
WHERE tenant_id = $1 AND id = $2 AND inactive = FALSE;

-- name: UpdateTemplate :one
UPDATE document_sign.templates
SET code = $3,
    name = $4,
    description = $5,
    document_type = $6,
    subject = $7,
    body_html = $8,
    default_workflow_id = $9,
    metadata = $10,
    is_active = $11,
    updated_by = $12
WHERE tenant_id = $1 AND id = $2 AND inactive = FALSE
RETURNING *;

-- name: CreateWorkflow :one
INSERT INTO document_sign.workflow_definitions (
    tenant_id, code, name, description, document_type, initiator_kind,
    initiator_value, is_default, is_active, metadata, created_by, updated_by
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10, $11, $11
)
RETURNING *;

-- name: ListWorkflows :many
SELECT * FROM document_sign.workflow_definitions
WHERE tenant_id = $1
  AND inactive = FALSE
  AND (sqlc.narg('document_type')::text IS NULL OR document_type = sqlc.narg('document_type')::text)
  AND (sqlc.narg('search')::text IS NULL OR name ILIKE '%' || sqlc.narg('search')::text || '%' OR code ILIKE '%' || sqlc.narg('search')::text || '%')
ORDER BY name ASC;

-- name: GetWorkflow :one
SELECT * FROM document_sign.workflow_definitions
WHERE tenant_id = $1 AND id = $2 AND inactive = FALSE;

-- name: UpdateWorkflow :one
UPDATE document_sign.workflow_definitions
SET code = $3,
    name = $4,
    description = $5,
    document_type = $6,
    initiator_kind = $7,
    initiator_value = $8,
    is_default = $9,
    is_active = $10,
    metadata = $11,
    updated_by = $12
WHERE tenant_id = $1 AND id = $2 AND inactive = FALSE
RETURNING *;

-- name: CreateWorkflowStep :one
INSERT INTO document_sign.workflow_steps (
    tenant_id, workflow_id, step_order, step_key, name, step_type, routing_mode,
    actor_kind, actor_value, required, allow_delegate, reminder_after_hours,
    escalation_after_hours, metadata, created_by, updated_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11, $12,
    $13, $14, $15, $15
)
RETURNING *;

-- name: ListWorkflowSteps :many
SELECT * FROM document_sign.workflow_steps
WHERE tenant_id = $1 AND workflow_id = $2 AND inactive = FALSE
ORDER BY step_order ASC, created_at ASC;

-- name: DeleteWorkflowSteps :exec
UPDATE document_sign.workflow_steps
SET inactive = TRUE, updated_by = $3
WHERE tenant_id = $1 AND workflow_id = $2 AND inactive = FALSE;

-- name: CreateRequest :one
INSERT INTO document_sign.requests (
    tenant_id, template_id, workflow_id, title, status, current_step_order,
    source_module, source_entity_type, source_entity_id, requester_user_id,
    requester_email, metadata, created_by, updated_by
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10,
    $11, $12, $13, $13
)
RETURNING *;

-- name: ListRequests :many
SELECT * FROM document_sign.requests
WHERE tenant_id = $1
  AND inactive = FALSE
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
  AND (sqlc.narg('source_module')::text IS NULL OR source_module = sqlc.narg('source_module')::text)
  AND (sqlc.narg('source_entity_type')::text IS NULL OR source_entity_type = sqlc.narg('source_entity_type')::text)
  AND (sqlc.narg('source_entity_id')::uuid IS NULL OR source_entity_id = sqlc.narg('source_entity_id')::uuid)
  AND (sqlc.narg('search')::text IS NULL OR title ILIKE '%' || sqlc.narg('search')::text || '%')
ORDER BY updated_at DESC;

-- name: GetRequest :one
SELECT * FROM document_sign.requests
WHERE tenant_id = $1 AND id = $2 AND inactive = FALSE;

-- name: UpdateRequestStatus :one
UPDATE document_sign.requests
SET status = $3,
    current_step_order = $4,
    completed_at = CASE WHEN $3 = 'completed' THEN now() ELSE completed_at END,
    rejected_at = CASE WHEN $3 = 'rejected' THEN now() ELSE rejected_at END,
    recalled_at = CASE WHEN $3 = 'recalled' THEN now() ELSE recalled_at END,
    updated_by = $5
WHERE tenant_id = $1 AND id = $2 AND inactive = FALSE
RETURNING *;

-- name: UpdateRequestDocumentPath :one
UPDATE document_sign.requests
SET document_path = sqlc.arg('document_path')::text,
    signed_document_path = CASE WHEN sqlc.arg('signed')::boolean THEN sqlc.arg('document_path')::text ELSE signed_document_path END,
    updated_by = sqlc.arg('updated_by')
WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id') AND inactive = FALSE
RETURNING *;

-- name: CreateRequestStep :one
INSERT INTO document_sign.request_steps (
    tenant_id, request_id, workflow_step_id, step_order, step_key, name, step_type,
    routing_mode, actor_kind, actor_value, assigned_user_id, assigned_email, status,
    action_token, metadata, created_by, updated_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11, $12, $13,
    $14, $15, $16, $16
)
RETURNING *;

-- name: ListRequestSteps :many
SELECT * FROM document_sign.request_steps
WHERE tenant_id = $1 AND request_id = $2 AND inactive = FALSE
ORDER BY step_order ASC, created_at ASC;

-- name: GetRequestStep :one
SELECT * FROM document_sign.request_steps
WHERE tenant_id = $1 AND id = $2 AND inactive = FALSE;

-- name: GetRequestStepByToken :one
SELECT * FROM document_sign.request_steps
WHERE action_token = $1 AND inactive = FALSE;

-- name: UpdateRequestStepStatus :one
UPDATE document_sign.request_steps
SET status = $3,
    acted_by_user_id = $4,
    acted_by_email = $5,
    acted_at = now(),
    signature_name = $6,
    signature_method = $7,
    signature_hash = $8,
    comments = $9,
    updated_by = $4
WHERE tenant_id = $1 AND id = $2 AND inactive = FALSE
RETURNING *;

-- name: ActivateRequestStepsByOrder :exec
UPDATE document_sign.request_steps
SET status = 'pending',
    updated_by = $4
WHERE tenant_id = $1
  AND request_id = $2
  AND step_order = $3
  AND status = 'waiting'
  AND inactive = FALSE;

-- name: CreateArtifact :one
INSERT INTO document_sign.artifacts (
    tenant_id, request_id, artifact_type, file_name, content_type,
    storage_path, checksum_sha256, size_bytes, metadata, created_by, updated_by
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, $8, $9, $10, $10
)
RETURNING *;

-- name: ListArtifacts :many
SELECT * FROM document_sign.artifacts
WHERE tenant_id = $1 AND request_id = $2 AND inactive = FALSE
ORDER BY created_at DESC;

-- name: CreateEvent :one
INSERT INTO document_sign.events (
    tenant_id, request_id, request_step_id, action, from_status, to_status,
    actor_user_id, actor_email, ip_address, user_agent, comments, metadata, created_by, updated_by
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10, $11, $12, $13, $13
)
RETURNING *;

-- name: ListEvents :many
SELECT * FROM document_sign.events
WHERE tenant_id = $1
  AND (sqlc.narg('request_id')::uuid IS NULL OR request_id = sqlc.narg('request_id')::uuid)
  AND inactive = FALSE
ORDER BY created_at DESC;
