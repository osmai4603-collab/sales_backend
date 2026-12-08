CREATE TABLE IF NOT EXISTS integration_outbox (
    event_id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    source_event_id text NOT NULL UNIQUE,
    event_type text NOT NULL,
    schema_version text NOT NULL DEFAULT '1.0',
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    idempotency_key text NOT NULL,
    ordering_key text NOT NULL,
    payload jsonb NOT NULL,
    status text NOT NULL DEFAULT 'PENDING',
    attempt_count integer NOT NULL DEFAULT 0,
    next_attempt_at timestamptz NOT NULL DEFAULT now(),
    created_at timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz,
    UNIQUE (tenant_id, company_id, idempotency_key)
);

CREATE INDEX IF NOT EXISTS idx_integration_outbox_ready
    ON integration_outbox (status, next_attempt_at);

CREATE TABLE IF NOT EXISTS integration_attempts (
    id bigserial PRIMARY KEY,
    event_id uuid NOT NULL REFERENCES integration_outbox(event_id) ON DELETE CASCADE,
    attempt_no integer NOT NULL,
    http_status integer,
    error_code text,
    error_message text,
    attempted_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS accounting_references (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    source_document_type text NOT NULL,
    source_document_id uuid NOT NULL,
    accountant_event_id text,
    accounting_status text,
    posting_reference text,
    last_sync_at timestamptz,
    last_error_code text,
    last_error_message text,
    UNIQUE (tenant_id, company_id, source_document_type, source_document_id)
);
