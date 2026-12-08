package credit

import (
	"context"
	"time"

	"github.com/google/uuid"
	creditpostgres "github.com/osmai4603-collab/sales_backend/internal/modules/credit/internal/adapters/postgres"
	creditapplication "github.com/osmai4603-collab/sales_backend/internal/modules/credit/internal/application"
	creditcontracts "github.com/osmai4603-collab/sales_backend/internal/modules/credit/internal/contracts"
	"github.com/osmai4603-collab/sales_backend/internal/modules/credit/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/shopspring/decimal"
)

type CreditDecision = domain.CreditDecision
type CreditLimit = domain.CreditLimit
type ExposureSnapshot = domain.ExposureSnapshot
type CreditEvaluation = domain.CreditEvaluation

type ExposureSnapshotInput struct {
	TenantID          uuid.UUID
	CompanyID         uuid.UUID
	CustomerRef       string
	Currency          string
	OpenARBalance     decimal.Decimal
	OverdueAmount     decimal.Decimal
	OldestOverdueDays int
	AsOf              time.Time
	SourceSequence    int64
}

type ExposureSnapshotSyncer interface {
	Sync(ctx context.Context, snapshot ExposureSnapshotInput) error
}

const (
	Approved                = domain.CreditApproved
	RequiresManagerApproval = domain.CreditRequiresManagerApproval
	Blocked                 = domain.CreditBlocked
)

var (
	ErrNegativeCreditLimit = domain.ErrNegativeCreditLimit
	ErrLateSnapshot        = domain.ErrLateSnapshot
	ErrStaleSnapshot       = domain.ErrStaleSnapshot
)

func AcceptSnapshot(current *ExposureSnapshot, next ExposureSnapshot, staleThreshold time.Duration, now func() time.Time) (ExposureSnapshot, error) {
	return creditapplication.AcceptSnapshot(current, next, staleThreshold, now)
}

type CreditEvaluator interface {
	EvaluateOrderCredit(limit CreditLimit, snapshot *ExposureSnapshot, newOrderTotal decimal.Decimal, pendingExposure decimal.Decimal, isPrepaid bool, now time.Time) (CreditEvaluation, error)
}

type CustomerCreditState = creditcontracts.CustomerCreditState
type CreditReader = creditcontracts.CreditReader

func NewPostgresCreditReader() CreditReader { return creditpostgres.NewCreditReader() }

type evaluator struct{ policy domain.CreditPolicy }

func NewCreditEvaluator() CreditEvaluator { return evaluator{policy: domain.CreditPolicy{}} }

func (e evaluator) EvaluateOrderCredit(limit CreditLimit, snapshot *ExposureSnapshot, newOrderTotal decimal.Decimal, pendingExposure decimal.Decimal, isPrepaid bool, now time.Time) (CreditEvaluation, error) {
	return e.policy.Evaluate(limit, snapshot, newOrderTotal, pendingExposure, isPrepaid, now)
}

type CreditPolicy = domain.CreditPolicy

type postgresExposureSnapshotSyncer struct {
	uow db.UnitOfWork
}

func NewPostgresExposureSnapshotSyncer(uow db.UnitOfWork) ExposureSnapshotSyncer {
	return &postgresExposureSnapshotSyncer{uow: uow}
}

func NewExposureSnapshotSyncer(uow db.UnitOfWork) ExposureSnapshotSyncer {
	return NewPostgresExposureSnapshotSyncer(uow)
}

func (s *postgresExposureSnapshotSyncer) Sync(ctx context.Context, snapshot ExposureSnapshotInput) error {
	if s.uow == nil {
		return creditpostgres.ValidateExposureSnapshot(snapshot.TenantID, snapshot.CompanyID, snapshot.CustomerRef,
			snapshot.Currency, snapshot.OldestOverdueDays, snapshot.SourceSequence, snapshot.AsOf,
			snapshot.OpenARBalance, snapshot.OverdueAmount)
	}
	return creditpostgres.SyncExposureSnapshot(ctx, s.uow, snapshot.TenantID, snapshot.CompanyID,
		snapshot.CustomerRef, snapshot.Currency, snapshot.OpenARBalance, snapshot.OverdueAmount,
		snapshot.OldestOverdueDays, snapshot.AsOf, snapshot.SourceSequence)
}
