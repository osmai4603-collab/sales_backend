package application

import (
	"time"

	"github.com/osmai4603-collab/sales_backend/internal/modules/credit/internal/domain"
)

type ExposureRepository interface {
	Save(*domain.ExposureSnapshot) error
	Get() (*domain.ExposureSnapshot, error)
}

func AcceptSnapshot(current *domain.ExposureSnapshot, next domain.ExposureSnapshot, staleThreshold time.Duration, now func() time.Time) (domain.ExposureSnapshot, error) {
	return domain.AcceptSnapshot(current, next, staleThreshold, now)
}
