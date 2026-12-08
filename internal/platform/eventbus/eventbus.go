package eventbus

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
)

type Event struct {
	Type    string
	Payload any
}

type EventBus interface {
	PublishWithinTx(ctx context.Context, tx db.Tx, events ...Event) error
}

type OutboxEventBus struct{}

func New() *OutboxEventBus {
	return &OutboxEventBus{}
}

func (b *OutboxEventBus) PublishWithinTx(ctx context.Context, tx db.Tx, events ...Event) error {
	for _, event := range events {
		payload, err := json.Marshal(event.Payload)
		if err != nil {
			return fmt.Errorf("marshal event %q: %w", event.Type, err)
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO integration_outbox (event_type, payload) VALUES ($1, $2)`,
			event.Type, payload,
		); err != nil {
			return fmt.Errorf("insert integration outbox event %q: %w", event.Type, err)
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO sales_report_projections (event_type, payload) VALUES ($1, $2)`,
			event.Type, payload,
		); err != nil {
			return fmt.Errorf("insert sales report projection event %q: %w", event.Type, err)
		}
	}
	return nil
}
