package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/pricing/internal/contracts"
	"github.com/osmai4603-collab/sales_backend/internal/modules/pricing/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/shopspring/decimal"
)

type pricingReader struct{}

func NewPricingReader() contracts.PricingReader { return pricingReader{} }

func (pricingReader) ResolveLinePrice(ctx context.Context, tx db.Tx, tenantID, companyID, customerID, productID uuid.UUID, uomID uuid.UUID, currency string) (contracts.LinePriceSnapshot, error) {
	var result contracts.LinePriceSnapshot
	rows, err := tx.Query(ctx, `
		SELECT pli.unit_price,pli.tax_rate
		FROM price_list_items pli
		JOIN price_lists pl ON pl.id=pli.price_list_id
		WHERE pli.product_id=$1 AND pli.uom_id=$2 AND pl.currency=$3
		  AND pl.tenant_id=$4 AND pl.company_id=$5 AND pl.is_active
		  AND (pl.customer_id IS NULL OR pl.customer_id=$6)
		  AND pl.valid_from<=now() AND (pl.valid_to IS NULL OR pl.valid_to>=now())
		ORDER BY (pl.customer_id=$6) DESC NULLS LAST,pl.priority,pl.valid_from DESC LIMIT 1`,
		productID, uomID, currency, tenantID, companyID, customerID)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return result, err
		}
		return result, domain.ErrInvalidPricingAmount
	}
	err = rows.Scan(&result.UnitPrice, &result.TaxRate)
	return result, err
}

func (pricingReader) GetMaximumRoleDiscount(ctx context.Context, tx db.Tx, tenantID, companyID uuid.UUID, roles []string) (decimal.Decimal, error) {
	var result decimal.Decimal
	rows, err := tx.Query(ctx, `SELECT coalesce(max(max_role_discount_pct),0) FROM discount_rules WHERE tenant_id=$1 AND company_id=$2 AND is_active AND role_code=ANY($3::text[])`,
		tenantID, companyID, roles)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	if rows.Next() {
		err = rows.Scan(&result)
	}
	return result, err
}
