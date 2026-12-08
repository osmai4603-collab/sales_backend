package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/credit/internal/contracts"
	"github.com/osmai4603-collab/sales_backend/internal/modules/credit/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/shopspring/decimal"
)

type creditReader struct{}

func NewCreditReader() contracts.CreditReader { return creditReader{} }

func (creditReader) GetCustomerCreditState(ctx context.Context, tx db.Tx, tenantID, companyID, customerID uuid.UUID, customerRef, currency string) (contracts.CustomerCreditState, error) {
	state := contracts.CustomerCreditState{CreditLimit: decimal.Zero, Pending: decimal.Zero}
	rows, err := tx.Query(ctx, `SELECT credit_limit,grace_days FROM credit_limits WHERE tenant_id=$1 AND company_id=$2 AND customer_id=$3 AND currency=$4`,
		tenantID, companyID, customerID, currency)
	if err != nil {
		return state, err
	}
	if rows.Next() {
		if err := rows.Scan(&state.CreditLimit, &state.GraceDays); err != nil {
			rows.Close()
			return state, err
		}
		state.HasLimit = true
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return state, err
	}
	rows.Close()

	snapshotRows, err := tx.Query(ctx, `
		SELECT open_ar_balance,overdue_amount,oldest_overdue_days,as_of,expires_at,source_sequence
		FROM credit_exposure_snapshots WHERE tenant_id=$1 AND company_id=$2 AND customer_ref=$3 AND currency=$4`,
		tenantID, companyID, customerRef, currency)
	if err != nil {
		return state, err
	}
	defer snapshotRows.Close()
	if snapshotRows.Next() {
		snapshot := &domain.ExposureSnapshot{}
		if err := snapshotRows.Scan(&snapshot.OpenARBalance, &snapshot.OverdueAmount, &snapshot.OldestOverdueDays,
			&snapshot.AsOf, &snapshot.ExpiresAt, &snapshot.SourceSequence); err != nil {
			return state, err
		}
		state.Snapshot = snapshot
	}
	if err := snapshotRows.Err(); err != nil {
		return state, err
	}
	return state, nil
}
