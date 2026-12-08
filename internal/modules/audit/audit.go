package audit

import (
	"context"

	"github.com/osmai4603-collab/sales_backend/internal/modules/audit/internal/postgres"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
)

type AuditEntry = postgres.AuditEntry
type TransitionEntry = postgres.TransitionEntry
type AuditFilter = postgres.AuditFilter

var ErrAuditAccessDenied = postgres.ErrAuditAccessDenied

type AuditRecorder interface {
	Record(ctx context.Context, tx db.Tx, entry AuditEntry) error
	RecordStateTransition(ctx context.Context, tx db.Tx, entry TransitionEntry) error
	QueryAuditTrail(ctx context.Context, filter AuditFilter) ([]AuditEntry, error)
}

func NewPostgresRecorder(uow db.UnitOfWork) AuditRecorder {
	return postgres.NewRecorder(uow)
}

func RedactSensitiveFields(payload any) any {
	return postgres.RedactSensitiveFields(payload)
}
