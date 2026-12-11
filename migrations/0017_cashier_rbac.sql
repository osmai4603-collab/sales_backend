-- Add the least-privilege payment recording permission for the standard Cashier role.
INSERT INTO permissions (code, description) VALUES
    ('sales.payment.record', 'Record customer payments and advances')
ON CONFLICT (code) DO UPDATE
SET description = EXCLUDED.description;

DO $$
DECLARE
    role_row record;
BEGIN
    FOR role_row IN
        SELECT r.id AS role_id
        FROM roles r
        WHERE r.code = 'Cashier'
    LOOP
        INSERT INTO role_permissions (role_id, permission_id)
        SELECT role_row.role_id, p.id
        FROM permissions p
        WHERE p.code = 'sales.payment.record'
        ON CONFLICT (role_id, permission_id) DO NOTHING;
    END LOOP;
END;
$$;
