package orders

import (
	"github.com/osmai4603-collab/sales_backend/internal/modules/orders/internal/adapters/postgres"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
)

func RegisterEventListeners(registrar eventbus.HandlerRegistrar) error {
	return postgres.RegisterEventListeners(registrar)
}
