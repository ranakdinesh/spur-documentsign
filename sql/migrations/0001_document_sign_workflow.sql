CREATE SCHEMA IF NOT EXISTS document_sign;

CREATE OR REPLACE FUNCTION document_sign.set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE IF NOT EXISTS document_sign.storage_provider_settings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES auth.tenants(id) ON DELETE CASCADE,
    provider TEXT NOT NULL DEFAULT 'minio',
    is_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    bucket TEXT NOT NULL,
    region TEXT,
    endpoint TEXT,
    access_key_id TEXT,
    secret_access_key TEXT,
    use_ssl BOOLEAN NOT NULL DEFAULT TRUE,
    force_path_style BOOLEAN NOT NULL DEFAULT FALSE,
    object_prefix TEXT,
    public_base_url TEXT,
    max_file_size_bytes BIGINT NOT NULL DEFAULT 26214400,
    allowed_content_types TEXT NOT NULL DEFAULT 'application/pdf,image/png,image/jpeg,application/vnd.openxmlformats-officedocument.wordprocessingml.document',
    last_test_status TEXT,
    last_test_message TEXT,
    last_tested_at TIMESTAMPTZ,
    inactive BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_by UUID,
    CONSTRAINT storage_provider_settings_provider_check CHECK (provider IN ('minio', 's3')),
    CONSTRAINT storage_provider_settings_bucket_check CHECK (btrim(bucket) <> ''),
    CONSTRAINT storage_provider_settings_max_file_size_check CHECK (max_file_size_bytes >= 0)
);

CREATE UNIQUE INDEX IF NOT EXISTS storage_provider_settings_tenant_active_idx
    ON document_sign.storage_provider_settings (tenant_id)
    WHERE inactive = FALSE;

CREATE TABLE IF NOT EXISTS document_sign.templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES auth.tenants(id) ON DELETE CASCADE,
    code TEXT NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    document_type TEXT NOT NULL,
    subject TEXT,
    body_html TEXT,
    default_workflow_id UUID,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    inactive BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_by UUID,
    CONSTRAINT templates_code_check CHECK (btrim(code) <> ''),
    CONSTRAINT templates_name_check CHECK (btrim(name) <> ''),
    CONSTRAINT templates_document_type_check CHECK (btrim(document_type) <> ''),
    CONSTRAINT templates_metadata_object_check CHECK (jsonb_typeof(metadata) = 'object')
);

CREATE UNIQUE INDEX IF NOT EXISTS templates_tenant_code_idx
    ON document_sign.templates (tenant_id, lower(code))
    WHERE inactive = FALSE;

CREATE TABLE IF NOT EXISTS document_sign.workflow_definitions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES auth.tenants(id) ON DELETE CASCADE,
    code TEXT NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    document_type TEXT,
    initiator_kind TEXT NOT NULL DEFAULT 'permission',
    initiator_value TEXT,
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    inactive BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_by UUID,
    CONSTRAINT workflow_definitions_code_check CHECK (btrim(code) <> ''),
    CONSTRAINT workflow_definitions_name_check CHECK (btrim(name) <> ''),
    CONSTRAINT workflow_definitions_initiator_kind_check CHECK (initiator_kind IN ('permission', 'role', 'user', 'any_authenticated')),
    CONSTRAINT workflow_definitions_metadata_object_check CHECK (jsonb_typeof(metadata) = 'object')
);

CREATE UNIQUE INDEX IF NOT EXISTS workflow_definitions_tenant_code_idx
    ON document_sign.workflow_definitions (tenant_id, lower(code))
    WHERE inactive = FALSE;

CREATE TABLE IF NOT EXISTS document_sign.workflow_steps (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES auth.tenants(id) ON DELETE CASCADE,
    workflow_id UUID NOT NULL REFERENCES document_sign.workflow_definitions(id) ON DELETE CASCADE,
    step_order INTEGER NOT NULL,
    step_key TEXT NOT NULL,
    name TEXT NOT NULL,
    step_type TEXT NOT NULL,
    routing_mode TEXT NOT NULL DEFAULT 'sequential',
    actor_kind TEXT NOT NULL,
    actor_value TEXT,
    required BOOLEAN NOT NULL DEFAULT TRUE,
    allow_delegate BOOLEAN NOT NULL DEFAULT FALSE,
    reminder_after_hours INTEGER NOT NULL DEFAULT 24,
    escalation_after_hours INTEGER NOT NULL DEFAULT 72,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    inactive BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_by UUID,
    CONSTRAINT workflow_steps_order_check CHECK (step_order > 0),
    CONSTRAINT workflow_steps_key_check CHECK (btrim(step_key) <> ''),
    CONSTRAINT workflow_steps_name_check CHECK (btrim(name) <> ''),
    CONSTRAINT workflow_steps_type_check CHECK (step_type IN ('approval', 'review', 'signature', 'cc')),
    CONSTRAINT workflow_steps_routing_check CHECK (routing_mode IN ('sequential', 'parallel')),
    CONSTRAINT workflow_steps_actor_kind_check CHECK (actor_kind IN ('role', 'user', 'requester', 'manager', 'external_email')),
    CONSTRAINT workflow_steps_metadata_object_check CHECK (jsonb_typeof(metadata) = 'object')
);

CREATE UNIQUE INDEX IF NOT EXISTS workflow_steps_workflow_order_key_idx
    ON document_sign.workflow_steps (workflow_id, step_order, step_key)
    WHERE inactive = FALSE;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'templates_default_workflow_fk'
          AND conrelid = 'document_sign.templates'::regclass
    ) THEN
        ALTER TABLE document_sign.templates
            ADD CONSTRAINT templates_default_workflow_fk
            FOREIGN KEY (default_workflow_id) REFERENCES document_sign.workflow_definitions(id) ON DELETE SET NULL;
    END IF;
END;
$$;

CREATE TABLE IF NOT EXISTS document_sign.requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES auth.tenants(id) ON DELETE CASCADE,
    template_id UUID REFERENCES document_sign.templates(id) ON DELETE SET NULL,
    workflow_id UUID NOT NULL REFERENCES document_sign.workflow_definitions(id) ON DELETE RESTRICT,
    title TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'draft',
    current_step_order INTEGER,
    source_module TEXT,
    source_entity_type TEXT,
    source_entity_id UUID,
    requester_user_id UUID,
    requester_email TEXT,
    document_path TEXT,
    signed_document_path TEXT,
    completed_at TIMESTAMPTZ,
    recalled_at TIMESTAMPTZ,
    rejected_at TIMESTAMPTZ,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    inactive BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_by UUID,
    CONSTRAINT requests_title_check CHECK (btrim(title) <> ''),
    CONSTRAINT requests_status_check CHECK (status IN ('draft', 'pending', 'completed', 'rejected', 'recalled', 'cancelled')),
    CONSTRAINT requests_metadata_object_check CHECK (jsonb_typeof(metadata) = 'object')
);

CREATE INDEX IF NOT EXISTS requests_tenant_status_idx
    ON document_sign.requests (tenant_id, status, updated_at DESC)
    WHERE inactive = FALSE;

CREATE INDEX IF NOT EXISTS requests_source_idx
    ON document_sign.requests (tenant_id, source_module, source_entity_type, source_entity_id)
    WHERE inactive = FALSE;

CREATE TABLE IF NOT EXISTS document_sign.request_steps (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES auth.tenants(id) ON DELETE CASCADE,
    request_id UUID NOT NULL REFERENCES document_sign.requests(id) ON DELETE CASCADE,
    workflow_step_id UUID REFERENCES document_sign.workflow_steps(id) ON DELETE SET NULL,
    step_order INTEGER NOT NULL,
    step_key TEXT NOT NULL,
    name TEXT NOT NULL,
    step_type TEXT NOT NULL,
    routing_mode TEXT NOT NULL DEFAULT 'sequential',
    actor_kind TEXT NOT NULL,
    actor_value TEXT,
    assigned_user_id UUID,
    assigned_email TEXT,
    status TEXT NOT NULL DEFAULT 'waiting',
    action_token TEXT,
    acted_by_user_id UUID,
    acted_by_email TEXT,
    acted_at TIMESTAMPTZ,
    signature_name TEXT,
    signature_method TEXT,
    signature_hash TEXT,
    comments TEXT,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    inactive BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_by UUID,
    CONSTRAINT request_steps_order_check CHECK (step_order > 0),
    CONSTRAINT request_steps_type_check CHECK (step_type IN ('approval', 'review', 'signature', 'cc')),
    CONSTRAINT request_steps_routing_check CHECK (routing_mode IN ('sequential', 'parallel')),
    CONSTRAINT request_steps_actor_kind_check CHECK (actor_kind IN ('role', 'user', 'requester', 'manager', 'external_email')),
    CONSTRAINT request_steps_status_check CHECK (status IN ('waiting', 'pending', 'approved', 'reviewed', 'signed', 'rejected', 'skipped')),
    CONSTRAINT request_steps_metadata_object_check CHECK (jsonb_typeof(metadata) = 'object')
);

CREATE INDEX IF NOT EXISTS request_steps_request_order_idx
    ON document_sign.request_steps (tenant_id, request_id, step_order)
    WHERE inactive = FALSE;

CREATE UNIQUE INDEX IF NOT EXISTS request_steps_action_token_idx
    ON document_sign.request_steps (action_token)
    WHERE action_token IS NOT NULL AND inactive = FALSE;

CREATE TABLE IF NOT EXISTS document_sign.artifacts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES auth.tenants(id) ON DELETE CASCADE,
    request_id UUID NOT NULL REFERENCES document_sign.requests(id) ON DELETE CASCADE,
    artifact_type TEXT NOT NULL,
    file_name TEXT NOT NULL,
    content_type TEXT NOT NULL,
    storage_path TEXT NOT NULL,
    checksum_sha256 TEXT,
    size_bytes BIGINT NOT NULL DEFAULT 0,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    inactive BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_by UUID,
    CONSTRAINT artifacts_type_check CHECK (artifact_type IN ('source', 'signed', 'audit', 'attachment')),
    CONSTRAINT artifacts_file_name_check CHECK (btrim(file_name) <> ''),
    CONSTRAINT artifacts_content_type_check CHECK (btrim(content_type) <> ''),
    CONSTRAINT artifacts_storage_path_check CHECK (btrim(storage_path) <> ''),
    CONSTRAINT artifacts_size_check CHECK (size_bytes >= 0),
    CONSTRAINT artifacts_metadata_object_check CHECK (jsonb_typeof(metadata) = 'object')
);

CREATE INDEX IF NOT EXISTS artifacts_request_idx
    ON document_sign.artifacts (tenant_id, request_id, artifact_type, created_at DESC)
    WHERE inactive = FALSE;

CREATE TABLE IF NOT EXISTS document_sign.events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES auth.tenants(id) ON DELETE CASCADE,
    request_id UUID REFERENCES document_sign.requests(id) ON DELETE CASCADE,
    request_step_id UUID REFERENCES document_sign.request_steps(id) ON DELETE SET NULL,
    action TEXT NOT NULL,
    from_status TEXT,
    to_status TEXT,
    actor_user_id UUID,
    actor_email TEXT,
    ip_address INET,
    user_agent TEXT,
    comments TEXT,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    inactive BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_by UUID,
    CONSTRAINT events_action_check CHECK (btrim(action) <> ''),
    CONSTRAINT events_metadata_object_check CHECK (jsonb_typeof(metadata) = 'object')
);

CREATE INDEX IF NOT EXISTS events_request_idx
    ON document_sign.events (tenant_id, request_id, created_at DESC)
    WHERE inactive = FALSE;

DROP TRIGGER IF EXISTS trg_storage_provider_settings_updated_at ON document_sign.storage_provider_settings;
CREATE TRIGGER trg_storage_provider_settings_updated_at BEFORE UPDATE ON document_sign.storage_provider_settings FOR EACH ROW EXECUTE FUNCTION document_sign.set_updated_at();
DROP TRIGGER IF EXISTS trg_templates_updated_at ON document_sign.templates;
CREATE TRIGGER trg_templates_updated_at BEFORE UPDATE ON document_sign.templates FOR EACH ROW EXECUTE FUNCTION document_sign.set_updated_at();
DROP TRIGGER IF EXISTS trg_workflow_definitions_updated_at ON document_sign.workflow_definitions;
CREATE TRIGGER trg_workflow_definitions_updated_at BEFORE UPDATE ON document_sign.workflow_definitions FOR EACH ROW EXECUTE FUNCTION document_sign.set_updated_at();
DROP TRIGGER IF EXISTS trg_workflow_steps_updated_at ON document_sign.workflow_steps;
CREATE TRIGGER trg_workflow_steps_updated_at BEFORE UPDATE ON document_sign.workflow_steps FOR EACH ROW EXECUTE FUNCTION document_sign.set_updated_at();
DROP TRIGGER IF EXISTS trg_requests_updated_at ON document_sign.requests;
CREATE TRIGGER trg_requests_updated_at BEFORE UPDATE ON document_sign.requests FOR EACH ROW EXECUTE FUNCTION document_sign.set_updated_at();
DROP TRIGGER IF EXISTS trg_request_steps_updated_at ON document_sign.request_steps;
CREATE TRIGGER trg_request_steps_updated_at BEFORE UPDATE ON document_sign.request_steps FOR EACH ROW EXECUTE FUNCTION document_sign.set_updated_at();
DROP TRIGGER IF EXISTS trg_artifacts_updated_at ON document_sign.artifacts;
CREATE TRIGGER trg_artifacts_updated_at BEFORE UPDATE ON document_sign.artifacts FOR EACH ROW EXECUTE FUNCTION document_sign.set_updated_at();
DROP TRIGGER IF EXISTS trg_events_updated_at ON document_sign.events;
CREATE TRIGGER trg_events_updated_at BEFORE UPDATE ON document_sign.events FOR EACH ROW EXECUTE FUNCTION document_sign.set_updated_at();

ALTER TABLE document_sign.storage_provider_settings ENABLE ROW LEVEL SECURITY;
ALTER TABLE document_sign.templates ENABLE ROW LEVEL SECURITY;
ALTER TABLE document_sign.workflow_definitions ENABLE ROW LEVEL SECURITY;
ALTER TABLE document_sign.workflow_steps ENABLE ROW LEVEL SECURITY;
ALTER TABLE document_sign.requests ENABLE ROW LEVEL SECURITY;
ALTER TABLE document_sign.request_steps ENABLE ROW LEVEL SECURITY;
ALTER TABLE document_sign.artifacts ENABLE ROW LEVEL SECURITY;
ALTER TABLE document_sign.events ENABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS storage_provider_settings_tenant_isolation ON document_sign.storage_provider_settings;
CREATE POLICY storage_provider_settings_tenant_isolation ON document_sign.storage_provider_settings USING (current_setting('app.is_super_admin', true) = 'true' OR tenant_id::text = current_setting('app.tenant_id', true)) WITH CHECK (current_setting('app.is_super_admin', true) = 'true' OR tenant_id::text = current_setting('app.tenant_id', true));
DROP POLICY IF EXISTS templates_tenant_isolation ON document_sign.templates;
CREATE POLICY templates_tenant_isolation ON document_sign.templates USING (current_setting('app.is_super_admin', true) = 'true' OR tenant_id::text = current_setting('app.tenant_id', true)) WITH CHECK (current_setting('app.is_super_admin', true) = 'true' OR tenant_id::text = current_setting('app.tenant_id', true));
DROP POLICY IF EXISTS workflow_definitions_tenant_isolation ON document_sign.workflow_definitions;
CREATE POLICY workflow_definitions_tenant_isolation ON document_sign.workflow_definitions USING (current_setting('app.is_super_admin', true) = 'true' OR tenant_id::text = current_setting('app.tenant_id', true)) WITH CHECK (current_setting('app.is_super_admin', true) = 'true' OR tenant_id::text = current_setting('app.tenant_id', true));
DROP POLICY IF EXISTS workflow_steps_tenant_isolation ON document_sign.workflow_steps;
CREATE POLICY workflow_steps_tenant_isolation ON document_sign.workflow_steps USING (current_setting('app.is_super_admin', true) = 'true' OR tenant_id::text = current_setting('app.tenant_id', true)) WITH CHECK (current_setting('app.is_super_admin', true) = 'true' OR tenant_id::text = current_setting('app.tenant_id', true));
DROP POLICY IF EXISTS requests_tenant_isolation ON document_sign.requests;
CREATE POLICY requests_tenant_isolation ON document_sign.requests USING (current_setting('app.is_super_admin', true) = 'true' OR tenant_id::text = current_setting('app.tenant_id', true)) WITH CHECK (current_setting('app.is_super_admin', true) = 'true' OR tenant_id::text = current_setting('app.tenant_id', true));
DROP POLICY IF EXISTS request_steps_tenant_isolation ON document_sign.request_steps;
CREATE POLICY request_steps_tenant_isolation ON document_sign.request_steps USING (current_setting('app.is_super_admin', true) = 'true' OR tenant_id::text = current_setting('app.tenant_id', true)) WITH CHECK (current_setting('app.is_super_admin', true) = 'true' OR tenant_id::text = current_setting('app.tenant_id', true));
DROP POLICY IF EXISTS artifacts_tenant_isolation ON document_sign.artifacts;
CREATE POLICY artifacts_tenant_isolation ON document_sign.artifacts USING (current_setting('app.is_super_admin', true) = 'true' OR tenant_id::text = current_setting('app.tenant_id', true)) WITH CHECK (current_setting('app.is_super_admin', true) = 'true' OR tenant_id::text = current_setting('app.tenant_id', true));
DROP POLICY IF EXISTS events_tenant_isolation ON document_sign.events;
CREATE POLICY events_tenant_isolation ON document_sign.events USING (current_setting('app.is_super_admin', true) = 'true' OR tenant_id::text = current_setting('app.tenant_id', true)) WITH CHECK (current_setting('app.is_super_admin', true) = 'true' OR tenant_id::text = current_setting('app.tenant_id', true));
