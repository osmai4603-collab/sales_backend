CREATE TABLE IF NOT EXISTS sales_reporting_outbox (
    event_id uuid PRIMARY KEY,
    event_type text NOT NULL,
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    aggregate_id uuid,
    payload jsonb NOT NULL,
    status text NOT NULL DEFAULT 'PENDING'
        CHECK (status IN ('PENDING', 'DEAD_LETTER')),
    attempt_count integer NOT NULL DEFAULT 0,
    next_attempt_at timestamptz NOT NULL DEFAULT now(),
    last_error text,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_sales_reporting_outbox_ready
    ON sales_reporting_outbox (next_attempt_at, created_at)
    WHERE status = 'PENDING';
