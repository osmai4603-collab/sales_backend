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

func TestOrderApprovalSoD(t *testing.T) {
	o := &SalesOrder{OrderStatus: Pending, Approvals: []OrderApproval{{ApprovalType: "DISCOUNT", Status: "Pending", RequestedBy: uuid.New()}}}
	requester := o.Approvals[0].RequestedBy
	if err := o.Approve("DISCOUNT", requester, requester); err != ErrSegregationOfDuties {
		t.Fatalf("expected SoD conflict, got %v", err)
	}
}
