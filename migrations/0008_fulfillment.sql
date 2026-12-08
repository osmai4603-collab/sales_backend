CREATE TABLE IF NOT EXISTS deliveries (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    order_id uuid NOT NULL REFERENCES sales_orders(id),
    delivery_number text NOT NULL,
    status text NOT NULL DEFAULT 'Recorded'
        CHECK (status IN ('Recorded','Completed','Cancelled')),
    delivered_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, company_id, delivery_number)
);

CREATE TABLE IF NOT EXISTS delivery_lines (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    delivery_id uuid NOT NULL REFERENCES deliveries(id) ON DELETE CASCADE,
    order_line_id uuid NOT NULL REFERENCES sales_order_lines(id),
    quantity numeric(18,4) NOT NULL CHECK (quantity > 0),
    created_at timestamptz NOT NULL DEFAULT now()
);
