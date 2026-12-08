CREATE TABLE IF NOT EXISTS quotations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    customer_id uuid NOT NULL REFERENCES customers(id),
    quotation_number text NOT NULL,
    status text NOT NULL DEFAULT 'Draft'
        CHECK (status IN ('Draft', 'Sent', 'Confirmed', 'Expired', 'Cancelled', 'Converted')),
    issue_date date NOT NULL,
    valid_until date NOT NULL,
    currency char(3) NOT NULL,
    subtotal numeric(18,4) NOT NULL DEFAULT 0,
    discount_total numeric(18,4) NOT NULL DEFAULT 0,
    tax_total numeric(18,4) NOT NULL DEFAULT 0,
    total numeric(18,4) NOT NULL DEFAULT 0,
    converted_order_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, company_id, quotation_number),
    CHECK (valid_until >= issue_date)
);

CREATE TABLE IF NOT EXISTS quotation_lines (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    quotation_id uuid NOT NULL REFERENCES quotations(id) ON DELETE CASCADE,
    product_id uuid NOT NULL REFERENCES products(id),
    uom_id uuid NOT NULL REFERENCES units_of_measure(id),
    quantity numeric(18,6) NOT NULL CHECK (quantity > 0),
    unit_price numeric(18,4) NOT NULL CHECK (unit_price >= 0),
    line_discount_pct numeric(9,6) NOT NULL DEFAULT 0 CHECK (line_discount_pct >= 0 AND line_discount_pct <= 100),
    tax_rate numeric(9,6) NOT NULL DEFAULT 0 CHECK (tax_rate >= 0),
    line_total numeric(18,4) NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
