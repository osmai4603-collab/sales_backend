package credit

import (
	"context"
	"time"

	"github.com/osmai4603-collab/sales_backend/internal/modules/credit/internal/domain"
	"github.com/shopspring/decimal"
)

type CreditDecision = domain.CreditDecision
type CreditLimit = domain.CreditLimit
type ExposureSnapshot = domain.ExposureSnapshot
type CreditEvaluation = domain.CreditEvaluation

const (
	Approved                = domain.CreditApproved
	RequiresManagerApproval = domain.CreditRequiresManagerApproval
	Blocked                 = domain.CreditBlocked
)

var (
	ErrNegativeCreditLimit = domain.ErrNegativeCreditLimit
	ErrLateSnapshot        = domain.ErrLateSnapshot
)

type CreditEvaluator interface {
	EvaluateOrderCredit(limit CreditLimit, snapshot *ExposureSnapshot, newOrderTotal decimal.Decimal, pendingExposure decimal.Decimal, isPrepaid bool, now time.Time) (CreditEvaluation, error)
	SetCreditLimit(ctx context.Context, limit CreditLimit) error
	SyncExposureSnapshot(ctx context.Context, snapshot ExposureSnapshot) error
}

type evaluator struct{ policy domain.CreditPolicy }

func NewCreditEvaluator() CreditEvaluator { return evaluator{policy: domain.CreditPolicy{}} }

func (e evaluator) EvaluateOrderCredit(limit CreditLimit, snapshot *ExposureSnapshot, newOrderTotal decimal.Decimal, pendingExposure decimal.Decimal, isPrepaid bool, now time.Time) (CreditEvaluation, error) {
	return e.policy.Evaluate(limit, snapshot, newOrderTotal, pendingExposure, isPrepaid, now)
}

func (evaluator) SetCreditLimit(context.Context, CreditLimit) error            { return nil }
func (evaluator) SyncExposureSnapshot(context.Context, ExposureSnapshot) error { return nil }

type CreditPolicy = domain.CreditPolicy
