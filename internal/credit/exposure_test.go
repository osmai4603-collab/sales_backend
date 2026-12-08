package credit

import (
	"errors"
	"testing"
	"time"
)

func TestAcceptSnapshotRejectsLateUpdate(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	current := &ExposureSnapshot{AsOf: now.Add(-time.Minute), SourceSequence: 10}
	_, err := AcceptSnapshot(current, ExposureSnapshot{AsOf: now.Add(-time.Minute), SourceSequence: 9}, 15*time.Minute, func() time.Time { return now })
	if !errors.Is(err, ErrLateExposure) {
		t.Fatalf("error = %v, want ErrLateExposure", err)
	}
}

func TestAcceptSnapshotRejectsStaleUpdate(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	_, err := AcceptSnapshot(nil, ExposureSnapshot{AsOf: now.Add(-16 * time.Minute), SourceSequence: 1}, 15*time.Minute, func() time.Time { return now })
	if !errors.Is(err, ErrStaleExposure) {
		t.Fatalf("error = %v, want ErrStaleExposure", err)
	}
}

func TestAcceptSnapshotAcceptsFreshUpdate(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	next := ExposureSnapshot{AsOf: now.Add(-time.Minute), SourceSequence: 11}
	got, err := AcceptSnapshot(nil, next, 15*time.Minute, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	if got.SourceSequence != 11 {
		t.Fatalf("source sequence = %d, want 11", got.SourceSequence)
	}
}
