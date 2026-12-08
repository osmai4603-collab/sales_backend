CREATE TABLE IF NOT EXISTS sales_returns (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    original_invoice_id uuid REFERENCES sales_invoices(id),
    delivery_id uuid REFERENCES deliveries(id),
    return_number text NOT NULL,
    status text NOT NULL DEFAULT 'Requested'
        CHECK (status IN ('Requested','Approved','Inspected','Completed','Rejected')),
    reason text NOT NULL,
    inspected_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (original_invoice_id IS NOT NULL OR delivery_id IS NOT NULL),
    UNIQUE (tenant_id, company_id, return_number)
);

CREATE TABLE IF NOT EXISTS sales_return_lines (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    return_id uuid NOT NULL REFERENCES sales_returns(id) ON DELETE CASCADE,
    invoice_line_id uuid,
    order_line_id uuid,
    quantity numeric(18,4) NOT NULL CHECK (quantity > 0),
    unit_price numeric(18,4) NOT NULL CHECK (unit_price >= 0),
    discount numeric(18,4) NOT NULL DEFAULT 0 CHECK (discount >= 0),
    tax_rate numeric(9,6) NOT NULL DEFAULT 0,
    net_amount numeric(18,4) NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now()
);
