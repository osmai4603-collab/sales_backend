CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS roles (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    code text NOT NULL,
    name text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, company_id, code)
);

CREATE TABLE IF NOT EXISTS permissions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    code text UNIQUE NOT NULL,
    description text NOT NULL
);

CREATE TABLE IF NOT EXISTS role_permissions (
    role_id uuid NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    permission_id uuid NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE IF NOT EXISTS user_role_assignments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    branch_id uuid,
    user_id uuid NOT NULL,
    role_id uuid NOT NULL REFERENCES roles(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, company_id, branch_id, user_id, role_id)
);

INSERT INTO permissions (code, description) VALUES
    ('sales.read', 'Read sales data'),
    ('sales.create', 'Create sales documents'),
    ('sales.modify', 'Modify sales documents'),
    ('sales.approve', 'Approve sales documents'),
    ('pricing.read', 'Read pricing'),
    ('pricing.modify', 'Modify prices'),
    ('discount.approve', 'Approve exceptional discounts'),
    ('customer.read', 'Read customer data'),
    ('customer.modify', 'Modify customer data'),
    ('integration.retry', 'Retry integration operations'),
    ('integration.reconcile', 'Reconcile integration operations'),
    ('audit.read', 'Read audit trails'),
    ('system.admin', 'Administer the system')
ON CONFLICT (code) DO UPDATE
SET description = EXCLUDED.description;

CREATE OR REPLACE FUNCTION seed_standard_security_roles(p_tenant_id uuid, p_company_id uuid)
RETURNS void LANGUAGE plpgsql AS $$
DECLARE
    seed_role_id uuid;
    role_code text;
BEGIN
    FOR role_code IN (
        SELECT code FROM (VALUES
            ('Sales Representative'),
            ('Sales Manager'),
            ('Sales Accountant'),
            ('Cashier'),
            ('Sales Auditor'),
            ('Integration Operator'),
            ('System Administrator')
        ) AS standard_roles(code)
    ) LOOP
        INSERT INTO roles (tenant_id, company_id, code, name)
        VALUES (p_tenant_id, p_company_id, role_code,
            role_code)
        ON CONFLICT (tenant_id, company_id, code) DO UPDATE
        SET name = EXCLUDED.name
        RETURNING id INTO seed_role_id;

        INSERT INTO role_permissions (role_id, permission_id)
        SELECT seed_role_id, p.id
        FROM permissions p
        WHERE
            (role_code = 'Sales Representative' AND p.code IN ('sales.read', 'sales.create'))
            OR (role_code = 'Sales Manager' AND p.code IN ('sales.read', 'sales.create', 'sales.modify', 'sales.approve', 'pricing.read', 'discount.approve'))
            OR (role_code = 'Sales Accountant' AND p.code IN ('sales.read', 'pricing.read'))
            OR (role_code = 'Cashier' AND p.code = 'sales.read')
            OR (role_code = 'Sales Auditor' AND p.code IN ('sales.read', 'pricing.read', 'customer.read', 'audit.read'))
            OR (role_code = 'Integration Operator' AND p.code IN ('integration.retry', 'integration.reconcile'))
            OR (role_code = 'System Administrator')
        ON CONFLICT (role_id, permission_id) DO NOTHING;
    END LOOP;
END;
$$;

DO $$
DECLARE
    assignment record;
BEGIN
    FOR assignment IN
        SELECT DISTINCT tenant_id, company_id
        FROM user_role_assignments
    LOOP
        PERFORM seed_standard_security_roles(assignment.tenant_id, assignment.company_id);
    END LOOP;
END;
$$;

CREATE TABLE IF NOT EXISTS audit_logs (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    actor_id uuid NOT NULL,
    action text NOT NULL,
    aggregate_type text NOT NULL,
    aggregate_id uuid NOT NULL,
    before_state jsonb,
    after_state jsonb,
    correlation_id text NOT NULL,
    causation_id text,
    occurred_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS document_state_transitions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    company_id uuid NOT NULL,
    aggregate_type text NOT NULL,
    aggregate_id uuid NOT NULL,
    from_status text NOT NULL,
    to_status text NOT NULL,
    actor_id uuid NOT NULL,
    reason text,
    correlation_id text NOT NULL,
    occurred_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_audit_logs_scope_aggregate
    ON audit_logs (tenant_id, company_id, aggregate_type, aggregate_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_correlation
    ON audit_logs (correlation_id);
CREATE INDEX IF NOT EXISTS idx_document_transitions_scope_aggregate
    ON document_state_transitions (tenant_id, company_id, aggregate_type, aggregate_id);
CREATE INDEX IF NOT EXISTS idx_document_transitions_correlation
    ON document_state_transitions (correlation_id);

REVOKE INSERT, UPDATE, DELETE ON audit_logs FROM PUBLIC;
REVOKE INSERT, UPDATE, DELETE ON document_state_transitions FROM PUBLIC;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'sales_backend_app') THEN
        CREATE ROLE sales_backend_app;
    END IF;
END
$$;
REVOKE UPDATE, DELETE ON audit_logs FROM sales_backend_app;
REVOKE UPDATE, DELETE ON document_state_transitions FROM sales_backend_app;
GRANT SELECT, INSERT ON audit_logs TO sales_backend_app;
GRANT SELECT, INSERT ON document_state_transitions TO sales_backend_app;

CREATE OR REPLACE FUNCTION prevent_audit_mutation() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'audit records are append-only';
END;
$$;

DROP TRIGGER IF EXISTS audit_logs_prevent_update_delete ON audit_logs;
CREATE TRIGGER audit_logs_prevent_update_delete
BEFORE UPDATE OR DELETE ON audit_logs
FOR EACH ROW EXECUTE FUNCTION prevent_audit_mutation();

DROP TRIGGER IF EXISTS document_transitions_prevent_update_delete ON document_state_transitions;
CREATE TRIGGER document_transitions_prevent_update_delete
BEFORE UPDATE OR DELETE ON document_state_transitions
FOR EACH ROW EXECUTE FUNCTION prevent_audit_mutation();
