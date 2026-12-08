package domain

import (
	"errors"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

var (
	ErrEmptyOrInvalidOrder     = errors.New("order must contain positive lines and non-negative prices")
	ErrSegregationOfDuties     = errors.New("approver conflicts with the order creator")
	ErrInvalidApproval         = errors.New("approval is invalid")
	ErrOrderAlreadyInExecution = errors.New("order cannot be cancelled after execution starts")
	ErrInvalidOrderTransition  = errors.New("invalid order state transition")
	ErrOrderNotConfirmed       = errors.New("order is not confirmed")
	ErrOrderCannotBeClosed     = errors.New("order cannot be closed before fulfillment, invoicing and payment are complete")
	ErrCreditBlocked           = errors.New("customer credit is blocked")
)

type OrderStatus string

const (
	Draft     OrderStatus = "Draft"
	Pending   OrderStatus = "Pending"
	Confirmed OrderStatus = "Confirmed"
	Closed    OrderStatus = "Closed"
	Cancelled OrderStatus = "Cancelled"
)

type FulfillmentStatus string

const (
	NotStarted           FulfillmentStatus = "Not Started"
	PartialFulfillment   FulfillmentStatus = "Partial"
	FulfillmentCompleted FulfillmentStatus = "Completed"
)

type InvoicingStatus string

const (
	NotInvoiced      InvoicingStatus = "Not Invoiced"
	PartialInvoicing InvoicingStatus = "Partial"
	FullyInvoiced    InvoicingStatus = "Fully Invoiced"
)

type PaymentStatus string

const (
	Unpaid         PaymentStatus = "Unpaid"
	PartialPayment PaymentStatus = "Partial"
	Paid           PaymentStatus = "Paid"
)

type InvoicingPolicy string

const (
	Ordered   InvoicingPolicy = "ORDERED"
	Delivered InvoicingPolicy = "DELIVERED"
)

type OrderLine struct {
	ID                uuid.UUID       `json:"id"`
	ProductID         uuid.UUID       `json:"product_id"`
	ItemRef           string          `json:"-"`
	ProductName       string          `json:"-"`
	UOMCode           string          `json:"-"`
	UOMID             uuid.UUID       `json:"uom_id"`
	OrderedQuantity   decimal.Decimal `json:"ordered_quantity"`
	DeliveredQuantity decimal.Decimal `json:"delivered_quantity"`
	InvoicedQuantity  decimal.Decimal `json:"invoiced_quantity"`
	UnitPrice         decimal.Decimal `json:"unit_price"`
	LineDiscountPct   decimal.Decimal `json:"line_discount_pct"`
	TaxRate           decimal.Decimal `json:"tax_rate"`
	TaxCode           string          `json:"tax_code"`
	NetAmount         decimal.Decimal `json:"net_amount"`
}

type OrderApproval struct {
	ID           uuid.UUID `json:"id"`
	ApprovalType string    `json:"approval_type"`
	Status       string    `json:"status"`
	RequestedBy  uuid.UUID `json:"requested_by"`
	DecidedBy    uuid.UUID `json:"decided_by"`
}

type SalesOrder struct {
	ID                uuid.UUID         `json:"id"`
	TenantID          uuid.UUID         `json:"tenant_id"`
	CompanyID         uuid.UUID         `json:"company_id"`
	CustomerID        uuid.UUID         `json:"customer_id"`
	CustomerRef       string            `json:"-"`
	OrderNumber       string            `json:"order_number"`
	Currency          string            `json:"currency"`
	OrderStatus       OrderStatus       `json:"order_status"`
	FulfillmentStatus FulfillmentStatus `json:"fulfillment_status"`
	InvoicingStatus   InvoicingStatus   `json:"invoicing_status"`
	PaymentStatus     PaymentStatus     `json:"payment_status"`
	InvoicingPolicy   InvoicingPolicy   `json:"invoicing_policy"`
	Version           int               `json:"version"`
	Subtotal          decimal.Decimal   `json:"subtotal"`
	DiscountTotal     decimal.Decimal   `json:"discount_total"`
	TaxTotal          decimal.Decimal   `json:"tax_total"`
	Total             decimal.Decimal   `json:"total"`
	Lines             []OrderLine       `json:"lines"`
	Approvals         []OrderApproval   `json:"approvals"`
	SnapshotLocked    bool              `json:"snapshot_locked"`
}

func NewSalesOrder(id, tenant, company, customer uuid.UUID, number, currency string, policy InvoicingPolicy, lines []OrderLine) (*SalesOrder, error) {
	if len(lines) == 0 || (policy != Ordered && policy != Delivered) || len(currency) != 3 {
		return nil, ErrEmptyOrInvalidOrder
	}
	for _, line := range lines {
		if line.OrderedQuantity.LessThanOrEqual(decimal.Zero) || line.UnitPrice.LessThan(decimal.Zero) {
			return nil, ErrEmptyOrInvalidOrder
		}
		if line.DeliveredQuantity.LessThan(decimal.Zero) || line.InvoicedQuantity.LessThan(decimal.Zero) {
			return nil, ErrEmptyOrInvalidOrder
		}
		if line.LineDiscountPct.IsNegative() || line.LineDiscountPct.GreaterThan(decimal.NewFromInt(100)) || line.TaxRate.IsNegative() {
			return nil, ErrEmptyOrInvalidOrder
		}
	}
	return &SalesOrder{ID: id, TenantID: tenant, CompanyID: company, CustomerID: customer, OrderNumber: number, Currency: currency,
		OrderStatus: Draft, FulfillmentStatus: NotStarted, InvoicingStatus: NotInvoiced,
		PaymentStatus: Unpaid, InvoicingPolicy: policy, Version: 1, Lines: append([]OrderLine(nil), lines...)}, nil
}

func (o *SalesOrder) RequestApproval(approvalType string, requester uuid.UUID) error {
	if o.OrderStatus != Draft && o.OrderStatus != Pending {
		return ErrInvalidOrderTransition
	}
	o.OrderStatus = Pending
	o.Approvals = append(o.Approvals, OrderApproval{ID: uuid.New(), ApprovalType: approvalType, Status: "Pending", RequestedBy: requester})
	return nil
}

func (o *SalesOrder) Approve(approvalType string, requester, approver uuid.UUID) error {
	if requester != uuid.Nil && requester == approver {
		return ErrSegregationOfDuties
	}
	for i := range o.Approvals {
		a := &o.Approvals[i]
		if a.ApprovalType == approvalType && a.Status == "Pending" {
			a.DecidedBy = approver
			a.Status = "Approved"
			return nil
		}
	}
	return ErrInvalidApproval
}

func (o *SalesOrder) Confirm() error {
	if o.OrderStatus != Draft && o.OrderStatus != Pending {
		return ErrInvalidOrderTransition
	}
	if len(o.Lines) == 0 {
		return ErrEmptyOrInvalidOrder
	}
	for _, line := range o.Lines {
		if line.OrderedQuantity.LessThanOrEqual(decimal.Zero) || line.UnitPrice.LessThan(decimal.Zero) {
			return ErrEmptyOrInvalidOrder
		}
	}
	if o.OrderStatus == Pending {
		for _, approval := range o.Approvals {
			if approval.Status != "Approved" {
				return ErrInvalidApproval
			}
		}
	}
	o.SnapshotLocked = true
	o.OrderStatus = Confirmed
	o.Version++
	return nil
}

func (o *SalesOrder) Cancel() error {
	if o.FulfillmentStatus != NotStarted || o.InvoicingStatus != NotInvoiced || o.PaymentStatus != Unpaid {
		return ErrOrderAlreadyInExecution
	}
	if o.OrderStatus == Closed || o.OrderStatus == Cancelled {
		return ErrInvalidOrderTransition
	}
	o.OrderStatus = Cancelled
	o.Version++
	return nil
}

func (o *SalesOrder) RecordDelivery(partial bool) {
	if o.FulfillmentStatus == FulfillmentCompleted {
		return
	}
	o.FulfillmentStatus = PartialFulfillment
	if partial {
		o.Version++
		return
	}
	o.FulfillmentStatus = FulfillmentCompleted
	o.Version++
}

func (o *SalesOrder) RecordInvoiceStatus(status InvoicingStatus) {
	o.InvoicingStatus = status
	o.Version++
}

func (o *SalesOrder) RecordPaymentStatus(status PaymentStatus) {
	o.PaymentStatus = status
	o.Version++
}

func (o *SalesOrder) Close() error {
	if o.FulfillmentStatus != FulfillmentCompleted || o.InvoicingStatus != FullyInvoiced || o.PaymentStatus != Paid {
		return ErrOrderCannotBeClosed
	}
	o.OrderStatus = Closed
	o.Version++
	return nil
}
