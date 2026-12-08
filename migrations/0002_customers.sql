CREATE TABLE IF NOT EXISTS customers (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    customer_code text NOT NULL,
    customer_ref text NOT NULL,
    name text NOT NULL,
    default_currency char(3) NOT NULL,
    payment_terms_days integer NOT NULL DEFAULT 0 CHECK (payment_terms_days >= 0),
    status text NOT NULL DEFAULT 'Active' CHECK (status IN ('Active', 'Suspended', 'Blocked')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, company_id, customer_code),
    UNIQUE (tenant_id, company_id, customer_ref)
);

CREATE TABLE IF NOT EXISTS customer_addresses (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_id uuid NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
    address_type text NOT NULL CHECK (address_type IN ('Billing', 'Shipping', 'Other')),
    line1 text NOT NULL,
    line2 text,
    city text,
    country_code char(2),
    postal_code text,
    is_billing_default boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS customer_contacts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_id uuid NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
    name text NOT NULL,
    email text,
    phone text,
    is_primary boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_one_billing_address_per_customer
    ON customer_addresses (customer_id)
    WHERE is_billing_default;

CREATE INDEX IF NOT EXISTS idx_customers_scope_status
    ON customers (tenant_id, company_id, status);
