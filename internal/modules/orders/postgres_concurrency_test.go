package orders

import (
	"context"
	"os"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
)

func TestPostgresConcurrentConfirmHasSingleWinner(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL is required for PostgreSQL concurrency tests")
	}
	ctx := context.Background()
	rawPool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect to PostgreSQL: %v", err)
	}
	defer rawPool.Close()
	unitOfWork, err := db.NewPool(ctx, databaseURL)
	if err != nil {
		t.Fatalf("create unit of work: %v", err)
	}
	defer unitOfWork.Close()

	tenantID, companyID, userID := uuid.New(), uuid.New(), uuid.New()
	customerID, uomID, productID := uuid.New(), uuid.New(), uuid.New()
	orderID, lineID := uuid.New(), uuid.New()
	t.Cleanup(func() {
		_, _ = rawPool.Exec(ctx, `DELETE FROM sales_orders WHERE id=$1`, orderID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM products WHERE id=$1`, productID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM units_of_measure WHERE id=$1`, uomID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM customers WHERE id=$1`, customerID)
	})
	for _, statement := range []struct {
		query string
		args  []any
	}{
		{`INSERT INTO customers(id,tenant_id,company_id,customer_code,customer_ref,name,default_currency) VALUES ($1,$2,$3,$4,$5,'Concurrency test','USD')`, []any{customerID, tenantID, companyID, uuid.NewString(), uuid.NewString()}},
		{`INSERT INTO units_of_measure(id,tenant_id,company_id,code,name,conversion_factor) VALUES ($1,$2,$3,$4,'Each',1)`, []any{uomID, tenantID, companyID, uuid.NewString()}},
		{`INSERT INTO products(id,tenant_id,company_id,sku,item_ref,name,item_type,base_uom_id) VALUES ($1,$2,$3,$4,$5,'Concurrency test','GOODS',$6)`, []any{productID, tenantID, companyID, uuid.NewString(), uuid.NewString(), uomID}},
		{`INSERT INTO sales_orders(id,tenant_id,company_id,customer_id,order_number,currency,order_status,invoicing_policy) VALUES ($1,$2,$3,$4,$5,'USD','Draft','ORDERED')`, []any{orderID, tenantID, companyID, customerID, uuid.NewString()}},
		{`INSERT INTO sales_order_lines(id,order_id,product_id,uom_id,ordered_quantity,unit_price,tax_code) VALUES ($1,$2,$3,$4,1,1,'')`, []any{lineID, orderID, productID, uomID}},
	} {
		if _, err := rawPool.Exec(ctx, statement.query, statement.args...); err != nil {
			t.Fatalf("seed order confirmation test: %v", err)
		}
	}
	service := NewPostgresOrderService(unitOfWork, nil, nil)
	authContext := security.WithContext(ctx, security.AuthContext{
		UserID: userID, TenantID: tenantID, CompanyID: companyID, CorrelationID: uuid.NewString(),
	})
	var successes atomic.Int32
	var wait sync.WaitGroup
	for range 2 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			if _, err := service.ConfirmOrder(authContext, orderID); err == nil {
				successes.Add(1)
			}
		}()
	}
	wait.Wait()
	if got := successes.Load(); got != 1 {
		t.Fatalf("expected one successful concurrent confirmation, got %d", got)
	}
	var status string
	if err := rawPool.QueryRow(ctx, `SELECT order_status FROM sales_orders WHERE id=$1`, orderID).Scan(&status); err != nil {
		t.Fatalf("read order status: %v", err)
	}
	if status != "Confirmed" {
		t.Fatalf("expected final status Confirmed, got %q", status)
	}
}
