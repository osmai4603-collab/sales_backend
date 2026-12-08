CREATE INDEX IF NOT EXISTS idx_customers_active_scope_cursor
    ON customers (tenant_id, company_id, customer_ref)
    WHERE status = 'Active';
