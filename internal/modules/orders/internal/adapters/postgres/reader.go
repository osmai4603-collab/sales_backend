package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/catalog"
	"github.com/osmai4603-collab/sales_backend/internal/modules/customers"
	"github.com/osmai4603-collab/sales_backend/internal/modules/orders/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/shopspring/decimal"
)

type postgresOrderReader struct {
	customerReader customers.CustomerReader
	catalogReader  catalog.CatalogReader
}

func NewOrderReader(customerReader customers.CustomerReader, catalogReader catalog.CatalogReader) *postgresOrderReader {
	reader := &postgresOrderReader{
		customerReader: customerReader,
		catalogReader:  catalogReader,
	}
	if reader.customerReader == nil {
		reader.customerReader = customers.NewPostgresCustomerReader()
	}
	if reader.catalogReader == nil {
		reader.catalogReader = catalog.NewPostgresCatalogReader()
	}
	return reader
}

func (r *postgresOrderReader) GetOrderSnapshotTx(ctx context.Context, tx db.Tx, tenantID, companyID, orderID uuid.UUID) (*domain.SalesOrder, error) {
	order := &domain.SalesOrder{ID: orderID, TenantID: tenantID, CompanyID: companyID}
	rows, err := tx.Query(ctx, `
		SELECT order_status,fulfillment_status,invoicing_status,payment_status,invoicing_policy,
		       version,subtotal,discount_total,tax_total,total,customer_id,currency,order_number
		FROM sales_orders WHERE id=$1 AND tenant_id=$2 AND company_id=$3 FOR UPDATE`,
		orderID, tenantID, companyID)
	if err != nil {
		return nil, err
	}
	if !rows.Next() {
		rows.Close()
		return nil, domain.ErrInvalidOrderTransition
	}
	if err := rows.Scan(&order.OrderStatus, &order.FulfillmentStatus, &order.InvoicingStatus, &order.PaymentStatus,
		&order.InvoicingPolicy, &order.Version, &order.Subtotal, &order.DiscountTotal,
		&order.TaxTotal, &order.Total, &order.CustomerID, &order.Currency, &order.OrderNumber); err != nil {
		rows.Close()
		return nil, err
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	lineRows, err := tx.Query(ctx, `
		SELECT id,product_id,uom_id,ordered_quantity,delivered_quantity,invoiced_quantity,
		       unit_price,line_discount_pct,tax_rate,coalesce(tax_code,''),net_amount
		FROM sales_order_lines WHERE order_id=$1 FOR UPDATE`, orderID)
	if err != nil {
		return nil, err
	}
	for lineRows.Next() {
		line := domain.OrderLine{}
		if err := lineRows.Scan(&line.ID, &line.ProductID, &line.UOMID, &line.OrderedQuantity,
			&line.DeliveredQuantity, &line.InvoicedQuantity, &line.UnitPrice,
			&line.LineDiscountPct, &line.TaxRate, &line.TaxCode, &line.NetAmount); err != nil {
			lineRows.Close()
			return nil, err
		}
		order.Lines = append(order.Lines, line)
	}
	if err := lineRows.Err(); err != nil {
		lineRows.Close()
		return nil, err
	}
	lineRows.Close()

	if r.customerReader != nil {
		order.CustomerRef, err = r.customerReader.GetCustomerRef(ctx, tx, tenantID, companyID, order.CustomerID)
		if err != nil {
			return nil, err
		}
	}
	if r.catalogReader != nil {
		productIDs := make([]uuid.UUID, 0, len(order.Lines))
		for _, line := range order.Lines {
			productIDs = append(productIDs, line.ProductID)
		}
		products, err := r.catalogReader.ResolveProductUnits(ctx, tx, tenantID, companyID, productIDs)
		if err != nil {
			return nil, err
		}
		for i := range order.Lines {
			product, ok := products[order.Lines[i].ProductID]
			if !ok {
				return nil, errors.New("order line references a missing catalog product")
			}
			order.Lines[i].ItemRef = product.ItemRef
			order.Lines[i].ProductName = product.Name
			order.Lines[i].UOMCode = product.UOMCode
			if order.Lines[i].TaxCode == "" {
				order.Lines[i].TaxCode = product.TaxCode
			}
		}
	}
	return order, nil
}

func (r *postgresOrderReader) AddDeliveredQuantitiesTx(ctx context.Context, tx db.Tx, tenantID, companyID, orderID uuid.UUID, quantities map[uuid.UUID]decimal.Decimal) error {
	for lineID, quantity := range quantities {
		tag, err := tx.Exec(ctx, `
			UPDATE sales_order_lines SET delivered_quantity=delivered_quantity+$1
			WHERE id=$2 AND order_id=$3 AND delivered_quantity+$1<=ordered_quantity
			  AND EXISTS (SELECT 1 FROM sales_orders WHERE id=$3 AND tenant_id=$4 AND company_id=$5)`,
			quantity, lineID, orderID, tenantID, companyID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("order line %s delivery quantity conflict", lineID)
		}
	}
	return nil
}
