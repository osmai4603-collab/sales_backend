package customers

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

var (
	ErrCustomerNotFound       = errors.New("customer not found")
	ErrCustomerInactive       = errors.New("customer is inactive")
	ErrCustomerSuspended      = errors.New("customer is suspended")
	ErrCustomerBlocked        = errors.New("customer is blocked")
	ErrValidation             = errors.New("customer validation failed")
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
	EnsureCustomerActive(ctx context.Context, id uuid.UUID) error
}

type customerFacade struct {
	mu        sync.RWMutex
	customers map[uuid.UUID]CustomerProfile
}

func NewCustomerFacade() CustomerFacade {
	return &customerFacade{customers: make(map[uuid.UUID]CustomerProfile)}
}

func (f *customerFacade) CreateCustomer(_ context.Context, in CreateCustomer) (CustomerProfile, error) {
	if err := ValidateCreate(in); err != nil {
		return CustomerProfile{}, err
	}
	id := uuid.New()
	profile := CustomerProfile{
		ID: id, TenantID: in.TenantID, CompanyID: in.CompanyID,
		CustomerCode: in.CustomerCode, CustomerRef: in.CustomerRef, Name: in.Name,
		DefaultCurrency: in.DefaultCurrency, PaymentTermsDays: in.PaymentTermsDays,
		Status: StatusActive, CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	if in.Address != nil {
		in.Address.ID = uuid.New()
		profile.Addresses = []CustomerAddress{*in.Address}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, existing := range f.customers {
		if existing.TenantID == in.TenantID && existing.CompanyID == in.CompanyID &&
			(existing.CustomerCode == in.CustomerCode || existing.CustomerRef == in.CustomerRef) {
			return CustomerProfile{}, ErrValidation
		}
	}
	f.customers[id] = profile
	return profile, nil
}

func (f *customerFacade) UpdateCustomer(_ context.Context, id uuid.UUID, in UpdateCustomer) (CustomerProfile, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	profile, ok := f.customers[id]
	if !ok {
		return CustomerProfile{}, ErrCustomerNotFound
	}
	if in.Name != nil {
		profile.Name = *in.Name
	}
	if in.PaymentTermsDays != nil {
		if *in.PaymentTermsDays < 0 {
			return CustomerProfile{}, ErrValidation
		}
		profile.PaymentTermsDays = *in.PaymentTermsDays
	}
	if in.CustomerRef != nil {
		return CustomerProfile{}, ErrValidation
	}
	if in.DefaultCurrency != nil {
		if len(*in.DefaultCurrency) != 3 {
			return CustomerProfile{}, ErrValidation
		}
		profile.DefaultCurrency = *in.DefaultCurrency
	}
	profile.UpdatedAt = time.Now()
	f.customers[id] = profile
	return profile, nil
}

func (f *customerFacade) ChangeCustomerStatus(_ context.Context, id uuid.UUID, status Status) (CustomerProfile, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	profile, ok := f.customers[id]
	if !ok {
		return CustomerProfile{}, ErrCustomerNotFound
	}
	if status != StatusActive && status != StatusSuspended && status != StatusBlocked {
		return CustomerProfile{}, ErrValidation
	}
	if status == StatusActive {
		if err := ValidateDeferredActivation(profile); err != nil {
			return CustomerProfile{}, err
		}
	}
	profile.Status = status
	profile.UpdatedAt = time.Now()
	f.customers[id] = profile
	return profile, nil
}

func (f *customerFacade) GetCustomerProfile(_ context.Context, id uuid.UUID) (CustomerProfile, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	profile, ok := f.customers[id]
	if !ok {
		return CustomerProfile{}, ErrCustomerNotFound
	}
	return profile, nil
}

func (f *customerFacade) EnsureCustomerActive(ctx context.Context, id uuid.UUID) error {
	profile, err := f.GetCustomerProfile(ctx, id)
	if err != nil {
		return err
	}
	return ValidateStatusForNewSale(profile)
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
