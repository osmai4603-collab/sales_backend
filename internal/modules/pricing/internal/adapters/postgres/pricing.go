package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/catalog"
	"github.com/osmai4603-collab/sales_backend/internal/modules/pricing/internal/application"
	"github.com/osmai4603-collab/sales_backend/internal/modules/pricing/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/shopspring/decimal"
)

type engine struct {
	uow           db.UnitOfWork
	calculator    domain.PricingCalculator
	catalogReader catalog.CatalogReader
}

func NewEngine(uow db.UnitOfWork, readers ...any) application.Engine {
	result := engine{uow: uow, calculator: domain.PricingCalculator{}, catalogReader: catalog.NewPostgresCatalogReader()}
	for _, reader := range readers {
		if typed, ok := reader.(catalog.CatalogReader); ok {
			result.catalogReader = typed
		}
	}
	return result
}

func (e engine) QuoteLines(ctx context.Context, req domain.PricingRequest) (domain.PricingBreakdown, error) {
	resolved, err := ResolveLines(ctx, e.uow, e.catalogReader, req, security.ErrInvalidScope, domain.ErrInvalidPricingAmount)
	if err != nil {
		return domain.PricingBreakdown{}, err
	}
	return e.calculator.Calculate(resolved)
}

func (engine) ValidateManualDiscount(discountPct string, maxRoleDiscountPct string) (bool, error) {
	return application.NewEngine().ValidateManualDiscount(discountPct, maxRoleDiscountPct)
}

func ResolveLines(ctx context.Context, uow db.UnitOfWork, catalogReader catalog.CatalogReader, req domain.PricingRequest, invalidScope, invalidAmount error) (domain.PricingRequest, error) {
	auth, ok := security.FromContext(ctx)
	if !ok || auth.TenantID == uuid.Nil || auth.CompanyID == uuid.Nil {
		return domain.PricingRequest{}, invalidScope
	}
	resolved := req
	resolved.Lines = append([]domain.LineQuote(nil), req.Lines...)
	err := uow.WithinTx(ctx, func(tx db.Tx) error {
		for i := range resolved.Lines {
			productID, err := uuid.Parse(resolved.Lines[i].ProductID)
			if err != nil {
				return invalidAmount
			}
			products, err := catalogReader.ResolveProductUnits(ctx, tx, auth.TenantID, auth.CompanyID, []uuid.UUID{productID})
			if err != nil {
				return err
			}
			product, ok := products[productID]
			if !ok || !product.IsSellable {
				return invalidAmount
			}
			rows, err := tx.Query(ctx, `
				SELECT pli.unit_price,pli.tax_rate
				FROM price_list_items pli
				JOIN price_lists pl ON pl.id=pli.price_list_id
				WHERE pli.product_id=$1 AND pli.uom_id=$2
				  AND pl.tenant_id=$3 AND pl.company_id=$4 AND pl.is_active AND pl.currency=$5
				  AND pl.valid_from<=now() AND (pl.valid_to IS NULL OR pl.valid_to>=now())
				ORDER BY pl.priority,pl.valid_from DESC LIMIT 1`,
				productID, product.BaseUOMID, auth.TenantID, auth.CompanyID, req.Currency)
			if err != nil {
				return err
			}
			if !rows.Next() {
				rows.Close()
				return invalidAmount
			}
			var unitPrice, taxRate decimal.Decimal
			if err := rows.Scan(&unitPrice, &taxRate); err != nil {
				rows.Close()
				return err
			}
			rows.Close()
			resolved.Lines[i].UnitPrice = unitPrice
			resolved.Lines[i].TaxRate = taxRate
		}
		return nil
	})
	if err != nil {
		return domain.PricingRequest{}, err
	}
	return resolved, nil
}
