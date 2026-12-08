CREATE TABLE IF NOT EXISTS sales_report_projections (
    id bigserial PRIMARY KEY,
    event_id uuid NOT NULL,
    event_type text NOT NULL,
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    aggregate_id uuid,
    projection_type text NOT NULL,
    metric_date date NOT NULL DEFAULT CURRENT_DATE,
    status text,
    amount numeric(18,4) NOT NULL DEFAULT 0,
    quantity numeric(18,4) NOT NULL DEFAULT 0,
    payload jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_sales_report_scope_date
    ON sales_report_projections (tenant_id, company_id, metric_date);
CREATE INDEX IF NOT EXISTS idx_sales_report_scope_type
    ON sales_report_projections (tenant_id, company_id, projection_type);

CREATE TABLE IF NOT EXISTS processed_reporting_events (
    event_id uuid PRIMARY KEY,
    processed_at timestamptz NOT NULL DEFAULT now()
);
