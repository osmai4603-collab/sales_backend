package credit

import (
	"errors"
	"time"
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
	if staleThreshold <= 0 {
		return ExposureSnapshot{}, errors.New("stale threshold must be positive")
	}
	if current != nil {
		if !next.AsOf.After(current.AsOf) || next.SourceSequence <= current.SourceSequence {
			return ExposureSnapshot{}, ErrLateExposure
		}
	}
	if now().Sub(next.AsOf) > staleThreshold {
		return ExposureSnapshot{}, ErrStaleExposure
	}
	return next, nil
}
