CREATE TABLE IF NOT EXISTS price_lists (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    code text NOT NULL,
    name text NOT NULL,
    currency char(3) NOT NULL,
    priority integer NOT NULL DEFAULT 100,
    customer_id uuid REFERENCES customers(id),
    valid_from timestamptz NOT NULL,
    valid_to timestamptz,
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, company_id, code),
    CHECK (valid_to IS NULL OR valid_to >= valid_from)
);

CREATE TABLE IF NOT EXISTS price_list_items (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    price_list_id uuid NOT NULL REFERENCES price_lists(id) ON DELETE CASCADE,
    product_id uuid NOT NULL REFERENCES products(id),
    uom_id uuid NOT NULL REFERENCES units_of_measure(id),
    unit_price numeric(18,4) NOT NULL CHECK (unit_price >= 0),
    tax_rate numeric(9,6) NOT NULL DEFAULT 0 CHECK (tax_rate >= 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (price_list_id, product_id, uom_id)
);

CREATE TABLE IF NOT EXISTS discount_rules (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    code text NOT NULL,
    name text NOT NULL,
    max_role_discount_pct numeric(9,6) NOT NULL CHECK (max_role_discount_pct >= 0 AND max_role_discount_pct <= 100),
    role_code text NOT NULL,
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, company_id, code)
);
