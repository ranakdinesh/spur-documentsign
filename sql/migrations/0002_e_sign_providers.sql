CREATE TABLE IF NOT EXISTS document_sign.e_sign_provider_settings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES auth.tenants(id) ON DELETE CASCADE,
    provider TEXT NOT NULL,
    display_name TEXT NOT NULL,
    is_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    environment TEXT NOT NULL DEFAULT 'sandbox',
    base_url TEXT,
    client_id TEXT,
    api_key TEXT,
    api_secret TEXT,
    webhook_secret TEXT,
    callback_url TEXT,
    default_signature_mode TEXT NOT NULL DEFAULT 'electronic',
    max_retry_attempts INTEGER NOT NULL DEFAULT 5,
    retry_backoff_seconds INTEGER NOT NULL DEFAULT 300,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    last_test_status TEXT,
    last_test_message TEXT,
    last_tested_at TIMESTAMPTZ,
    inactive BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_by UUID,
    CONSTRAINT e_sign_provider_settings_provider_check CHECK (provider IN ('digio', 'leegality', 'dsc', 'aadhaar_esign', 'custom')),
    CONSTRAINT e_sign_provider_settings_display_name_check CHECK (btrim(display_name) <> ''),
    CONSTRAINT e_sign_provider_settings_environment_check CHECK (environment IN ('sandbox', 'production')),
    CONSTRAINT e_sign_provider_settings_signature_mode_check CHECK (default_signature_mode IN ('electronic', 'aadhaar', 'dsc', 'otp', 'custom')),
    CONSTRAINT e_sign_provider_settings_retry_check CHECK (max_retry_attempts >= 0 AND retry_backoff_seconds >= 0),
    CONSTRAINT e_sign_provider_settings_metadata_object_check CHECK (jsonb_typeof(metadata) = 'object')
);

CREATE UNIQUE INDEX IF NOT EXISTS e_sign_provider_settings_tenant_provider_idx
    ON document_sign.e_sign_provider_settings (tenant_id, provider)
    WHERE inactive = FALSE;

CREATE TABLE IF NOT EXISTS document_sign.e_sign_provider_step_links (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES auth.tenants(id) ON DELETE CASCADE,
    workflow_step_id UUID NOT NULL REFERENCES document_sign.workflow_steps(id) ON DELETE CASCADE,
    provider_settings_id UUID NOT NULL REFERENCES document_sign.e_sign_provider_settings(id) ON DELETE RESTRICT,
    provider_step_type TEXT NOT NULL DEFAULT 'esign',
    signature_mode TEXT NOT NULL DEFAULT 'electronic',
    require_signed_document BOOLEAN NOT NULL DEFAULT TRUE,
    require_audit_certificate BOOLEAN NOT NULL DEFAULT TRUE,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    inactive BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_by UUID,
    CONSTRAINT e_sign_provider_step_links_type_check CHECK (provider_step_type IN ('esign', 'dsc', 'aadhaar', 'provider_review')),
    CONSTRAINT e_sign_provider_step_links_signature_mode_check CHECK (signature_mode IN ('electronic', 'aadhaar', 'dsc', 'otp', 'custom')),
    CONSTRAINT e_sign_provider_step_links_metadata_object_check CHECK (jsonb_typeof(metadata) = 'object')
);

CREATE UNIQUE INDEX IF NOT EXISTS e_sign_provider_step_links_step_idx
    ON document_sign.e_sign_provider_step_links (tenant_id, workflow_step_id)
    WHERE inactive = FALSE;

CREATE TABLE IF NOT EXISTS document_sign.e_sign_provider_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES auth.tenants(id) ON DELETE CASCADE,
    request_id UUID NOT NULL REFERENCES document_sign.requests(id) ON DELETE CASCADE,
    request_step_id UUID NOT NULL REFERENCES document_sign.request_steps(id) ON DELETE CASCADE,
    provider_settings_id UUID NOT NULL REFERENCES document_sign.e_sign_provider_settings(id) ON DELETE RESTRICT,
    provider TEXT NOT NULL,
    provider_reference TEXT NOT NULL,
    provider_signer_reference TEXT,
    status TEXT NOT NULL DEFAULT 'created',
    provider_status TEXT,
    redirect_url TEXT,
    signed_artifact_id UUID REFERENCES document_sign.artifacts(id) ON DELETE SET NULL,
    audit_artifact_id UUID REFERENCES document_sign.artifacts(id) ON DELETE SET NULL,
    last_error TEXT,
    retry_count INTEGER NOT NULL DEFAULT 0,
    next_retry_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    inactive BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_by UUID,
    CONSTRAINT e_sign_provider_requests_provider_check CHECK (provider IN ('digio', 'leegality', 'dsc', 'aadhaar_esign', 'custom')),
    CONSTRAINT e_sign_provider_requests_reference_check CHECK (btrim(provider_reference) <> ''),
    CONSTRAINT e_sign_provider_requests_status_check CHECK (status IN ('created', 'sent', 'delivered', 'viewed', 'completed', 'failed', 'cancelled', 'expired')),
    CONSTRAINT e_sign_provider_requests_retry_check CHECK (retry_count >= 0),
    CONSTRAINT e_sign_provider_requests_metadata_object_check CHECK (jsonb_typeof(metadata) = 'object')
);

CREATE UNIQUE INDEX IF NOT EXISTS e_sign_provider_requests_step_idx
    ON document_sign.e_sign_provider_requests (tenant_id, request_step_id)
    WHERE inactive = FALSE;

CREATE INDEX IF NOT EXISTS e_sign_provider_requests_reference_idx
    ON document_sign.e_sign_provider_requests (provider, provider_reference)
    WHERE inactive = FALSE;

CREATE TABLE IF NOT EXISTS document_sign.e_sign_provider_webhook_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES auth.tenants(id) ON DELETE CASCADE,
    provider_settings_id UUID REFERENCES document_sign.e_sign_provider_settings(id) ON DELETE SET NULL,
    provider_request_id UUID REFERENCES document_sign.e_sign_provider_requests(id) ON DELETE SET NULL,
    request_id UUID REFERENCES document_sign.requests(id) ON DELETE CASCADE,
    request_step_id UUID REFERENCES document_sign.request_steps(id) ON DELETE SET NULL,
    provider TEXT NOT NULL,
    provider_reference TEXT,
    event_type TEXT NOT NULL,
    signature_valid BOOLEAN NOT NULL DEFAULT FALSE,
    received_signature TEXT,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    processed_at TIMESTAMPTZ,
    processing_error TEXT,
    inactive BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by UUID,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_by UUID,
    CONSTRAINT e_sign_provider_webhook_events_provider_check CHECK (provider IN ('digio', 'leegality', 'dsc', 'aadhaar_esign', 'custom')),
    CONSTRAINT e_sign_provider_webhook_events_type_check CHECK (btrim(event_type) <> ''),
    CONSTRAINT e_sign_provider_webhook_events_payload_object_check CHECK (jsonb_typeof(payload) = 'object')
);

CREATE INDEX IF NOT EXISTS e_sign_provider_webhook_events_request_idx
    ON document_sign.e_sign_provider_webhook_events (tenant_id, request_id, created_at DESC)
    WHERE inactive = FALSE;

DROP TRIGGER IF EXISTS trg_e_sign_provider_settings_updated_at ON document_sign.e_sign_provider_settings;
CREATE TRIGGER trg_e_sign_provider_settings_updated_at BEFORE UPDATE ON document_sign.e_sign_provider_settings FOR EACH ROW EXECUTE FUNCTION document_sign.set_updated_at();
DROP TRIGGER IF EXISTS trg_e_sign_provider_step_links_updated_at ON document_sign.e_sign_provider_step_links;
CREATE TRIGGER trg_e_sign_provider_step_links_updated_at BEFORE UPDATE ON document_sign.e_sign_provider_step_links FOR EACH ROW EXECUTE FUNCTION document_sign.set_updated_at();
DROP TRIGGER IF EXISTS trg_e_sign_provider_requests_updated_at ON document_sign.e_sign_provider_requests;
CREATE TRIGGER trg_e_sign_provider_requests_updated_at BEFORE UPDATE ON document_sign.e_sign_provider_requests FOR EACH ROW EXECUTE FUNCTION document_sign.set_updated_at();
DROP TRIGGER IF EXISTS trg_e_sign_provider_webhook_events_updated_at ON document_sign.e_sign_provider_webhook_events;
CREATE TRIGGER trg_e_sign_provider_webhook_events_updated_at BEFORE UPDATE ON document_sign.e_sign_provider_webhook_events FOR EACH ROW EXECUTE FUNCTION document_sign.set_updated_at();

ALTER TABLE document_sign.e_sign_provider_settings ENABLE ROW LEVEL SECURITY;
ALTER TABLE document_sign.e_sign_provider_step_links ENABLE ROW LEVEL SECURITY;
ALTER TABLE document_sign.e_sign_provider_requests ENABLE ROW LEVEL SECURITY;
ALTER TABLE document_sign.e_sign_provider_webhook_events ENABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS e_sign_provider_settings_tenant_isolation ON document_sign.e_sign_provider_settings;
CREATE POLICY e_sign_provider_settings_tenant_isolation ON document_sign.e_sign_provider_settings USING (current_setting('app.is_super_admin', true) = 'true' OR tenant_id::text = current_setting('app.tenant_id', true)) WITH CHECK (current_setting('app.is_super_admin', true) = 'true' OR tenant_id::text = current_setting('app.tenant_id', true));
DROP POLICY IF EXISTS e_sign_provider_step_links_tenant_isolation ON document_sign.e_sign_provider_step_links;
CREATE POLICY e_sign_provider_step_links_tenant_isolation ON document_sign.e_sign_provider_step_links USING (current_setting('app.is_super_admin', true) = 'true' OR tenant_id::text = current_setting('app.tenant_id', true)) WITH CHECK (current_setting('app.is_super_admin', true) = 'true' OR tenant_id::text = current_setting('app.tenant_id', true));
DROP POLICY IF EXISTS e_sign_provider_requests_tenant_isolation ON document_sign.e_sign_provider_requests;
CREATE POLICY e_sign_provider_requests_tenant_isolation ON document_sign.e_sign_provider_requests USING (current_setting('app.is_super_admin', true) = 'true' OR tenant_id::text = current_setting('app.tenant_id', true)) WITH CHECK (current_setting('app.is_super_admin', true) = 'true' OR tenant_id::text = current_setting('app.tenant_id', true));
DROP POLICY IF EXISTS e_sign_provider_webhook_events_tenant_isolation ON document_sign.e_sign_provider_webhook_events;
CREATE POLICY e_sign_provider_webhook_events_tenant_isolation ON document_sign.e_sign_provider_webhook_events USING (current_setting('app.is_super_admin', true) = 'true' OR tenant_id::text = current_setting('app.tenant_id', true)) WITH CHECK (current_setting('app.is_super_admin', true) = 'true' OR tenant_id::text = current_setting('app.tenant_id', true));
