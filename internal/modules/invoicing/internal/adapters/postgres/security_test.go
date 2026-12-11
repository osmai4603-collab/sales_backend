package postgres

import (
	"testing"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
)

func TestInvoicingWritesRequireAuthorization(t *testing.T) {
	ctx := security.WithContext(t.Context(), security.AuthContext{
		UserID: uuid.New(), TenantID: uuid.New(), CompanyID: uuid.New(),
		Roles: []string{"Sales Auditor"},
	})
	service := NewService(nil, nil, nil, nil, nil, security.NewAuthorizer())

	tests := []struct {
		name string
		run  func() error
	}{
		{name: "create invoice", run: func() error {
			_, err := service.CreateInvoice(ctx, nil, "", nil, nil, nil)
			return err
		}},
		{name: "approve invoice", run: func() error {
			_, err := service.ApproveAndPostInvoice(ctx, uuid.New(), uuid.New())
			return err
		}},
		{name: "issue credit note", run: func() error {
			_, err := service.IssueCreditNote(ctx, nil, nil)
			return err
		}},
		{name: "issue debit note", run: func() error {
			_, err := service.IssueDebitNote(ctx, nil)
			return err
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.run(); err != security.ErrForbidden {
				t.Fatalf("got error %v, want %v", err, security.ErrForbidden)
			}
		})
	}
}
