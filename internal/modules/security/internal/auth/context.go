package auth

import (
	"context"

	"github.com/google/uuid"
)

type Context struct {
	UserID        uuid.UUID
	TenantID      uuid.UUID
	CompanyID     uuid.UUID
	BranchID      uuid.UUID
	Roles         []string
	CorrelationID string
}

type Scope struct {
	TenantID  uuid.UUID
	CompanyID uuid.UUID
	BranchID  uuid.UUID
}

type contextKey struct{}

func WithContext(ctx context.Context, value Context) context.Context {
	return context.WithValue(ctx, contextKey{}, value)
}

func FromContext(ctx context.Context) (Context, bool) {
	value, ok := ctx.Value(contextKey{}).(Context)
	return value, ok
}
