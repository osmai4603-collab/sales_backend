CREATE TABLE IF NOT EXISTS credit_limits (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    customer_id uuid NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
    currency char(3) NOT NULL,
    credit_limit numeric(18,4) NOT NULL CHECK (credit_limit >= 0),
    grace_days integer NOT NULL DEFAULT 0 CHECK (grace_days >= 0),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, company_id, customer_id, currency)
);

CREATE TABLE IF NOT EXISTS credit_exposure_snapshots (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    customer_ref text NOT NULL,
    currency char(3) NOT NULL,
    open_ar_balance numeric(18,4) NOT NULL CHECK (open_ar_balance >= 0),
    overdue_amount numeric(18,4) NOT NULL CHECK (overdue_amount >= 0),
    oldest_overdue_days integer NOT NULL DEFAULT 0 CHECK (oldest_overdue_days >= 0),
    as_of timestamptz NOT NULL,
    source_sequence bigint NOT NULL,
    synced_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    UNIQUE (tenant_id, company_id, customer_ref, currency)
);
