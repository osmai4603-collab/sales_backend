package credit

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func TestExposureSnapshotSyncerRejectsInvalidScopeAndAmounts(t *testing.T) {
	syncer := NewExposureSnapshotSyncer(nil)
	cases := []ExposureSnapshotInput{
		{},
		{
			TenantID: uuid.New(), CompanyID: uuid.New(), CustomerRef: "customer",
			Currency: "USD", OpenARBalance: decimal.NewFromInt(-1), OverdueAmount: decimal.Zero,
			AsOf: time.Now(), SourceSequence: 1,
		},
		{
			TenantID: uuid.New(), CompanyID: uuid.New(), CustomerRef: "customer",
			Currency: "USD", OpenARBalance: decimal.Zero, OverdueAmount: decimal.Zero,
			AsOf: time.Now(), SourceSequence: 0,
		},
	}
	for _, snapshot := range cases {
		if err := syncer.Sync(context.Background(), snapshot); err == nil {
			t.Fatalf("invalid exposure snapshot was accepted: %+v", snapshot)
		}
	}
}
