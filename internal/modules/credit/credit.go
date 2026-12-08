package credit

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	creditapplication "github.com/osmai4603-collab/sales_backend/internal/modules/credit/internal/application"
	"github.com/osmai4603-collab/sales_backend/internal/modules/credit/internal/domain"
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

type postgresExposureSnapshotSyncer struct {
	pool *pgxpool.Pool
}

func NewExposureSnapshotSyncer(pool *pgxpool.Pool) ExposureSnapshotSyncer {
	return &postgresExposureSnapshotSyncer{pool: pool}
}

func (s *postgresExposureSnapshotSyncer) Sync(ctx context.Context, snapshot ExposureSnapshotInput) error {
	if snapshot.TenantID == uuid.Nil || snapshot.CompanyID == uuid.Nil {
		return fmt.Errorf("exposure snapshot scope is incomplete")
	}
	if snapshot.CustomerRef == "" || snapshot.Currency == "" {
		return fmt.Errorf("exposure snapshot customer and currency are required")
	}
	if snapshot.OldestOverdueDays < 0 || snapshot.SourceSequence <= 0 ||
		snapshot.AsOf.IsZero() || snapshot.OpenARBalance.IsNegative() || snapshot.OverdueAmount.IsNegative() {
		return fmt.Errorf("exposure snapshot contains invalid values")
	}
	result, err := s.pool.Exec(ctx, `
		INSERT INTO credit_exposure_snapshots
		    (tenant_id,company_id,customer_ref,currency,open_ar_balance,overdue_amount,oldest_overdue_days,
		     as_of,source_sequence,synced_at,expires_at)
		VALUES ($1,$2,$3,$4,$5::numeric,$6::numeric,$7,$8,$9,NOW(),$8+INTERVAL '15 minutes')
		ON CONFLICT (tenant_id,company_id,customer_ref,currency)
		DO UPDATE SET open_ar_balance=EXCLUDED.open_ar_balance,overdue_amount=EXCLUDED.overdue_amount,
		              oldest_overdue_days=EXCLUDED.oldest_overdue_days,as_of=EXCLUDED.as_of,
		              source_sequence=EXCLUDED.source_sequence,synced_at=NOW(),expires_at=EXCLUDED.expires_at
		WHERE EXCLUDED.as_of > credit_exposure_snapshots.as_of
		  AND EXCLUDED.source_sequence > credit_exposure_snapshots.source_sequence`,
		snapshot.TenantID, snapshot.CompanyID, snapshot.CustomerRef, snapshot.Currency,
		snapshot.OpenARBalance.String(), snapshot.OverdueAmount.String(), snapshot.OldestOverdueDays,
		snapshot.AsOf, snapshot.SourceSequence)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrLateSnapshot
	}
	return nil
}
