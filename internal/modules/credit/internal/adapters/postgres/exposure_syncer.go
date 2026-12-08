package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/credit/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/shopspring/decimal"
)

func ValidateExposureSnapshot(tenantID, companyID uuid.UUID, customerRef, currency string,
	oldestOverdueDays int, sourceSequence int64, asOf time.Time,
	openAR, overdue decimal.Decimal) error {
	if tenantID == uuid.Nil || companyID == uuid.Nil {
		return fmt.Errorf("exposure snapshot scope is incomplete")
	}
	if customerRef == "" || currency == "" {
		return fmt.Errorf("exposure snapshot customer and currency are required")
	}
	if oldestOverdueDays < 0 || sourceSequence <= 0 || asOf.IsZero() ||
		openAR.IsNegative() || overdue.IsNegative() {
		return fmt.Errorf("exposure snapshot contains invalid values")
	}
	return nil
}

func SyncExposureSnapshot(ctx context.Context, uow db.UnitOfWork, tenantID, companyID uuid.UUID,
	customerRef, currency string, openAR, overdue decimal.Decimal, oldestOverdueDays int,
	asOf time.Time, sourceSequence int64) error {
	if err := ValidateExposureSnapshot(tenantID, companyID, customerRef, currency,
		oldestOverdueDays, sourceSequence, asOf, openAR, overdue); err != nil {
		return err
	}
	var late bool
	err := uow.WithinTx(ctx, func(tx db.Tx) error {
		result, err := tx.Exec(ctx, `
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
			tenantID, companyID, customerRef, currency, openAR.String(), overdue.String(),
			oldestOverdueDays, asOf, sourceSequence)
		if err == nil && result.RowsAffected() == 0 {
			late = true
		}
		return err
	})
	if err != nil {
		return err
	}
	if late {
		return domain.ErrLateSnapshot
	}
	return nil
}
