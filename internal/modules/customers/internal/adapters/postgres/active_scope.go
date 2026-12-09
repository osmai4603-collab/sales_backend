package postgres

import (
	"context"
	"fmt"

	"github.com/osmai4603-collab/sales_backend/internal/modules/customers/internal/contracts"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
)

func ListActiveScopes(ctx context.Context, uow db.UnitOfWork, after *contracts.ActiveCustomerScope, limit int) ([]contracts.ActiveCustomerScope, error) {
	if uow == nil {
		return nil, fmt.Errorf("customer scope unit of work is required")
	}
	if limit < 1 || limit > 500 {
		return nil, fmt.Errorf("active customer scope page size must be between 1 and 500")
	}
	scopes := make([]contracts.ActiveCustomerScope, 0, limit)
	err := uow.WithinTx(ctx, func(tx db.Tx) error {
		query := `
			SELECT tenant_id,company_id,customer_ref
			FROM customers
			WHERE status='Active'
			ORDER BY tenant_id,company_id,customer_ref
			LIMIT $1`
		args := []any{limit}
		if after != nil {
			query = `
				SELECT tenant_id,company_id,customer_ref
				FROM customers
				WHERE status='Active'
				  AND (tenant_id,company_id,customer_ref) > ($1,$2,$3)
				ORDER BY tenant_id,company_id,customer_ref
				LIMIT $4`
			args = []any{after.TenantID, after.CompanyID, after.CustomerRef, limit}
		}
		rows, err := tx.Query(ctx, query, args...)
		if err != nil {
			return fmt.Errorf("list active customer scopes: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var scope contracts.ActiveCustomerScope
			if err := rows.Scan(&scope.TenantID, &scope.CompanyID, &scope.CustomerRef); err != nil {
				return fmt.Errorf("scan active customer scope: %w", err)
			}
			scopes = append(scopes, scope)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("read active customer scopes: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return scopes, nil
}
