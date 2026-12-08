package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/catalog/internal/contracts"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
)

type catalogReader struct{}

func NewCatalogReader() contracts.CatalogReader { return catalogReader{} }

func (catalogReader) ResolveProductUnits(ctx context.Context, tx db.Tx, tenantID, companyID uuid.UUID, productIDs []uuid.UUID) (map[uuid.UUID]contracts.ProductSnapshot, error) {
	result := make(map[uuid.UUID]contracts.ProductSnapshot)
	rows, err := tx.Query(ctx, `
		SELECT p.id,p.item_ref,p.name,p.base_uom_id,coalesce(u.code,''),coalesce(p.tax_code,''),p.is_sellable
		FROM products p
		JOIN units_of_measure u ON u.id=p.base_uom_id
		WHERE p.tenant_id=$1 AND p.company_id=$2 AND p.id=ANY($3::uuid[])`,
		tenantID, companyID, productIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var item contracts.ProductSnapshot
		if err := rows.Scan(&item.ID, &item.ItemRef, &item.Name, &item.BaseUOMID, &item.UOMCode, &item.TaxCode, &item.IsSellable); err != nil {
			return nil, err
		}
		result[item.ID] = item
	}
	return result, rows.Err()
}
