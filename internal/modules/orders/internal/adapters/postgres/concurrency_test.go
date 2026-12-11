package postgres_test

import (
	"context"
	"os"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	ordersmodule "github.com/osmai4603-collab/sales_backend/internal/modules/orders"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/shopspring/decimal"
)

type SalesOrder = ordersmodule.SalesOrder
type OrderLine = ordersmodule.OrderLine

const (
	Ordered = ordersmodule.Ordered
	Pending = ordersmodule.Pending
)

var ErrInvalidApproval = ordersmodule.ErrInvalidApproval

func TestPostgresConfirmedOrderRejectsMutation(t *testing.T) {
	interfaceType := reflect.TypeOf((*ordersmodule.OrderService)(nil)).Elem()
	for _, forbidden := range []string{"UpdateOrder", "UpdateOrderLines", "DeleteOrder", "DeleteOrderLines"} {
		if _, exists := interfaceType.MethodByName(forbidden); exists {
			t.Fatalf("order service exposes forbidden mutation %s", forbidden)
		}
	}
	if _, exists := interfaceType.MethodByName("GetOrderSnapshot"); !exists {
		t.Fatal("order service missing confirmed-order read surface")
	}
}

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
	service := ordersmodule.NewPostgresOrderService(unitOfWork, nil, nil, nil, nil, nil, nil, nil)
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

func TestPostgresDiscountAndCreditOverLimitCreatePendingApprovals(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL is required for PostgreSQL approval tests")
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

	tenantID, companyID := uuid.New(), uuid.New()
	customerID, uomID, productID := uuid.New(), uuid.New(), uuid.New()
	priceListID, discountOrderID, creditOrderID := uuid.New(), uuid.New(), uuid.New()
	customerRef := uuid.NewString()
	t.Cleanup(func() {
		_, _ = rawPool.Exec(ctx, `DELETE FROM sales_orders WHERE tenant_id=$1 AND company_id=$2`, tenantID, companyID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM credit_exposure_snapshots WHERE customer_ref=$1`, customerRef)
		_, _ = rawPool.Exec(ctx, `DELETE FROM credit_limits WHERE customer_id=$1`, customerID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM discount_rules WHERE tenant_id=$1 AND company_id=$2`, tenantID, companyID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM products WHERE id=$1`, productID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM units_of_measure WHERE id=$1`, uomID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM customers WHERE id=$1`, customerID)
	})
	for _, statement := range []struct {
		query string
		args  []any
	}{
		{`INSERT INTO customers(id,tenant_id,company_id,customer_code,customer_ref,name,default_currency) VALUES ($1,$2,$3,$4,$5,'Approval test','USD')`, []any{customerID, tenantID, companyID, uuid.NewString(), customerRef}},
		{`INSERT INTO customer_addresses(customer_id,address_type,line1,is_billing_default) VALUES ($1,'Billing','1 Test Street',true)`, []any{customerID}},
		{`INSERT INTO units_of_measure(id,tenant_id,company_id,code,name,conversion_factor) VALUES ($1,$2,$3,$4,'Each',1)`, []any{uomID, tenantID, companyID, uuid.NewString()}},
		{`INSERT INTO products(id,tenant_id,company_id,sku,item_ref,name,item_type,base_uom_id) VALUES ($1,$2,$3,$4,$5,'Approval test','GOODS',$6)`, []any{productID, tenantID, companyID, uuid.NewString(), uuid.NewString(), uomID}},
		{`INSERT INTO price_lists(id,tenant_id,company_id,code,name,currency,priority,valid_from) VALUES ($1,$2,$3,$4,'Approval','USD',100,now()-interval '1 day')`, []any{priceListID, tenantID, companyID, uuid.NewString()}},
		{`INSERT INTO price_list_items(price_list_id,product_id,uom_id,unit_price,tax_rate) VALUES ($1,$2,$3,10,0)`, []any{priceListID, productID, uomID}},
		{`INSERT INTO credit_limits(tenant_id,company_id,customer_id,currency,credit_limit,grace_days) VALUES ($1,$2,$3,'USD',100,0)`, []any{tenantID, companyID, customerID}},
		{`INSERT INTO credit_exposure_snapshots(tenant_id,company_id,customer_ref,currency,open_ar_balance,overdue_amount,oldest_overdue_days,as_of,source_sequence,expires_at) VALUES ($1,$2,$3,'USD',90,0,0,now(),1,now()+interval '1 day')`, []any{tenantID, companyID, customerRef}},
		{`INSERT INTO discount_rules(id,tenant_id,company_id,code,name,max_role_discount_pct,role_code,is_active) VALUES ($1,$2,$3,$4,'Discount limit',10,'Sales Representative',true)`, []any{uuid.New(), tenantID, companyID, uuid.NewString()}},
	} {
		if _, err := rawPool.Exec(ctx, statement.query, statement.args...); err != nil {
			t.Fatalf("seed approval test: %v", err)
		}
	}

	service := ordersmodule.NewPostgresOrderService(unitOfWork, nil, nil, nil, nil, nil, nil, nil)
	representativeID, managerID := uuid.New(), uuid.New()
	representativeContext := security.WithContext(ctx, security.AuthContext{
		UserID: representativeID, TenantID: tenantID, CompanyID: companyID,
		Roles: []string{"Sales Representative"}, CorrelationID: uuid.NewString(),
	})
	discountOrder, err := service.CreateOrder(representativeContext, &SalesOrder{
		ID: discountOrderID, CustomerID: customerID, OrderNumber: uuid.NewString(), Currency: "USD", InvoicingPolicy: Ordered,
		Lines: []OrderLine{{ProductID: productID, UOMID: uomID, OrderedQuantity: decimal.NewFromInt(1), UnitPrice: decimal.NewFromInt(10), LineDiscountPct: decimal.NewFromInt(20)}},
	})
	if err != nil {
		t.Fatalf("create discount approval order: %v", err)
	}
	if discountOrder.OrderStatus != Pending {
		t.Fatalf("expected discount order Pending, got %q", discountOrder.OrderStatus)
	}
	var discountApprovalCount int
	if err := rawPool.QueryRow(ctx, `SELECT count(*) FROM order_approvals WHERE order_id=$1 AND approval_type='DISCOUNT' AND status='Pending'`, discountOrderID).Scan(&discountApprovalCount); err != nil {
		t.Fatalf("read discount approval: %v", err)
	}
	if discountApprovalCount != 1 {
		t.Fatalf("expected one pending DISCOUNT approval, got %d", discountApprovalCount)
	}
	if _, err := service.ConfirmOrder(representativeContext, discountOrderID); err != ErrInvalidApproval {
		t.Fatalf("expected confirmation before approval to fail, got %v", err)
	}
	if _, err := service.ApproveOrder(representativeContext, discountOrderID, "DISCOUNT", representativeID, representativeID); err == nil {
		t.Fatal("Sales Representative approval should be rejected")
	}
	managerContext := security.WithContext(ctx, security.AuthContext{
		UserID: managerID, TenantID: tenantID, CompanyID: companyID,
		Roles: []string{"Sales Manager"}, CorrelationID: uuid.NewString(),
	})
	if _, err := service.ApproveOrder(managerContext, discountOrderID, "DISCOUNT", representativeID, managerID); err != nil {
		t.Fatalf("Sales Manager approve discount: %v", err)
	}
	if _, err := service.ConfirmOrder(managerContext, discountOrderID); err != nil {
		t.Fatalf("confirm approved discount order: %v", err)
	}

	creditOrder, err := service.CreateOrder(representativeContext, &SalesOrder{
		ID: creditOrderID, CustomerID: customerID, OrderNumber: uuid.NewString(), Currency: "USD", InvoicingPolicy: Ordered,
		Lines: []OrderLine{{ProductID: productID, UOMID: uomID, OrderedQuantity: decimal.NewFromInt(1), UnitPrice: decimal.NewFromInt(20)}},
	})
	if err != nil {
		t.Fatalf("create credit approval order: %v", err)
	}
	if creditOrder.OrderStatus != Pending {
		t.Fatalf("expected credit order Pending, got %q", creditOrder.OrderStatus)
	}
	var creditApprovalCount int
	if err := rawPool.QueryRow(ctx, `SELECT count(*) FROM order_approvals WHERE order_id=$1 AND approval_type='CREDIT' AND status='Pending'`, creditOrderID).Scan(&creditApprovalCount); err != nil {
		t.Fatalf("read credit approval: %v", err)
	}
	if creditApprovalCount != 1 {
		t.Fatalf("expected one pending CREDIT approval, got %d", creditApprovalCount)
	}
	if _, err := service.ConfirmOrder(representativeContext, creditOrderID); err != ErrInvalidApproval {
		t.Fatalf("expected credit confirmation before approval to fail, got %v", err)
	}
	if _, err := service.ApproveOrder(managerContext, creditOrderID, "CREDIT", representativeID, managerID); err != nil {
		t.Fatalf("Sales Manager approve credit: %v", err)
	}
	if _, err := service.ConfirmOrder(managerContext, creditOrderID); err != nil {
		t.Fatalf("confirm approved credit order: %v", err)
	}
}
