CREATE TABLE IF NOT EXISTS payments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    customer_id uuid NOT NULL REFERENCES customers(id),
    payment_type text NOT NULL CHECK (payment_type IN ('PAYMENT','ADVANCE')),
    amount numeric(18,4) NOT NULL CHECK (amount > 0),
    currency char(3) NOT NULL,
    idempotency_key text NOT NULL,
    status text NOT NULL DEFAULT 'Recorded',
    received_at timestamptz NOT NULL DEFAULT now(),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, company_id, idempotency_key)
);

CREATE TABLE IF NOT EXISTS payment_allocations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    payment_id uuid NOT NULL REFERENCES payments(id) ON DELETE CASCADE,
    invoice_id uuid NOT NULL REFERENCES sales_invoices(id),
    allocated_amount numeric(18,4) NOT NULL CHECK (allocated_amount > 0),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS refunds (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    customer_id uuid NOT NULL REFERENCES customers(id),
    payment_id uuid REFERENCES payments(id),
    credit_note_id uuid REFERENCES credit_notes(id),
    amount numeric(18,4) NOT NULL CHECK (amount > 0),
    reason text,
    status text NOT NULL DEFAULT 'Issued',
    created_at timestamptz NOT NULL DEFAULT now()
);
