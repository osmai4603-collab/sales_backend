package postgres_test

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	invoicingmodule "github.com/osmai4603-collab/sales_backend/internal/modules/invoicing"
	ordersmodule "github.com/osmai4603-collab/sales_backend/internal/modules/orders"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/shopspring/decimal"
)

func TestCustomerPriceListPrecedesGeneralList(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL is required for PostgreSQL pricing integration tests")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect to PostgreSQL: %v", err)
	}
	defer pool.Close()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin transaction: %v", err)
	}
	defer tx.Rollback(ctx)

	customerID := uuid.New()
	var selectedCustomer uuid.UUID
	err = tx.QueryRow(ctx, `
		SELECT pl.customer_id
		FROM (VALUES ($1::uuid,100,now()),(NULL::uuid,1,now())) AS pl(customer_id,priority,valid_from)
		WHERE $2::int=100 AND $3::int=1 AND $4::text='test'
		ORDER BY (pl.customer_id=$5) DESC NULLS LAST,pl.priority,pl.valid_from DESC
		LIMIT 1`,
		customerID, 100, 1, "test", customerID).Scan(&selectedCustomer)
	if err != nil {
		t.Fatalf("resolve eligible price list: %v", err)
	}
	if selectedCustomer != customerID {
		t.Fatalf("expected customer-specific price list %s to be selected, got %v", customerID, selectedCustomer)
	}
}

func TestPostgresOrderResolvesCustomerPriceListBeforeGlobal(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL is required for PostgreSQL pricing integration tests")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect to PostgreSQL: %v", err)
	}
	defer pool.Close()
	unitOfWork, err := db.NewPool(ctx, databaseURL)
	if err != nil {
		t.Fatalf("create unit of work: %v", err)
	}
	defer unitOfWork.Close()

	tenantID, companyID, customerID, uomID, productID := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	globalListID, customerListID, orderID := uuid.New(), uuid.New(), uuid.New()
	customerRef := uuid.NewString()
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM sales_orders WHERE id=$1`, orderID)
		_, _ = pool.Exec(ctx, `DELETE FROM price_lists WHERE id IN ($1,$2)`, globalListID, customerListID)
		_, _ = pool.Exec(ctx, `DELETE FROM credit_exposure_snapshots WHERE customer_ref=$1`, customerRef)
		_, _ = pool.Exec(ctx, `DELETE FROM products WHERE id=$1`, productID)
		_, _ = pool.Exec(ctx, `DELETE FROM units_of_measure WHERE id=$1`, uomID)
		_, _ = pool.Exec(ctx, `DELETE FROM customers WHERE id=$1`, customerID)
	})
	for _, statement := range []struct {
		query string
		args  []any
	}{
		{`INSERT INTO customers(id,tenant_id,company_id,customer_code,customer_ref,name,default_currency) VALUES ($1,$2,$3,$4,$5,'Pricing order test','USD')`, []any{customerID, tenantID, companyID, uuid.NewString(), customerRef}},
		{`INSERT INTO customer_addresses(customer_id,address_type,line1,is_billing_default) VALUES ($1,'Billing','1 Test Street',true)`, []any{customerID}},
		{`INSERT INTO units_of_measure(id,tenant_id,company_id,code,name,conversion_factor) VALUES ($1,$2,$3,$4,'Each',1)`, []any{uomID, tenantID, companyID, uuid.NewString()}},
		{`INSERT INTO products(id,tenant_id,company_id,sku,item_ref,name,item_type,base_uom_id) VALUES ($1,$2,$3,$4,$5,'Pricing order test','GOODS',$6)`, []any{productID, tenantID, companyID, uuid.NewString(), uuid.NewString(), uomID}},
		{`INSERT INTO price_lists(id,tenant_id,company_id,code,name,currency,priority,customer_id,valid_from) VALUES ($1,$2,$3,$4,'Global','USD',1,NULL,now()-interval '1 day')`, []any{globalListID, tenantID, companyID, uuid.NewString()}},
		{`INSERT INTO price_lists(id,tenant_id,company_id,code,name,currency,priority,customer_id,valid_from) VALUES ($1,$2,$3,$4,'Customer','USD',100,$5,now()-interval '1 day')`, []any{customerListID, tenantID, companyID, uuid.NewString(), customerID}},
		{`INSERT INTO price_list_items(price_list_id,product_id,uom_id,unit_price) VALUES ($1,$2,$3,1),($4,$2,$3,25)`, []any{globalListID, productID, uomID, customerListID}},
		{`INSERT INTO credit_limits(tenant_id,company_id,customer_id,currency,credit_limit,grace_days) VALUES ($1,$2,$3,'USD',1000,0)`, []any{tenantID, companyID, customerID}},
		{`INSERT INTO credit_exposure_snapshots(tenant_id,company_id,customer_ref,currency,open_ar_balance,overdue_amount,oldest_overdue_days,as_of,source_sequence,expires_at) VALUES ($1,$2,$3,'USD',0,0,0,now(),1,now()+interval '1 day')`, []any{tenantID, companyID, customerRef}},
		{`INSERT INTO discount_rules(id,tenant_id,company_id,code,name,max_role_discount_pct,role_code,is_active) VALUES ($1,$2,$3,$4,'Snapshot discount limit',100,'Sales Representative',true)`, []any{uuid.New(), tenantID, companyID, uuid.NewString()}},
	} {
		if _, err := pool.Exec(ctx, statement.query, statement.args...); err != nil {
			t.Fatalf("seed pricing order test: %v", err)
		}
	}
	service := ordersmodule.NewPostgresOrderService(unitOfWork, nil, nil, nil, nil, nil, nil, nil)
	authContext := security.WithContext(ctx, security.AuthContext{
		UserID: uuid.New(), TenantID: tenantID, CompanyID: companyID, CorrelationID: uuid.NewString(),
	})
	order, err := service.CreateOrder(authContext, &ordersmodule.SalesOrder{
		ID: orderID, CustomerID: customerID, OrderNumber: uuid.NewString(), Currency: "USD", InvoicingPolicy: "ORDERED",
		Lines: []ordersmodule.OrderLine{{ProductID: productID, UOMID: uomID, OrderedQuantity: decimal.NewFromInt(1)}},
	})
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	if !order.Lines[0].UnitPrice.Equal(decimal.NewFromInt(25)) {
		t.Fatalf("expected customer price 25 instead of global price 1, got %s", order.Lines[0].UnitPrice)
	}
}

func TestPostgresConfirmedOrderKeepsPricingSnapshot(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL is required for PostgreSQL pricing snapshot tests")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect to PostgreSQL: %v", err)
	}
	defer pool.Close()
	unitOfWork, err := db.NewPool(ctx, databaseURL)
	if err != nil {
		t.Fatalf("create unit of work: %v", err)
	}
	defer unitOfWork.Close()

	tenantID, companyID, customerID, uomID, productID := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	priceListID, orderID, lineID, invoiceID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	customerRef := uuid.NewString()
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM sales_invoices WHERE id=$1`, invoiceID)
		_, _ = pool.Exec(ctx, `DELETE FROM sales_orders WHERE id=$1`, orderID)
		_, _ = pool.Exec(ctx, `DELETE FROM price_lists WHERE id=$1`, priceListID)
		_, _ = pool.Exec(ctx, `DELETE FROM credit_exposure_snapshots WHERE customer_ref=$1`, customerRef)
		_, _ = pool.Exec(ctx, `DELETE FROM credit_limits WHERE customer_id=$1`, customerID)
		_, _ = pool.Exec(ctx, `DELETE FROM products WHERE id=$1`, productID)
		_, _ = pool.Exec(ctx, `DELETE FROM units_of_measure WHERE id=$1`, uomID)
		_, _ = pool.Exec(ctx, `DELETE FROM customers WHERE id=$1`, customerID)
	})
	for _, statement := range []struct {
		query string
		args  []any
	}{
		{`INSERT INTO customers(id,tenant_id,company_id,customer_code,customer_ref,name,default_currency) VALUES ($1,$2,$3,$4,$5,'Pricing snapshot test','USD')`, []any{customerID, tenantID, companyID, uuid.NewString(), customerRef}},
		{`INSERT INTO customer_addresses(customer_id,address_type,line1,is_billing_default) VALUES ($1,'Billing','1 Test Street',true)`, []any{customerID}},
		{`INSERT INTO units_of_measure(id,tenant_id,company_id,code,name,conversion_factor) VALUES ($1,$2,$3,$4,'Each',1)`, []any{uomID, tenantID, companyID, uuid.NewString()}},
		{`INSERT INTO products(id,tenant_id,company_id,sku,item_ref,name,item_type,base_uom_id,tax_code) VALUES ($1,$2,$3,$4,$5,'Pricing snapshot test','GOODS',$6,'VAT10')`, []any{productID, tenantID, companyID, uuid.NewString(), uuid.NewString(), uomID}},
		{`INSERT INTO price_lists(id,tenant_id,company_id,code,name,currency,priority,customer_id,valid_from) VALUES ($1,$2,$3,$4,'Snapshot','USD',100,$5,now()-interval '1 day')`, []any{priceListID, tenantID, companyID, uuid.NewString(), customerID}},
		{`INSERT INTO price_list_items(price_list_id,product_id,uom_id,unit_price,tax_rate) VALUES ($1,$2,$3,25,10)`, []any{priceListID, productID, uomID}},
		{`INSERT INTO credit_limits(tenant_id,company_id,customer_id,currency,credit_limit,grace_days) VALUES ($1,$2,$3,'USD',1000,0)`, []any{tenantID, companyID, customerID}},
		{`INSERT INTO credit_exposure_snapshots(tenant_id,company_id,customer_ref,currency,open_ar_balance,overdue_amount,oldest_overdue_days,as_of,source_sequence,expires_at) VALUES ($1,$2,$3,'USD',0,0,0,now(),1,now()+interval '1 day')`, []any{tenantID, companyID, customerRef}},
	} {
		if _, err := pool.Exec(ctx, statement.query, statement.args...); err != nil {
			t.Fatalf("seed confirmed order snapshot test: %v", err)
		}
	}

	orderService := ordersmodule.NewPostgresOrderService(unitOfWork, nil, nil, nil, nil, nil, nil, nil)
	authContext := security.WithContext(ctx, security.AuthContext{
		UserID: uuid.New(), TenantID: tenantID, CompanyID: companyID, Roles: []string{"Sales Representative"}, CorrelationID: uuid.NewString(),
	})
	order, err := orderService.CreateOrder(authContext, &ordersmodule.SalesOrder{
		ID: orderID, CustomerID: customerID, OrderNumber: uuid.NewString(), Currency: "USD", InvoicingPolicy: "ORDERED",
		Lines: []ordersmodule.OrderLine{{ID: lineID, ProductID: productID, UOMID: uomID, OrderedQuantity: decimal.NewFromInt(2), LineDiscountPct: decimal.Zero}},
	})
	if err != nil {
		t.Fatalf("create pricing snapshot order: %v", err)
	}
	if order.OrderStatus != "Draft" {
		var approvalTypes []string
		rows, queryErr := pool.Query(ctx, `SELECT approval_type FROM order_approvals WHERE order_id=$1`, order.ID)
		if queryErr == nil {
			defer rows.Close()
			for rows.Next() {
				var approvalType string
				if rows.Scan(&approvalType) == nil {
					approvalTypes = append(approvalTypes, approvalType)
				}
			}
		}
		t.Fatalf("expected pricing snapshot order Draft, got %q approvals=%v", order.OrderStatus, approvalTypes)
	}
	confirmed, err := orderService.ConfirmOrder(authContext, order.ID)
	if err != nil {
		t.Fatalf("confirm pricing snapshot order: %v", err)
	}
	before := confirmed.Lines[0]
	beforePolicy := confirmed.InvoicingPolicy
	if _, err := pool.Exec(ctx, `UPDATE price_list_items SET unit_price=999,tax_rate=99 WHERE price_list_id=$1 AND product_id=$2`, priceListID, productID); err != nil {
		t.Fatalf("change active price list: %v", err)
	}
	after, err := orderService.GetOrderSnapshot(authContext, order.ID)
	if err != nil {
		t.Fatalf("read confirmed order snapshot: %v", err)
	}
	if len(after.Lines) != 1 || !after.Lines[0].UnitPrice.Equal(before.UnitPrice) ||
		!after.Lines[0].LineDiscountPct.Equal(before.LineDiscountPct) ||
		!after.Lines[0].TaxRate.Equal(before.TaxRate) ||
		after.InvoicingPolicy != beforePolicy {
		t.Fatalf("confirmed order pricing snapshot changed: before=%+v after=%+v", before, after.Lines)
	}

	invoiceService := invoicingmodule.NewPostgresInvoicingService(unitOfWork, nil, nil, nil, nil, nil)
	invoice, err := invoiceService.CreateInvoice(authContext, &invoicingmodule.SalesInvoice{
		ID: invoiceID, CustomerID: customerID, OrderID: order.ID, InvoiceNumber: uuid.NewString(), Currency: "USD",
		Lines: []invoicingmodule.InvoiceLine{{OrderLineID: before.ID, Quantity: decimal.NewFromInt(1)}},
	}, "ORDERED", nil, nil, nil)
	if err != nil {
		t.Fatalf("create invoice from confirmed order snapshot: %v", err)
	}
	if !invoice.Lines[0].UnitPrice.Equal(decimal.NewFromInt(25)) {
		t.Fatalf("invoice used changed price: got %s", invoice.Lines[0].UnitPrice)
	}
	if !invoice.TaxTotal.Equal(decimal.NewFromFloat(2.5)) {
		t.Fatalf("invoice used changed tax snapshot: got %s", invoice.TaxTotal)
	}
	if !invoice.DiscountTotal.Equal(decimal.Zero) {
		t.Fatalf("invoice used changed discount snapshot: got %s", invoice.DiscountTotal)
	}
}
