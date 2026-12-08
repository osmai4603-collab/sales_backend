package postgres

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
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
		ORDER BY `+orderPriceListOrderBy+`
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
		{`INSERT INTO units_of_measure(id,tenant_id,company_id,code,name,conversion_factor) VALUES ($1,$2,$3,$4,'Each',1)`, []any{uomID, tenantID, companyID, uuid.NewString()}},
		{`INSERT INTO products(id,tenant_id,company_id,sku,item_ref,name,item_type,base_uom_id) VALUES ($1,$2,$3,$4,$5,'Pricing order test','GOODS',$6)`, []any{productID, tenantID, companyID, uuid.NewString(), uuid.NewString(), uomID}},
		{`INSERT INTO price_lists(id,tenant_id,company_id,code,name,currency,priority,customer_id,valid_from) VALUES ($1,$2,$3,$4,'Global','USD',1,NULL,now()-interval '1 day')`, []any{globalListID, tenantID, companyID, uuid.NewString()}},
		{`INSERT INTO price_lists(id,tenant_id,company_id,code,name,currency,priority,customer_id,valid_from) VALUES ($1,$2,$3,$4,'Customer','USD',100,$5,now()-interval '1 day')`, []any{customerListID, tenantID, companyID, uuid.NewString(), customerID}},
		{`INSERT INTO price_list_items(price_list_id,product_id,uom_id,unit_price) VALUES ($1,$2,$3,1),($4,$2,$3,25)`, []any{globalListID, productID, uomID, customerListID}},
		{`INSERT INTO credit_limits(tenant_id,company_id,customer_id,currency,credit_limit,grace_days) VALUES ($1,$2,$3,'USD',1000,0)`, []any{tenantID, companyID, customerID}},
		{`INSERT INTO credit_exposure_snapshots(tenant_id,company_id,customer_ref,currency,open_ar_balance,overdue_amount,oldest_overdue_days,as_of,source_sequence,expires_at) VALUES ($1,$2,$3,'USD',0,0,0,now(),1,now()+interval '1 day')`, []any{tenantID, companyID, customerRef}},
	} {
		if _, err := pool.Exec(ctx, statement.query, statement.args...); err != nil {
			t.Fatalf("seed pricing order test: %v", err)
		}
	}
	service := NewService(unitOfWork, nil, nil)
	authContext := security.WithContext(ctx, security.AuthContext{
		UserID: uuid.New(), TenantID: tenantID, CompanyID: companyID, CorrelationID: uuid.NewString(),
	})
	order, err := service.CreateOrder(authContext, &SalesOrder{
		ID: orderID, CustomerID: customerID, OrderNumber: uuid.NewString(), Currency: "USD", InvoicingPolicy: "ORDERED",
		Lines: []OrderLine{{ProductID: productID, UOMID: uomID, OrderedQuantity: decimal.NewFromInt(1)}},
	})
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	if !order.Lines[0].UnitPrice.Equal(decimal.NewFromInt(25)) {
		t.Fatalf("expected customer price 25 instead of global price 1, got %s", order.Lines[0].UnitPrice)
	}
}
