package contracts

import "github.com/google/uuid"

type ActiveCustomerScope struct {
	TenantID    uuid.UUID
	CompanyID   uuid.UUID
	CustomerRef string
}
