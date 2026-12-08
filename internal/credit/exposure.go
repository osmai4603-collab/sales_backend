package credit

import (
	"errors"
	"time"

	modulecredit "github.com/osmai4603-collab/sales_backend/internal/modules/credit"
)

var (
	ErrStaleExposure = errors.New("credit exposure snapshot is stale")
	ErrLateExposure  = errors.New("credit exposure update is late")
)

type ExposureSnapshot struct {
	TenantID          string
	CompanyID         string
	CustomerRef       string
	Currency          string
	OpenARBalance     string
	OverdueAmount     string
	OldestOverdueDays int
	AsOf              time.Time
	SourceSequence    int64
}

func AcceptSnapshot(current *ExposureSnapshot, next ExposureSnapshot, staleThreshold time.Duration, now func() time.Time) (ExposureSnapshot, error) {
	var currentSnapshot *modulecredit.ExposureSnapshot
	if current != nil {
		currentSnapshot = &modulecredit.ExposureSnapshot{AsOf: current.AsOf, SourceSequence: current.SourceSequence}
	}
	nextSnapshot := modulecredit.ExposureSnapshot{AsOf: next.AsOf, SourceSequence: next.SourceSequence}
	accepted, err := modulecredit.AcceptSnapshot(currentSnapshot, nextSnapshot, staleThreshold, now)
	if err != nil {
		if errors.Is(err, modulecredit.ErrLateSnapshot) {
			return ExposureSnapshot{}, ErrLateExposure
		}
		if errors.Is(err, modulecredit.ErrStaleSnapshot) {
			return ExposureSnapshot{}, ErrStaleExposure
		}
		return ExposureSnapshot{}, err
	}
	return nextSnapshotLegacy(next, accepted), nil
}

func nextSnapshotLegacy(original ExposureSnapshot, accepted modulecredit.ExposureSnapshot) ExposureSnapshot {
	original.AsOf = accepted.AsOf
	original.SourceSequence = accepted.SourceSequence
	return original
}
