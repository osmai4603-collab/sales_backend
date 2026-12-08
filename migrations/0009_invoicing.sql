CREATE TABLE IF NOT EXISTS sales_invoices (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    customer_id uuid NOT NULL REFERENCES customers(id),
    order_id uuid REFERENCES sales_orders(id),
    invoice_number text NOT NULL,
    commercial_status text NOT NULL DEFAULT 'DRAFT'
        CHECK (commercial_status IN ('DRAFT','APPROVED','COMMERCIAL_POSTED','CANCELLED')),
    accounting_status text NOT NULL DEFAULT 'PENDING'
        CHECK (accounting_status IN ('PENDING','POSTED','PARTIALLY_POSTED','RECONCILIATION_REQUIRED')),
    currency char(3) NOT NULL,
    subtotal numeric(18,4) NOT NULL DEFAULT 0,
    discount_total numeric(18,4) NOT NULL DEFAULT 0,
    tax_total numeric(18,4) NOT NULL DEFAULT 0,
    total numeric(18,4) NOT NULL DEFAULT 0,
    posted_snapshot jsonb,
    created_by uuid,
    posted_by uuid,
    posted_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, company_id, invoice_number)
);

CREATE TABLE IF NOT EXISTS sales_invoice_lines (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    invoice_id uuid NOT NULL REFERENCES sales_invoices(id) ON DELETE CASCADE,
    order_line_id uuid,
    product_id uuid,
    quantity numeric(18,4) NOT NULL CHECK (quantity > 0),
    unit_price numeric(18,4) NOT NULL CHECK (unit_price >= 0),
    discount numeric(18,4) NOT NULL DEFAULT 0,
    tax numeric(18,4) NOT NULL DEFAULT 0,
    net_amount numeric(18,4) NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS credit_notes (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    customer_id uuid NOT NULL,
    original_invoice_id uuid NOT NULL REFERENCES sales_invoices(id),
    credit_note_number text NOT NULL,
    commercial_status text NOT NULL DEFAULT 'DRAFT',
    accounting_status text NOT NULL DEFAULT 'PENDING',
    currency char(3) NOT NULL,
    subtotal numeric(18,4) NOT NULL DEFAULT 0,
    tax_total numeric(18,4) NOT NULL DEFAULT 0,
    total numeric(18,4) NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, company_id, credit_note_number)
);

CREATE TABLE IF NOT EXISTS debit_notes (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    customer_id uuid NOT NULL,
    original_invoice_id uuid REFERENCES sales_invoices(id),
    debit_note_number text NOT NULL,
    commercial_status text NOT NULL DEFAULT 'DRAFT',
    accounting_status text NOT NULL DEFAULT 'PENDING',
    currency char(3) NOT NULL,
    subtotal numeric(18,4) NOT NULL DEFAULT 0,
    tax_total numeric(18,4) NOT NULL DEFAULT 0,
    total numeric(18,4) NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, company_id, debit_note_number)
);
