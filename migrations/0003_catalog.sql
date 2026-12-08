CREATE TABLE IF NOT EXISTS product_categories (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    code text NOT NULL,
    name text NOT NULL,
    parent_id uuid REFERENCES product_categories(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, company_id, code)
);

CREATE TABLE IF NOT EXISTS units_of_measure (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    code text NOT NULL,
    name text NOT NULL,
    conversion_factor numeric(18,6) NOT NULL CHECK (conversion_factor > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, company_id, code)
);

CREATE TABLE IF NOT EXISTS products (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    sku text NOT NULL,
    item_ref text NOT NULL,
    name text NOT NULL,
    item_type text NOT NULL CHECK (item_type IN ('GOODS', 'SERVICE')),
    category_id uuid REFERENCES product_categories(id),
    base_uom_id uuid NOT NULL REFERENCES units_of_measure(id),
    tax_code text,
    is_sellable boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, company_id, sku),
    UNIQUE (tenant_id, company_id, item_ref)
);

CREATE INDEX IF NOT EXISTS idx_products_scope_sellable
    ON products (tenant_id, company_id, is_sellable);
