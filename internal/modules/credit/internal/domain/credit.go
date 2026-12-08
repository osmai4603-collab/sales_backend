package domain

import (
	"errors"
	"time"

	"github.com/shopspring/decimal"
)

var (
	ErrNegativeCreditLimit = errors.New("credit limit cannot be negative")
	ErrLateSnapshot        = errors.New("credit exposure update is late")
)

type CreditDecision string

const (
	CreditApproved                CreditDecision = "Approved"
	CreditRequiresManagerApproval CreditDecision = "RequiresManagerApproval"
	CreditBlocked                 CreditDecision = "Blocked"
)

type CreditLimit struct {
	Amount    decimal.Decimal
	Currency  string
	GraceDays int
}

type ExposureSnapshot struct {
	OpenARBalance     decimal.Decimal
	OverdueAmount     decimal.Decimal
	OldestOverdueDays int
	AsOf              time.Time
	ExpiresAt         time.Time
	SourceSequence    int64
}

type CreditEvaluation struct {
	Decision  CreditDecision
	Reason    string
	Available decimal.Decimal
}

type CreditPolicy struct{}

func (CreditPolicy) Evaluate(limit CreditLimit, snapshot *ExposureSnapshot, newOrderTotal decimal.Decimal, pendingExposure decimal.Decimal, isPrepaid bool, now time.Time) (CreditEvaluation, error) {
	if limit.Amount.IsNegative() || newOrderTotal.IsNegative() || pendingExposure.IsNegative() {
		return CreditEvaluation{}, ErrNegativeCreditLimit
	}
	if isPrepaid {
		return CreditEvaluation{Decision: CreditApproved, Available: limit.Amount, Reason: ""}, nil
	}
	if snapshot == nil || now.After(snapshot.ExpiresAt) {
		return CreditEvaluation{Decision: CreditRequiresManagerApproval, Reason: "ExposureSnapshotStale", Available: limit.Amount}, nil
	}

	if snapshot.OverdueAmount.GreaterThan(decimal.Zero) &&
		snapshot.OldestOverdueDays > limit.GraceDays {
		return CreditEvaluation{Decision: CreditBlocked, Reason: "OverdueBeyondGrace", Available: limit.Amount}, nil
	}

	exposure := snapshot.OpenARBalance.Add(pendingExposure).Add(newOrderTotal)
	if exposure.GreaterThan(limit.Amount) {
		available := limit.Amount.Sub(exposure)
		if available.IsNegative() {
			available = decimal.Zero
		}
		return CreditEvaluation{
			Decision:  CreditRequiresManagerApproval,
			Reason:    "CreditLimitExceeded",
			Available: available,
		}, nil
	}
	return CreditEvaluation{Decision: CreditApproved, Reason: "", Available: limit.Amount.Sub(exposure)}, nil
}
