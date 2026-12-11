package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/audit"
	"github.com/osmai4603-collab/sales_backend/internal/modules/catalog"
	"github.com/osmai4603-collab/sales_backend/internal/modules/credit"
	"github.com/osmai4603-collab/sales_backend/internal/modules/customers"
	orderapplication "github.com/osmai4603-collab/sales_backend/internal/modules/orders/internal/application"
	"github.com/osmai4603-collab/sales_backend/internal/modules/orders/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/modules/pricing"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
	"github.com/shopspring/decimal"
)

type SalesOrder = domain.SalesOrder
type OrderLine = domain.OrderLine
type OrderApproval = domain.OrderApproval
type OrderStatus = domain.OrderStatus
type FulfillmentStatus = domain.FulfillmentStatus
type InvoicingStatus = domain.InvoicingStatus
type PaymentStatus = domain.PaymentStatus

const Pending = domain.Pending

var (
	ErrEmptyOrInvalidOrder     = domain.ErrEmptyOrInvalidOrder
	ErrInvalidApproval         = domain.ErrInvalidApproval
	ErrInvalidOrderTransition  = domain.ErrInvalidOrderTransition
	ErrOrderAlreadyInExecution = domain.ErrOrderAlreadyInExecution
	ErrSegregationOfDuties     = domain.ErrSegregationOfDuties
)

type postgresOrderService struct {
	uow            db.UnitOfWork
	bus            eventbus.EventBus
	audit          audit.AuditRecorder
	customerReader customers.CustomerReader
	catalogReader  catalog.CatalogReader
	pricingReader  pricing.PricingReader
	creditReader   credit.CreditReader
	authorizer     security.Authorizer
}

const orderPriceListOrderBy = "(pl.customer_id=$5) DESC NULLS LAST,pl.priority,pl.valid_from DESC"

func NewService(
	uow db.UnitOfWork,
	bus eventbus.EventBus,
	recorder audit.AuditRecorder,
	customerReader customers.CustomerReader,
	catalogReader catalog.CatalogReader,
	pricingReader pricing.PricingReader,
	creditReader credit.CreditReader,
	authorizer security.Authorizer,
) *postgresOrderService {
	if authorizer == nil {
		authorizer = security.NewAuthorizer()
	}
	service := &postgresOrderService{uow: uow, bus: bus, audit: recorder}
	service.authorizer = authorizer
	service.customerReader = customerReader
	if service.customerReader == nil {
		service.customerReader = customers.NewPostgresCustomerReader()
	}
	service.catalogReader = catalogReader
	if service.catalogReader == nil {
		service.catalogReader = catalog.NewPostgresCatalogReader()
	}
	service.pricingReader = pricingReader
	if service.pricingReader == nil {
		service.pricingReader = pricing.NewPostgresPricingReader()
	}
	service.creditReader = creditReader
	if service.creditReader == nil {
		service.creditReader = credit.NewPostgresCreditReader()
	}
	return service
}

func (s *postgresOrderService) CreateOrder(ctx context.Context, order *SalesOrder) (*SalesOrder, error) {
	if order == nil {
		return nil, ErrEmptyOrInvalidOrder
	}
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, security.ErrUnauthorized
	}
	if order.ID == uuid.Nil {
		order.ID = uuid.New()
	}
	for i := range order.Lines {
		if order.Lines[i].ID == uuid.Nil {
			order.Lines[i].ID = uuid.New()
		}
	}
	created, err := domainFromOrder(order)
	if err != nil {
		return nil, err
	}
	created.TenantID = auth.TenantID
	created.CompanyID = auth.CompanyID
	err = s.uow.WithinTx(ctx, func(tx db.Tx) error {
		customer, err := s.customerReader.GetActiveCustomerForOrder(ctx, tx, auth.TenantID, auth.CompanyID, created.CustomerID)
		if err != nil {
			if errors.Is(err, customers.ErrValidation) {
				return ErrEmptyOrInvalidOrder
			}
			return err
		}
		customerRef := customer.CustomerRef
		if !strings.EqualFold(strings.TrimSpace(customer.DefaultCurrency), strings.TrimSpace(created.Currency)) {
			return ErrEmptyOrInvalidOrder
		}
		if !customer.HasDefaultBillingAddress {
			return ErrEmptyOrInvalidOrder
		}
		if strings.TrimSpace(customerRef) == "" {
			return ErrEmptyOrInvalidOrder
		}
		var maximumDiscount decimal.Decimal
		maximumDiscount, err = s.pricingReader.GetMaximumRoleDiscount(ctx, tx, auth.TenantID, auth.CompanyID, auth.Roles)
		if err != nil {
			return err
		}
		requiresDiscountApproval := false
		created.Subtotal, created.DiscountTotal, created.TaxTotal = decimal.Zero, decimal.Zero, decimal.Zero
		for i := range created.Lines {
			line := &created.Lines[i]
			products, err := s.catalogReader.ResolveProductUnits(ctx, tx, auth.TenantID, auth.CompanyID, []uuid.UUID{line.ProductID})
			if err != nil {
				return err
			}
			product, ok := products[line.ProductID]
			if !ok || !product.IsSellable {
				return ErrEmptyOrInvalidOrder
			}
			if line.UOMID == uuid.Nil {
				line.UOMID = product.BaseUOMID
			}
			price, err := s.pricingReader.ResolveLinePrice(ctx, tx, auth.TenantID, auth.CompanyID,
				created.CustomerID, line.ProductID, line.UOMID, created.Currency)
			if err != nil {
				return ErrEmptyOrInvalidOrder
			}
			line.UnitPrice = price.UnitPrice
			line.TaxRate = price.TaxRate
			line.TaxCode = product.TaxCode
			if line.TaxCode == "" {
				line.TaxCode = price.TaxCode
			}
			if line.LineDiscountPct.GreaterThan(maximumDiscount) {
				requiresDiscountApproval = true
			}
		}
		pricing, lines, _ := orderapplication.CalculatePricing(created.Lines)
		created.Lines = lines
		created.Subtotal = pricing.Subtotal
		created.DiscountTotal = pricing.DiscountTotal
		created.TaxTotal = pricing.TaxTotal
		created.Total = pricing.Total
		if requiresDiscountApproval {
			created.Approvals = append(created.Approvals, OrderApproval{ID: uuid.New(), ApprovalType: "DISCOUNT", Status: "Pending", RequestedBy: auth.UserID})
		}

		creditApproval, err := evaluateCreditApproval(ctx, tx, created, customerRef, s.creditReader)
		if err != nil {
			return err
		}
		if creditApproval {
			created.Approvals = append(created.Approvals, OrderApproval{ID: uuid.New(), ApprovalType: "CREDIT", Status: "Pending", RequestedBy: auth.UserID})
		}
		if len(created.Approvals) > 0 {
			created.OrderStatus = Pending
		}
		tag, err := tx.Exec(ctx, `
			INSERT INTO sales_orders
			(id,tenant_id,company_id,customer_id,order_number,currency,order_status,fulfillment_status,
			 invoicing_status,payment_status,invoicing_policy,version,subtotal,discount_total,tax_total,total)
			VALUES ($1,$2,$3,$4,$5,$6,$12,'Not Started','Not Invoiced','Unpaid',$7,1,$8,$9,$10,$11)
			ON CONFLICT (tenant_id,company_id,order_number) DO NOTHING`,
			created.ID, auth.TenantID, auth.CompanyID, created.CustomerID, created.OrderNumber, created.Currency,
			created.InvoicingPolicy, created.Subtotal, created.DiscountTotal, created.TaxTotal, created.Total, created.OrderStatus)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("order number %q already exists", created.OrderNumber)
		}
		for _, line := range created.Lines {
			if _, err := tx.Exec(ctx, `
				INSERT INTO sales_order_lines
				(id,order_id,product_id,uom_id,ordered_quantity,delivered_quantity,invoiced_quantity,unit_price,line_discount_pct,tax_rate,tax_code,net_amount)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
				line.ID, created.ID, line.ProductID, line.UOMID, line.OrderedQuantity, line.DeliveredQuantity, line.InvoicedQuantity,
				line.UnitPrice, line.LineDiscountPct, line.TaxRate, line.TaxCode, line.NetAmount); err != nil {
				return err
			}
		}
		for _, approval := range created.Approvals {
			if approval.ApprovalType != "DISCOUNT" && approval.ApprovalType != "CREDIT" {
				return ErrInvalidApproval
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO order_approvals
				(id,tenant_id,company_id,order_id,approval_type,status,requested_by,reason)
				VALUES ($1,$2,$3,$4,$5,'Pending',$6,$7)`,
				approval.ID, auth.TenantID, auth.CompanyID, created.ID, approval.ApprovalType, auth.UserID, "Approval required"); err != nil {
				return err
			}
		}
		return s.recordCreateAudit(ctx, tx, auth, created)
	})
	if err != nil {
		return nil, err
	}
	return cloneOrder(created), nil
}

func domainFromOrder(order *SalesOrder) (*SalesOrder, error) {
	return domain.NewSalesOrder(order.ID, order.TenantID, order.CompanyID, order.CustomerID, order.OrderNumber, order.Currency, order.InvoicingPolicy, order.Lines)
}

func evaluateCreditApproval(ctx context.Context, tx db.Tx, order *SalesOrder, customerRef string, reader credit.CreditReader) (bool, error) {
	state, err := reader.GetCustomerCreditState(ctx, tx, order.TenantID, order.CompanyID, order.CustomerID, customerRef, order.Currency)
	if err != nil {
		return false, err
	}
	if !state.HasLimit {
		return true, nil
	}
	var pending decimal.Decimal
	pendingRows, err := tx.Query(ctx, `
		SELECT coalesce(sum(total),0) FROM sales_orders
		WHERE tenant_id=$1 AND company_id=$2 AND customer_id=$3
		  AND currency=$4
		  AND order_status IN ('Pending','Confirmed')`,
		order.TenantID, order.CompanyID, order.CustomerID, order.Currency)
	if err != nil {
		return false, err
	}
	if pendingRows.Next() {
		if err := pendingRows.Scan(&pending); err != nil {
			pendingRows.Close()
			return false, err
		}
	}
	pendingRows.Close()
	evaluation, err := credit.NewCreditEvaluator().EvaluateOrderCredit(
		credit.CreditLimit{Amount: state.CreditLimit, Currency: order.Currency, GraceDays: state.GraceDays},
		state.Snapshot, order.Total, pending, false, time.Now().UTC())
	if err != nil {
		return false, err
	}
	if evaluation.Decision == credit.Blocked {
		return false, domain.ErrCreditBlocked
	}
	return evaluation.Decision == credit.RequiresManagerApproval, nil
}

func (s *postgresOrderService) ConfirmOrder(ctx context.Context, id uuid.UUID) (*SalesOrder, error) {
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, security.ErrUnauthorized
	}
	var result *SalesOrder
	err := s.uow.WithinTx(ctx, func(tx db.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT order_status,fulfillment_status,invoicing_status,payment_status,invoicing_policy,
			       version,subtotal,discount_total,tax_total,total,customer_id
			FROM sales_orders
			WHERE id=$1 AND tenant_id=$2 AND company_id=$3
			FOR UPDATE`, id, auth.TenantID, auth.CompanyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		if !rows.Next() {
			return ErrInvalidOrderTransition
		}
		o := &SalesOrder{ID: id, TenantID: auth.TenantID, CompanyID: auth.CompanyID}
		if err := rows.Scan(&o.OrderStatus, &o.FulfillmentStatus, &o.InvoicingStatus, &o.PaymentStatus, &o.InvoicingPolicy,
			&o.Version, &o.Subtotal, &o.DiscountTotal, &o.TaxTotal, &o.Total, &o.CustomerID); err != nil {
			return err
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		lineRows, err := tx.Query(ctx, `
			SELECT id,product_id,uom_id,ordered_quantity,delivered_quantity,invoiced_quantity,
			       unit_price,line_discount_pct,tax_rate,tax_code,net_amount
			FROM sales_order_lines WHERE order_id=$1`, id)
		if err != nil {
			return err
		}
		defer lineRows.Close()
		for lineRows.Next() {
			var l OrderLine
			if err := lineRows.Scan(&l.ID, &l.ProductID, &l.UOMID, &l.OrderedQuantity,
				&l.DeliveredQuantity, &l.InvoicedQuantity, &l.UnitPrice,
				&l.LineDiscountPct, &l.TaxRate, &l.TaxCode, &l.NetAmount); err != nil {
				return err
			}
			o.Lines = append(o.Lines, l)
		}
		if err := lineRows.Err(); err != nil {
			lineRows.Close()
			return err
		}
		lineRows.Close()
		approvalRows, err := tx.Query(ctx, `
			SELECT id,approval_type,status,requested_by,coalesce(decided_by,'00000000-0000-0000-0000-000000000000'::uuid)
			FROM order_approvals WHERE order_id=$1 AND tenant_id=$2 AND company_id=$3 FOR UPDATE`,
			id, auth.TenantID, auth.CompanyID)
		if err != nil {
			return err
		}
		for approvalRows.Next() {
			var approval OrderApproval
			if err := approvalRows.Scan(&approval.ID, &approval.ApprovalType, &approval.Status, &approval.RequestedBy, &approval.DecidedBy); err != nil {
				approvalRows.Close()
				return err
			}
			o.Approvals = append(o.Approvals, approval)
		}
		if err := approvalRows.Err(); err != nil {
			approvalRows.Close()
			return err
		}
		approvalRows.Close()
		before := o.OrderStatus
		if err := o.Confirm(); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
			UPDATE sales_orders SET order_status='Confirmed',
			       snapshot=jsonb_build_object('order',to_jsonb(sales_orders.*),
			          'lines',(SELECT coalesce(jsonb_agg(to_jsonb(sol.*)),'[]'::jsonb) FROM sales_order_lines sol WHERE sol.order_id=sales_orders.id)),
			       version=version+1,updated_at=now()
			WHERE id=$1 AND tenant_id=$2 AND company_id=$3 AND version=$4`,
			id, auth.TenantID, auth.CompanyID, o.Version-1)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("optimistic concurrency conflict")
		}
		if s.audit != nil {
			if err := s.audit.RecordStateTransition(ctx, tx, audit.TransitionEntry{
				TenantID: auth.TenantID, CompanyID: auth.CompanyID, AggregateType: "sales_order",
				AggregateID: id, FromStatus: string(before), ToStatus: string(o.OrderStatus),
				ActorID: auth.UserID, CorrelationID: auth.CorrelationID,
			}); err != nil {
				return err
			}
		}
		if s.bus != nil {
			payload, err := buildOrderWirePayload(ctx, tx, o, s.customerReader, s.catalogReader)
			if err != nil {
				return err
			}
			if err := s.bus.PublishWithinTx(ctx, tx, eventbus.Event{Type: "OrderConfirmed", TenantID: auth.TenantID, CompanyID: auth.CompanyID, AggregateID: id, Payload: payload}); err != nil {
				return err
			}
		}

		result = cloneOrder(o)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func buildOrderWirePayload(ctx context.Context, tx db.Tx, order *SalesOrder, customerReader customers.CustomerReader, catalogReader catalog.CatalogReader) (map[string]any, error) {
	customerRef, err := customerReader.GetCustomerRef(ctx, tx, order.TenantID, order.CompanyID, order.CustomerID)
	if err != nil {
		return nil, err
	}
	productIDs := make([]uuid.UUID, 0, len(order.Lines))
	for _, line := range order.Lines {
		productIDs = append(productIDs, line.ProductID)
	}
	products, err := catalogReader.ResolveProductUnits(ctx, tx, order.TenantID, order.CompanyID, productIDs)
	if err != nil {
		return nil, err
	}
	lines := make([]map[string]string, 0, len(order.Lines))
	taxes := make([]map[string]string, 0)
	discounts := make([]map[string]string, 0)
	for _, line := range order.Lines {
		product, ok := products[line.ProductID]
		if !ok || product.ItemRef == "" || product.UOMCode == "" {
			return nil, fmt.Errorf("order line %s is missing catalog data", line.ID)
		}
		taxCode := line.TaxCode
		if taxCode == "" {
			taxCode = product.TaxCode
		}
		base := line.OrderedQuantity.Mul(line.UnitPrice).Round(4)
		discount := base.Mul(line.LineDiscountPct).Div(decimal.NewFromInt(100)).Round(4)
		tax := base.Sub(discount).Mul(line.TaxRate).Div(decimal.NewFromInt(100)).Round(4)
		if (!tax.IsZero() || !line.TaxRate.IsZero()) && taxCode == "" {
			return nil, fmt.Errorf("order line %s is missing tax_code", line.ID)
		}
		if !base.Sub(discount).Equal(line.NetAmount) {
			return nil, fmt.Errorf("order line %s has inconsistent net amount", line.ID)
		}
		lines = append(lines, map[string]string{
			"line_id": line.ID.String(), "item_ref": product.ItemRef, "description": product.Name,
			"quantity": line.OrderedQuantity.String(), "unit": product.UOMCode, "unit_price": line.UnitPrice.String(),
			"net_amount": base.String(),
		})
		if !tax.IsZero() || !line.TaxRate.IsZero() {
			taxes = append(taxes, map[string]string{
				"tax_code": taxCode, "rate": line.TaxRate.Div(decimal.NewFromInt(100)).String(), "amount": tax.String(),
			})
		}
		if !discount.IsZero() {
			discounts = append(discounts, map[string]string{"line_id": line.ID.String(), "amount": discount.String()})
		}
	}
	if len(lines) == 0 || customerRef == "" || order.OrderNumber == "" || order.Currency == "" {
		return nil, fmt.Errorf("order wire payload requires customer, document, currency, and lines")
	}
	return map[string]any{
		"order_id": order.ID.String(), "document_id": order.OrderNumber, "customer_ref": customerRef,
		"currency": order.Currency, "lines": lines, "taxes": taxes, "discounts": discounts,
		"subtotal": order.Subtotal.String(), "discount": order.DiscountTotal.String(),
		"tax": order.TaxTotal.String(), "total": order.Total.String(),
	}, nil
}

func (s *postgresOrderService) ApproveOrder(ctx context.Context, id uuid.UUID, approvalType string, requester, approver uuid.UUID) (*SalesOrder, error) {
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, security.ErrUnauthorized
	}
	if err := s.authorizer.Authorize(ctx, "sales.approve"); err != nil {
		return nil, err
	}
	if err := s.authorizer.CheckSegregationOfDuties(ctx, "approve_discount", requester); err != nil && approvalType == "DISCOUNT" {
		return nil, ErrSegregationOfDuties
	}
	var result *SalesOrder
	err := s.uow.WithinTx(ctx, func(tx db.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE order_approvals SET status='Approved',decided_by=$1,decided_at=now()
			WHERE order_id=$2 AND tenant_id=$3 AND company_id=$4 AND approval_type=$5 AND status='Pending' AND requested_by<>$1`,
			auth.UserID, id, auth.TenantID, auth.CompanyID, approvalType)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return ErrInvalidApproval
		}
		result = &SalesOrder{ID: id, TenantID: auth.TenantID, CompanyID: auth.CompanyID, OrderStatus: Pending}
		if s.audit != nil {
			if err := s.audit.Record(ctx, tx, audit.AuditEntry{TenantID: auth.TenantID, CompanyID: auth.CompanyID, ActorID: auth.UserID,
				Action: "approve_order", AggregateType: "sales_order", AggregateID: id, CorrelationID: auth.CorrelationID,
				BeforeState: map[string]any{"status": "Pending"}, AfterState: map[string]any{"status": "Pending", "approval": approvalType}}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *postgresOrderService) CancelOrder(ctx context.Context, id uuid.UUID) (*SalesOrder, error) {
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, security.ErrUnauthorized
	}
	var result *SalesOrder
	err := s.uow.WithinTx(ctx, func(tx db.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT order_status,fulfillment_status,invoicing_status,payment_status,customer_id,version,
			       subtotal,discount_total,tax_total,total,invoicing_policy
			FROM sales_orders WHERE id=$1 AND tenant_id=$2 AND company_id=$3 FOR UPDATE`, id, auth.TenantID, auth.CompanyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		if !rows.Next() {
			return ErrInvalidOrderTransition
		}
		o := &SalesOrder{ID: id, TenantID: auth.TenantID, CompanyID: auth.CompanyID}
		if err := rows.Scan(&o.OrderStatus, &o.FulfillmentStatus, &o.InvoicingStatus, &o.PaymentStatus, &o.CustomerID, &o.Version,
			&o.Subtotal, &o.DiscountTotal, &o.TaxTotal, &o.Total, &o.InvoicingPolicy); err != nil {
			return err
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		before := o.OrderStatus
		if err := o.Cancel(); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
			UPDATE sales_orders SET order_status='Cancelled',version=version+1,updated_at=now()
			WHERE id=$1 AND tenant_id=$2 AND company_id=$3 AND version=$4`,
			id, auth.TenantID, auth.CompanyID, o.Version-1)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return errors.New("optimistic concurrency conflict")
		}
		if s.audit != nil {
			if err := s.audit.RecordStateTransition(ctx, tx, audit.TransitionEntry{
				TenantID: auth.TenantID, CompanyID: auth.CompanyID, AggregateType: "sales_order", AggregateID: id,
				FromStatus: string(before), ToStatus: string(o.OrderStatus), ActorID: auth.UserID, CorrelationID: auth.CorrelationID,
			}); err != nil {
				return err
			}
		}
		result = cloneOrder(o)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *postgresOrderService) ListOrders(ctx context.Context, status string, page, pageSize int) ([]*SalesOrder, int, error) {
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, 0, security.ErrUnauthorized
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 20
	}
	items := make([]*SalesOrder, 0)
	var total int
	offset := (page - 1) * pageSize
	err := s.uow.WithinTx(ctx, func(tx db.Tx) error {
		args := []any{auth.TenantID, auth.CompanyID}
		where := "tenant_id=$1 AND company_id=$2"
		if status != "" {
			where += " AND order_status=$3"
			args = append(args, status)
		}
		countRows, err := tx.Query(ctx, "SELECT count(*) FROM sales_orders WHERE "+where, args...)
		if err != nil {
			return err
		}
		if countRows.Next() {
			if err := countRows.Scan(&total); err != nil {
				countRows.Close()
				return err
			}
		}
		countRows.Close()
		listArgs := append(append([]any(nil), args...), pageSize, offset)
		rows, err := tx.Query(ctx, `SELECT id,tenant_id,company_id,customer_id,coalesce(order_number,''),coalesce(currency,''),order_status,fulfillment_status,invoicing_status,payment_status,subtotal,discount_total,tax_total,total FROM sales_orders WHERE `+where+` ORDER BY created_at DESC,id LIMIT $`+fmt.Sprint(len(args)+1)+` OFFSET $`+fmt.Sprint(len(args)+2), listArgs...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			o := &SalesOrder{}
			if err := rows.Scan(&o.ID, &o.TenantID, &o.CompanyID, &o.CustomerID, &o.OrderNumber, &o.Currency, &o.OrderStatus, &o.FulfillmentStatus, &o.InvoicingStatus, &o.PaymentStatus, &o.Subtotal, &o.DiscountTotal, &o.TaxTotal, &o.Total); err != nil {
				return err
			}
			items = append(items, o)
		}
		return rows.Err()
	})
	return items, total, err
}

func (s *postgresOrderService) GetOrderSnapshot(ctx context.Context, id uuid.UUID) (*SalesOrder, error) {
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, security.ErrUnauthorized
	}
	var result *SalesOrder
	err := s.uow.WithinTx(ctx, func(tx db.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT order_status,fulfillment_status,invoicing_status,payment_status,invoicing_policy,
			       version,subtotal,discount_total,tax_total,total,customer_id,order_number
			FROM sales_orders WHERE id=$1 AND tenant_id=$2 AND company_id=$3`, id, auth.TenantID, auth.CompanyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		if !rows.Next() {
			return ErrInvalidOrderTransition
		}
		o := &SalesOrder{ID: id, TenantID: auth.TenantID, CompanyID: auth.CompanyID}
		if err := rows.Scan(&o.OrderStatus, &o.FulfillmentStatus, &o.InvoicingStatus, &o.PaymentStatus, &o.InvoicingPolicy,
			&o.Version, &o.Subtotal, &o.DiscountTotal, &o.TaxTotal, &o.Total, &o.CustomerID, &o.OrderNumber); err != nil {
			return err
		}
		rows.Close()
		lineRows, err := tx.Query(ctx, `
			SELECT id,product_id,uom_id,ordered_quantity,delivered_quantity,invoiced_quantity,
			       unit_price,line_discount_pct,tax_rate,tax_code,net_amount
			FROM sales_order_lines WHERE order_id=$1`, id)
		if err != nil {
			return err
		}
		defer lineRows.Close()
		for lineRows.Next() {
			var line OrderLine
			if err := lineRows.Scan(&line.ID, &line.ProductID, &line.UOMID, &line.OrderedQuantity,
				&line.DeliveredQuantity, &line.InvoicedQuantity, &line.UnitPrice,
				&line.LineDiscountPct, &line.TaxRate, &line.TaxCode, &line.NetAmount); err != nil {
				return err
			}
			o.Lines = append(o.Lines, line)
		}
		if err := lineRows.Err(); err != nil {
			return err
		}
		result = cloneOrder(o)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *postgresOrderService) recordCreateAudit(ctx context.Context, tx db.Tx, auth security.AuthContext, o *SalesOrder) error {
	if s.audit == nil {
		return nil
	}
	return s.audit.RecordStateTransition(ctx, tx, audit.TransitionEntry{
		TenantID: o.TenantID, CompanyID: o.CompanyID, AggregateType: "sales_order", AggregateID: o.ID,
		FromStatus: "None", ToStatus: string(o.OrderStatus), ActorID: auth.UserID, CorrelationID: auth.CorrelationID,
	})
}

func (s *postgresOrderService) UpdateFulfillmentStatus(ctx context.Context, id uuid.UUID, status FulfillmentStatus) (*SalesOrder, error) {
	return s.updateDimension(ctx, id, "fulfillment_status", string(status))
}
func (s *postgresOrderService) UpdateInvoicingStatus(ctx context.Context, id uuid.UUID, status InvoicingStatus) (*SalesOrder, error) {
	return s.updateDimension(ctx, id, "invoicing_status", string(status))
}
func (s *postgresOrderService) UpdatePaymentStatus(ctx context.Context, id uuid.UUID, status PaymentStatus) (*SalesOrder, error) {
	return s.updateDimension(ctx, id, "payment_status", string(status))
}

func (s *postgresOrderService) updateDimension(ctx context.Context, id uuid.UUID, column, value string) (*SalesOrder, error) {
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, security.ErrUnauthorized
	}
	var result *SalesOrder
	err := s.uow.WithinTx(ctx, func(tx db.Tx) error {
		query := fmt.Sprintf("UPDATE sales_orders SET %s=$1,version=version+1,updated_at=now() WHERE id=$2 AND tenant_id=$3 AND company_id=$4", column)
		tag, err := tx.Exec(ctx, query, value, id, auth.TenantID, auth.CompanyID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return ErrInvalidOrderTransition
		}
		result = &SalesOrder{ID: id, TenantID: auth.TenantID, CompanyID: auth.CompanyID}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func cloneOrder(o *SalesOrder) *SalesOrder {
	copy := *o
	copy.Lines = append([]OrderLine(nil), o.Lines...)
	copy.Approvals = append([]OrderApproval(nil), o.Approvals...)
	return &copy
}
