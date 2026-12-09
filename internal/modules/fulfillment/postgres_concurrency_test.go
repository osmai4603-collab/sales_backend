package fulfillment

import (
	"context"
	"os"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/osmai4603-collab/sales_backend/internal/modules/orders"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
	"github.com/shopspring/decimal"
)

func TestPostgresInvoicedDeliveryCannotBeChangedOrDeleted(t *testing.T) {
	interfaceType := reflect.TypeOf((*FulfillmentService)(nil)).Elem()
	for _, forbidden := range []string{"UpdateDelivery", "DeleteDelivery", "ChangeDelivery"} {
		if _, exists := interfaceType.MethodByName(forbidden); exists {
			t.Fatalf("fulfillment service exposes forbidden delivery mutation %s", forbidden)
		}
	}
	if _, exists := interfaceType.MethodByName("RecordDelivery"); !exists {
		t.Fatal("fulfillment service missing supported RecordDelivery command")
	}
	if _, exists := interfaceType.MethodByName("GetDeliveredSummary"); !exists {
		t.Fatal("fulfillment service missing read-only delivered summary")
	}
}

func TestPostgresConcurrentDeliveriesRespectOrderedQuantity(t *testing.T) {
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
		_, _ = rawPool.Exec(ctx, `DELETE FROM integration_outbox WHERE tenant_id=$1 AND company_id=$2`, tenantID, companyID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM deliveries WHERE order_id=$1`, orderID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM sales_orders WHERE id=$1`, orderID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM products WHERE id=$1`, productID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM units_of_measure WHERE id=$1`, uomID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM customers WHERE id=$1`, customerID)
	})
	seed := []struct {
		query string
		args  []any
	}{
		{`INSERT INTO customers(id,tenant_id,company_id,customer_code,customer_ref,name,default_currency) VALUES ($1,$2,$3,$4,$5,'Fulfillment test','USD')`, []any{customerID, tenantID, companyID, uuid.NewString(), uuid.NewString()}},
		{`INSERT INTO units_of_measure(id,tenant_id,company_id,code,name,conversion_factor) VALUES ($1,$2,$3,$4,'Each',1)`, []any{uomID, tenantID, companyID, uuid.NewString()}},
		{`INSERT INTO products(id,tenant_id,company_id,sku,item_ref,name,item_type,base_uom_id) VALUES ($1,$2,$3,$4,$5,'Fulfillment service test','SERVICE',$6)`, []any{productID, tenantID, companyID, uuid.NewString(), uuid.NewString(), uomID}},
		{`INSERT INTO sales_orders(id,tenant_id,company_id,customer_id,order_number,currency,order_status,invoicing_policy) VALUES ($1,$2,$3,$4,$5,'USD','Confirmed','ORDERED')`, []any{orderID, tenantID, companyID, customerID, uuid.NewString()}},
		{`INSERT INTO sales_order_lines(id,order_id,product_id,uom_id,ordered_quantity,unit_price) VALUES ($1,$2,$3,$4,10,1)`, []any{lineID, orderID, productID, uomID}},
	}
	for _, statement := range seed {
		if _, err := rawPool.Exec(ctx, statement.query, statement.args...); err != nil {
			t.Fatalf("seed delivery test: %v", err)
		}
	}
	bus := eventbus.New()
	if err := orders.RegisterEventListeners(bus); err != nil {
		t.Fatalf("register order event listeners: %v", err)
	}
	observedEvents := make(chan string, 8)
	for _, eventType := range []string{"DeliveryRecorded", "DeliveryCompleted", "OrderFulfillmentCompleted"} {
		if err := bus.RegisterHandler(eventType, func(_ context.Context, _ db.Tx, event eventbus.Event) error {
			observedEvents <- event.Type
			return nil
		}); err != nil {
			t.Fatalf("register %s handler: %v", eventType, err)
		}
	}
	service := NewPostgresFulfillmentService(unitOfWork, bus, nil, nil)
	authContext := security.WithContext(ctx, security.AuthContext{
		UserID: userID, TenantID: tenantID, CompanyID: companyID, CorrelationID: uuid.NewString(),
	})
	var successes atomic.Int32
	errors := make(chan error, 2)
	var wait sync.WaitGroup
	for range 2 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			_, err := service.RecordDelivery(authContext, RecordDeliveryCommand{
				OrderID: orderID,
				Delivery: &Delivery{
					ID: uuid.New(), DeliveryNumber: uuid.NewString(),
					Lines: []DeliveryLine{{OrderLineID: lineID, Quantity: decimal.NewFromInt(6)}},
				},
			})
			if err == nil {
				successes.Add(1)
			} else {
				errors <- err
			}
		}()
	}
	wait.Wait()
	close(errors)
	if got := successes.Load(); got != 1 {
		for err := range errors {
			t.Logf("delivery attempt failed: %v", err)
		}
		t.Fatalf("expected only one 6-unit delivery against 10 ordered units, got %d", got)
	}
	var delivered decimal.Decimal
	if err := rawPool.QueryRow(ctx, `SELECT delivered_quantity FROM sales_order_lines WHERE id=$1`, lineID).Scan(&delivered); err != nil {
		t.Fatalf("read delivered quantity: %v", err)
	}
	if !delivered.Equal(decimal.NewFromInt(6)) {
		t.Fatalf("expected exactly 6 delivered units, got %s", delivered)
	}
	for _, expected := range []string{"DeliveryRecorded", "DeliveryCompleted"} {
		if got := <-observedEvents; got != expected {
			t.Fatalf("expected event %s, got %s", expected, got)
		}
	}
	if _, err := service.RecordDelivery(authContext, RecordDeliveryCommand{
		OrderID: orderID,
		Delivery: &Delivery{
			ID: uuid.New(), DeliveryNumber: uuid.NewString(),
			Lines: []DeliveryLine{{OrderLineID: lineID, Quantity: decimal.NewFromInt(4)}},
		},
	}); err != nil {
		t.Fatalf("record final service delivery: %v", err)
	}
	for _, expected := range []string{"DeliveryRecorded", "DeliveryCompleted", "OrderFulfillmentCompleted"} {
		if got := <-observedEvents; got != expected {
			t.Fatalf("expected event %s, got %s", expected, got)
		}
	}
	var fulfillmentStatus string
	if err := rawPool.QueryRow(ctx, `SELECT fulfillment_status FROM sales_orders WHERE id=$1`, orderID).Scan(&fulfillmentStatus); err != nil {
		t.Fatalf("read order fulfillment status: %v", err)
	}
	if fulfillmentStatus != "Completed" {
		t.Fatalf("expected completed order fulfillment, got %q", fulfillmentStatus)
	}
}
