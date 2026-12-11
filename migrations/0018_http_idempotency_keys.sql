CREATE TABLE IF NOT EXISTS http_idempotency_keys (
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    method text NOT NULL,
    route_pattern text NOT NULL,
    idempotency_key text NOT NULL,
    request_hash text NOT NULL,
    status_code integer,
    response_body bytea,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL DEFAULT (now() + interval '24 hours'),
    CONSTRAINT http_idempotency_keys_unique
        UNIQUE (tenant_id, company_id, method, route_pattern, idempotency_key)
);

CREATE INDEX IF NOT EXISTS idx_http_idempotency_keys_expiry
    ON http_idempotency_keys (expires_at);
