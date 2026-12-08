CREATE TABLE IF NOT EXISTS sales_orders (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    customer_id uuid NOT NULL REFERENCES customers(id),
    quotation_id uuid REFERENCES quotations(id),
    order_number text NOT NULL,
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
