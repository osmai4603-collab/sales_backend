package contracts

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrCustomerNotFound       = errors.New("customer not found")
	ErrCustomerInactive       = errors.New("customer is inactive")
	ErrCustomerSuspended      = errors.New("customer is suspended")
	ErrCustomerBlocked        = errors.New("customer is blocked")
	ErrBillingAddressRequired = errors.New("billing address required for deferred sale")
)

type Status string

const (
	StatusActive    Status = "Active"
	StatusSuspended Status = "Suspended"
	StatusBlocked   Status = "Blocked"
)

type CustomerAddress struct {
	ID               uuid.UUID
	AddressType      string
	Line1            string
	City             string
	CountryCode      string
	PostalCode       string
	IsBillingDefault bool
}

type CustomerProfile struct {
	ID               uuid.UUID
	TenantID         uuid.UUID
	CompanyID        uuid.UUID
	CustomerCode     string
	CustomerRef      string
	Name             string
	DefaultCurrency  string
	PaymentTermsDays int
	Status           Status
	Addresses        []CustomerAddress
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type CreateCustomer struct {
	TenantID         uuid.UUID
	CompanyID        uuid.UUID
	CustomerCode     string
	CustomerRef      string
	Name             string
	DefaultCurrency  string
	PaymentTermsDays int
	Address          *CustomerAddress
}

type UpdateCustomer struct {
	Name             *string
	DefaultCurrency  *string
	PaymentTermsDays *int
	CustomerRef      *string
}

type CustomerFacade interface {
	CreateCustomer(ctx context.Context, in CreateCustomer) (CustomerProfile, error)
	UpdateCustomer(ctx context.Context, id uuid.UUID, in UpdateCustomer) (CustomerProfile, error)
	ChangeCustomerStatus(ctx context.Context, id uuid.UUID, status Status) (CustomerProfile, error)
	GetCustomerProfile(ctx context.Context, id uuid.UUID) (CustomerProfile, error)
	ListCustomers(ctx context.Context, status, query string, page, pageSize int) ([]CustomerProfile, int, error)
	EnsureCustomerActive(ctx context.Context, id uuid.UUID) error
}

func ValidateCreate(in CreateCustomer) error {
	if in.CustomerCode == "" || in.CustomerRef == "" || in.Name == "" ||
		len(in.DefaultCurrency) != 3 || in.PaymentTermsDays < 0 {
		return ErrValidation
	}
	return nil
}

func ValidateStatusForNewSale(profile CustomerProfile) error {
	switch profile.Status {
	case StatusSuspended:
		return ErrCustomerSuspended
	case StatusBlocked:
		return ErrCustomerBlocked
	case StatusActive:
		return nil
	default:
		return ErrCustomerInactive
	}
}

func ValidateDeferredActivation(profile CustomerProfile) error {
	if profile.Status != StatusActive {
		return ErrCustomerInactive
	}
	for _, address := range profile.Addresses {
		if address.IsBillingDefault {
			return nil
		}
	}
	return ErrBillingAddressRequired
}
