package domain

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"testing"
)

func TestOrderConfirmationAndCancellation(t *testing.T) {
	line := OrderLine{ID: uuid.New(), OrderedQuantity: decimal.NewFromInt(10), UnitPrice: decimal.NewFromInt(5)}
	o, err := NewSalesOrder(uuid.New(), uuid.New(), uuid.New(), uuid.New(), "O-1", "USD", Ordered, []OrderLine{line})
	if err != nil {
		t.Fatal(err)
	}
	if err = o.Confirm(); err != nil {
		t.Fatal(err)
	}
	if o.OrderStatus != Confirmed || !o.SnapshotLocked {
		t.Fatal("order was not confirmed and snapshotted")
	}
	o.FulfillmentStatus = PartialFulfillment
	if err = o.Cancel(); err != ErrOrderAlreadyInExecution {
		t.Fatalf("expected execution guard, got %v", err)
	}
}

func TestOrderRequiresAtLeastOneValidLine(t *testing.T) {
	if _, err := NewSalesOrder(uuid.New(), uuid.New(), uuid.New(), uuid.New(), "O-empty", "USD", Ordered, nil); err != ErrEmptyOrInvalidOrder {
		t.Fatalf("expected empty order to be rejected, got %v", err)
	}
	if _, err := NewSalesOrder(uuid.New(), uuid.New(), uuid.New(), uuid.New(), "O-zero", "USD", Ordered,
		[]OrderLine{{ID: uuid.New(), OrderedQuantity: decimal.Zero}}); err != ErrEmptyOrInvalidOrder {
		t.Fatalf("expected zero-quantity order line to be rejected, got %v", err)
	}
}

func TestOrderApprovalSoD(t *testing.T) {
	o := &SalesOrder{OrderStatus: Pending, Approvals: []OrderApproval{{ApprovalType: "DISCOUNT", Status: "Pending", RequestedBy: uuid.New()}}}
	requester := o.Approvals[0].RequestedBy
	if err := o.Approve("DISCOUNT", requester, requester); err != ErrSegregationOfDuties {
		t.Fatalf("expected SoD conflict, got %v", err)
	}
}

func TestPendingOrderRequiresAllApprovalsBeforeConfirmation(t *testing.T) {
	order, err := NewSalesOrder(uuid.New(), uuid.New(), uuid.New(), uuid.New(), "O-2", "USD", Ordered,
		[]OrderLine{{ID: uuid.New(), OrderedQuantity: decimal.NewFromInt(1)}})
	if err != nil {
		t.Fatal(err)
	}
	if err := order.RequestApproval("DISCOUNT", uuid.New()); err != nil {
		t.Fatal(err)
	}
	if err := order.Confirm(); err != ErrInvalidApproval {
		t.Fatalf("expected unapproved pending order to be rejected, got %v", err)
	}
	if err := order.Approve("DISCOUNT", order.Approvals[0].RequestedBy, uuid.New()); err != nil {
		t.Fatal(err)
	}
	if err := order.Confirm(); err != nil {
		t.Fatalf("expected fully approved order to confirm, got %v", err)
	}
}

func TestOrderClosesOnlyAfterAllCommercialDimensionsComplete(t *testing.T) {
	order := &SalesOrder{
		OrderStatus: Pending, FulfillmentStatus: FulfillmentCompleted,
		InvoicingStatus: FullyInvoiced, PaymentStatus: Unpaid,
	}
	if err := order.Close(); err != ErrOrderCannotBeClosed {
		t.Fatalf("expected unpaid order to remain open, got %v", err)
	}
	order.PaymentStatus = Paid
	if err := order.Close(); err != nil {
		t.Fatalf("expected completed order to close, got %v", err)
	}
	if order.OrderStatus != Closed {
		t.Fatalf("expected Closed status, got %q", order.OrderStatus)
	}
}
