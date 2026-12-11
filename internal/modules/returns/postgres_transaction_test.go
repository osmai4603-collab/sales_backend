package returns

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/osmai4603-collab/sales_backend/internal/modules/customers"
	"github.com/osmai4603-collab/sales_backend/internal/modules/invoicing"
	"github.com/osmai4603-collab/sales_backend/internal/modules/orders"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
	"github.com/shopspring/decimal"
)

func TestPostgresReturnWorkflowClosesRowsBetweenStatements(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL is required for PostgreSQL return integration tests")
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
	customerID, invoiceID, invoiceLineID, returnID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	orderID, orderLineID, uomID, productID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	t.Cleanup(func() {
		_, _ = rawPool.Exec(ctx, `DELETE FROM credit_notes WHERE original_invoice_id=$1`, invoiceID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM sales_returns WHERE id=$1`, returnID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM sales_invoices WHERE id=$1`, invoiceID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM sales_orders WHERE id=$1`, orderID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM products WHERE id=$1`, productID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM units_of_measure WHERE id=$1`, uomID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM customers WHERE id=$1`, customerID)
	})
	if _, err := rawPool.Exec(ctx, `
		INSERT INTO customers(id,tenant_id,company_id,customer_code,customer_ref,name,default_currency)
		VALUES ($1,$2,$3,$4,$5,'Return test','USD')`,
		customerID, tenantID, companyID, uuid.NewString(), uuid.NewString()); err != nil {
		t.Fatalf("seed customer: %v", err)
	}
	if _, err := rawPool.Exec(ctx, `
		INSERT INTO units_of_measure(id,tenant_id,company_id,code,name,conversion_factor)
		VALUES ($1,$2,$3,'EA','Each',1)`, uomID, tenantID, companyID); err != nil {
		t.Fatalf("seed unit of measure: %v", err)
	}
	if _, err := rawPool.Exec(ctx, `
		INSERT INTO products(id,tenant_id,company_id,sku,item_ref,name,item_type,base_uom_id)
		VALUES ($1,$2,$3,$4,$5,'Return product','GOODS',$6)`,
		productID, tenantID, companyID, uuid.NewString(), uuid.NewString(), uomID); err != nil {
		t.Fatalf("seed product: %v", err)
	}
	if _, err := rawPool.Exec(ctx, `
		INSERT INTO sales_orders(id,tenant_id,company_id,customer_id,order_number,currency,order_status,invoicing_policy)
		VALUES ($1,$2,$3,$4,$5,'USD','Confirmed','ORDERED')`,
		orderID, tenantID, companyID, customerID, uuid.NewString()); err != nil {
		t.Fatalf("seed order: %v", err)
	}
	if _, err := rawPool.Exec(ctx, `
		INSERT INTO sales_order_lines(id,order_id,product_id,uom_id,ordered_quantity,unit_price,line_discount_pct,tax_rate,tax_code)
		VALUES ($1,$2,$3,$4,2,50,10,10,'VAT')`,
		orderLineID, orderID, productID, uomID); err != nil {
		t.Fatalf("seed order line: %v", err)
	}
	if _, err := rawPool.Exec(ctx, `
		INSERT INTO sales_invoices(id,tenant_id,company_id,customer_id,order_id,invoice_number,commercial_status,accounting_status,currency,subtotal,discount_total,tax_total,total,created_by)
		VALUES ($1,$2,$3,$4,$5,$6,'COMMERCIAL_POSTED','PENDING','USD',100,10,9,99,$7)`,
		invoiceID, tenantID, companyID, customerID, orderID, uuid.NewString(), userID); err != nil {
		t.Fatalf("seed invoice: %v", err)
	}
	if _, err := rawPool.Exec(ctx, `
		INSERT INTO sales_invoice_lines(id,invoice_id,order_line_id,product_id,quantity,unit_price,discount,tax,net_amount)
		VALUES ($1,$2,$3,$4,2,50,10,9,90)`,
		invoiceLineID, invoiceID, orderLineID, productID); err != nil {
		t.Fatalf("seed invoice line: %v", err)
	}

	bus := eventbus.New()
	if err := invoicing.RegisterReturnApprovalHandler(
		bus, bus, nil, customers.NewPostgresCustomerReader(),
		orders.NewPostgresOrderReader(nil, nil),
	); err != nil {
		t.Fatalf("register return approval handler: %v", err)
	}
	service := NewPostgresReturnsService(unitOfWork, bus, nil, nil, nil, nil)
	authContext := security.WithContext(ctx, security.AuthContext{
		UserID: userID, TenantID: tenantID, CompanyID: companyID, CorrelationID: uuid.NewString(),
	})
	ret, err := service.RequestReturn(authContext, &SalesReturn{
		ID: returnID, OriginalInvoiceID: invoiceID, ReturnNumber: uuid.NewString(), Reason: "Damaged",
		Lines: []ReturnLine{{ID: uuid.New(), InvoiceLineID: invoiceLineID, Quantity: decimal.NewFromInt(1)}},
	}, nil, nil)
	if err != nil {
		t.Fatalf("request return: %v", err)
	}
	if _, err := service.ApproveReturn(authContext, ret.ID); err != nil {
		t.Fatalf("approve return: %v", err)
	}
	var creditNotes int
	if err := rawPool.QueryRow(ctx, `SELECT count(*) FROM credit_notes WHERE original_invoice_id=$1`, invoiceID).Scan(&creditNotes); err != nil {
		t.Fatalf("count credit notes before inspection: %v", err)
	}
	if creditNotes != 0 {
		t.Fatalf("expected approval alone not to issue a credit note, got %d", creditNotes)
	}
	inspected, err := service.InspectReturn(authContext, ret.ID)
	if err != nil {
		t.Fatalf("inspect return: %v", err)
	}
	if inspected.Status != "Inspected" {
		t.Fatalf("expected return status Inspected, got %q", inspected.Status)
	}
	if err := rawPool.QueryRow(ctx, `SELECT count(*) FROM credit_notes WHERE original_invoice_id=$1`, invoiceID).Scan(&creditNotes); err != nil {
		t.Fatalf("count return credit notes: %v", err)
	}
	if creditNotes != 1 {
		t.Fatalf("expected inspection to issue one credit note, got %d", creditNotes)
	}
	var subtotal, discount, tax, total decimal.Decimal
	if err := rawPool.QueryRow(ctx, `SELECT subtotal,discount_total,tax_total,total FROM credit_notes WHERE original_invoice_id=$1`, invoiceID).Scan(&subtotal, &discount, &tax, &total); err != nil {
		t.Fatalf("read credit note totals: %v", err)
	}
	if !subtotal.Equal(decimal.NewFromInt(50)) || !discount.Equal(decimal.NewFromInt(5)) ||
		!tax.Equal(decimal.New(45, -1)) || !total.Equal(decimal.New(495, -1)) {
		t.Fatalf("expected returned original price/discount/tax/total (50/5/4.5/49.5), got %s/%s/%s/%s", subtotal, discount, tax, total)
	}
	var unitPrice, lineDiscount, lineTax, netAmount decimal.Decimal
	if err := rawPool.QueryRow(ctx, `
		SELECT unit_price,discount,tax,net_amount FROM credit_note_lines WHERE invoice_line_id=$1`,
		invoiceLineID).Scan(&unitPrice, &lineDiscount, &lineTax, &netAmount); err != nil {
		t.Fatalf("read credit note line: %v", err)
	}
	if !unitPrice.Equal(decimal.NewFromInt(50)) || !lineDiscount.Equal(decimal.NewFromInt(5)) ||
		!lineTax.Equal(decimal.New(45, -1)) || !netAmount.Equal(decimal.NewFromInt(45)) {
		t.Fatalf("expected original line values 50/5/4.5/45, got %s/%s/%s/%s", unitPrice, lineDiscount, lineTax, netAmount)
	}
}
