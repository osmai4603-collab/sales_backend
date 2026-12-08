CREATE TABLE IF NOT EXISTS sales_orders (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    customer_id uuid NOT NULL REFERENCES customers(id),
    quotation_id uuid REFERENCES quotations(id),
    order_number text NOT NULL,
    currency char(3) NOT NULL,
    order_status text NOT NULL DEFAULT 'Draft'
        CHECK (order_status IN ('Draft','Pending','Confirmed','Closed','Cancelled')),
    fulfillment_status text NOT NULL DEFAULT 'Not Started'
        CHECK (fulfillment_status IN ('Not Started','Partial','Completed')),
    invoicing_status text NOT NULL DEFAULT 'Not Invoiced'
        CHECK (invoicing_status IN ('Not Invoiced','Partial','Fully Invoiced')),
    payment_status text NOT NULL DEFAULT 'Unpaid'
        CHECK (payment_status IN ('Unpaid','Partial','Paid')),
    invoicing_policy text NOT NULL DEFAULT 'ORDERED'
        CHECK (invoicing_policy IN ('ORDERED','DELIVERED')),
    version integer NOT NULL DEFAULT 1,
    subtotal numeric(18,4) NOT NULL DEFAULT 0,
    discount_total numeric(18,4) NOT NULL DEFAULT 0,
    tax_total numeric(18,4) NOT NULL DEFAULT 0,
    total numeric(18,4) NOT NULL DEFAULT 0,
    snapshot jsonb,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, company_id, order_number)
);

CREATE TABLE IF NOT EXISTS sales_order_lines (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id uuid NOT NULL REFERENCES sales_orders(id) ON DELETE CASCADE,
    product_id uuid NOT NULL REFERENCES products(id),
    uom_id uuid NOT NULL REFERENCES units_of_measure(id),
    ordered_quantity numeric(18,4) NOT NULL CHECK (ordered_quantity > 0),
    delivered_quantity numeric(18,4) NOT NULL DEFAULT 0 CHECK (delivered_quantity >= 0),
    invoiced_quantity numeric(18,4) NOT NULL DEFAULT 0 CHECK (invoiced_quantity >= 0),
    unit_price numeric(18,4) NOT NULL CHECK (unit_price >= 0),
    line_discount_pct numeric(9,6) NOT NULL DEFAULT 0 CHECK (line_discount_pct >= 0 AND line_discount_pct <= 100),
    tax_rate numeric(9,6) NOT NULL DEFAULT 0 CHECK (tax_rate >= 0),
    tax_code text,
    net_amount numeric(18,4) NOT NULL DEFAULT 0,
    snapshot jsonb,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS order_approvals (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    order_id uuid NOT NULL REFERENCES sales_orders(id) ON DELETE CASCADE,
    approval_type text NOT NULL CHECK (approval_type IN ('DISCOUNT','CREDIT')),
    status text NOT NULL DEFAULT 'Pending'
        CHECK (status IN ('Pending','Approved','Rejected','Cancelled')),
    requested_by uuid NOT NULL,
    decided_by uuid,
    reason text,
    created_at timestamptz NOT NULL DEFAULT now(),
    decided_at timestamptz,
    UNIQUE (order_id, approval_type)
);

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

CREATE TABLE IF NOT EXISTS processed_reporting_events (
    event_id uuid PRIMARY KEY,
    processed_at timestamptz NOT NULL DEFAULT now()
);
