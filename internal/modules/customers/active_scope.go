package customers

import (
	"context"

	customerpostgres "github.com/osmai4603-collab/sales_backend/internal/modules/customers/internal/adapters/postgres"
	"github.com/osmai4603-collab/sales_backend/internal/modules/customers/internal/contracts"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
)

type ActiveCustomerScope = contracts.ActiveCustomerScope

func ListActiveScopes(ctx context.Context, uow db.UnitOfWork, after *ActiveCustomerScope, limit int) ([]ActiveCustomerScope, error) {
	return customerpostgres.ListActiveScopes(ctx, uow, after, limit)
}
