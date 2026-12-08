package domain

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func TestCreditPolicyDecisions(t *testing.T) {
	now := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	limit := CreditLimit{Amount: decimal.NewFromInt(100), Currency: "USD", GraceDays: 7}

	prepaid, err := (CreditPolicy{}).Evaluate(limit, nil, decimal.NewFromInt(500), decimal.Zero, true, now)
	if err != nil || prepaid.Decision != CreditApproved {
		t.Fatalf("prepaid: %#v %v", prepaid, err)
	}
	stale, err := (CreditPolicy{}).Evaluate(limit, &ExposureSnapshot{ExpiresAt: now.Add(-time.Hour)}, decimal.NewFromInt(10), decimal.Zero, false, now)
	if err != nil || stale.Decision != CreditRequiresManagerApproval || stale.Reason != "ExposureSnapshotStale" {
		t.Fatalf("stale: %#v %v", stale, err)
	}
	overdue := &ExposureSnapshot{OverdueAmount: decimal.NewFromInt(1), OldestOverdueDays: 8, ExpiresAt: now.Add(time.Hour)}
	blocked, err := (CreditPolicy{}).Evaluate(limit, overdue, decimal.Zero, decimal.Zero, false, now)
	if err != nil || blocked.Decision != CreditBlocked {
		t.Fatalf("overdue: %#v %v", blocked, err)
	}
	exceeded := &ExposureSnapshot{OpenARBalance: decimal.NewFromInt(90), ExpiresAt: now.Add(time.Hour)}
	approval, err := (CreditPolicy{}).Evaluate(limit, exceeded, decimal.NewFromInt(20), decimal.Zero, false, now)
	if err != nil || approval.Decision != CreditRequiresManagerApproval {
		t.Fatalf("limit: %#v %v", approval, err)
	}
}

func TestCreditPolicyRejectsNegativeAndLateInputs(t *testing.T) {
	now := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	limit := CreditLimit{Amount: decimal.NewFromInt(100), Currency: "USD", GraceDays: 7}
	if _, err := (CreditPolicy{}).Evaluate(limit, nil, decimal.NewFromInt(-1), decimal.Zero, true, now); err != ErrNegativeCreditLimit {
		t.Fatalf("negative order total error = %v", err)
	}
	if _, err := (CreditPolicy{}).Evaluate(CreditLimit{Amount: decimal.NewFromInt(-1)}, nil, decimal.Zero, decimal.Zero, false, now); err != ErrNegativeCreditLimit {
		t.Fatalf("negative credit limit error = %v", err)
	}
}
