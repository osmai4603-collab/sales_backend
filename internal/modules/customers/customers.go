package customers

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	customerpostgres "github.com/osmai4603-collab/sales_backend/internal/modules/customers/internal/adapters/postgres"
	customercontracts "github.com/osmai4603-collab/sales_backend/internal/modules/customers/internal/contracts"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
)

var (
	ErrCustomerNotFound       = errors.New("customer not found")
	ErrCustomerInactive       = errors.New("customer is inactive")
	ErrCustomerSuspended      = errors.New("customer is suspended")
	ErrCustomerBlocked        = errors.New("customer is blocked")
	ErrValidation             = customercontracts.ErrValidation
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

type CustomerOrderSnapshot = customercontracts.CustomerOrderSnapshot
type CustomerReader = customercontracts.CustomerReader

func NewPostgresCustomerReader() CustomerReader { return customerpostgres.NewCustomerReader() }

type customerFacade struct {
	mu        sync.RWMutex
	customers map[uuid.UUID]CustomerProfile
}

func NewCustomerFacade() CustomerFacade {
	return &customerFacade{customers: make(map[uuid.UUID]CustomerProfile)}
}

func NewPostgresCustomerFacade(uow db.UnitOfWork) CustomerFacade {
	return &postgresCustomerFacade{uow: uow}
}

type postgresCustomerFacade struct {
	uow db.UnitOfWork
}

func customerScope(ctx context.Context) (uuid.UUID, uuid.UUID, error) {
	auth, ok := security.FromContext(ctx)
	if !ok || auth.TenantID == uuid.Nil || auth.CompanyID == uuid.Nil {
		return uuid.Nil, uuid.Nil, security.ErrInvalidScope
	}
	return auth.TenantID, auth.CompanyID, nil
}

func (f *postgresCustomerFacade) CreateCustomer(ctx context.Context, in CreateCustomer) (CustomerProfile, error) {
	tenantID, companyID, err := customerScope(ctx)
	if err != nil {
		return CustomerProfile{}, err
	}
	in.TenantID, in.CompanyID = tenantID, companyID
	if err := ValidateCreate(in); err != nil {
		return CustomerProfile{}, err
	}
	id := uuid.New()
	now := time.Now()
	profile := CustomerProfile{
		ID: id, TenantID: tenantID, CompanyID: companyID,
		CustomerCode: in.CustomerCode, CustomerRef: in.CustomerRef, Name: in.Name,
		DefaultCurrency: in.DefaultCurrency, PaymentTermsDays: in.PaymentTermsDays,
		Status: StatusActive, CreatedAt: now, UpdatedAt: now,
	}
	err = f.uow.WithinTx(ctx, func(tx db.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO customers
				(id,tenant_id,company_id,customer_code,customer_ref,name,default_currency,payment_terms_days,status)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'Active')`,
			id, tenantID, companyID, in.CustomerCode, in.CustomerRef, in.Name,
			in.DefaultCurrency, in.PaymentTermsDays); err != nil {
			return ErrValidation
		}
		if in.Address != nil {
			address := *in.Address
			address.ID = uuid.New()
			addressType := address.AddressType
			if addressType == "" {
				addressType = "Other"
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO customer_addresses
					(id,customer_id,address_type,line1,city,country_code,postal_code,is_billing_default)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
				address.ID, id, addressType, address.Line1, address.City,
				address.CountryCode, address.PostalCode, address.IsBillingDefault); err != nil {
				return ErrValidation
			}
			profile.Addresses = []CustomerAddress{address}
		}
		return nil
	})
	if err != nil {
		return CustomerProfile{}, err
	}
	return profile, nil
}

func (f *postgresCustomerFacade) GetCustomerProfile(ctx context.Context, id uuid.UUID) (CustomerProfile, error) {
	tenantID, companyID, err := customerScope(ctx)
	if err != nil {
		return CustomerProfile{}, err
	}
	var profile CustomerProfile
	err = f.uow.WithinTx(ctx, func(tx db.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id,tenant_id,company_id,customer_code,customer_ref,name,default_currency,
			       payment_terms_days,status,created_at,updated_at
			FROM customers WHERE id=$1 AND tenant_id=$2 AND company_id=$3`,
			id, tenantID, companyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		if !rows.Next() {
			return ErrCustomerNotFound
		}
		if err := rows.Scan(&profile.ID, &profile.TenantID, &profile.CompanyID,
			&profile.CustomerCode, &profile.CustomerRef, &profile.Name, &profile.DefaultCurrency,
			&profile.PaymentTermsDays, &profile.Status, &profile.CreatedAt, &profile.UpdatedAt); err != nil {
			return err
		}
		addressRows, err := tx.Query(ctx, `
			SELECT id,address_type,line1,coalesce(city,''),coalesce(country_code,''),coalesce(postal_code,''),is_billing_default
			FROM customer_addresses WHERE customer_id=$1`, id)
		if err != nil {
			return err
		}
		defer addressRows.Close()
		for addressRows.Next() {
			var address CustomerAddress
			if err := addressRows.Scan(&address.ID, &address.AddressType, &address.Line1,
				&address.City, &address.CountryCode, &address.PostalCode, &address.IsBillingDefault); err != nil {
				return err
			}
			profile.Addresses = append(profile.Addresses, address)
		}
		return addressRows.Err()
	})
	if err != nil {
		return CustomerProfile{}, err
	}
	return profile, nil
}

func (f *postgresCustomerFacade) ChangeCustomerStatus(ctx context.Context, id uuid.UUID, status Status) (CustomerProfile, error) {
	if status != StatusActive && status != StatusSuspended && status != StatusBlocked {
		return CustomerProfile{}, ErrValidation
	}
	tenantID, companyID, err := customerScope(ctx)
	if err != nil {
		return CustomerProfile{}, err
	}
	err = f.uow.WithinTx(ctx, func(tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE customers SET status=$1,updated_at=now()
			WHERE id=$2 AND tenant_id=$3 AND company_id=$4`,
			status, id, tenantID, companyID)
		return err
	})
	if err != nil {
		return CustomerProfile{}, err
	}
	return f.GetCustomerProfile(ctx, id)
}

func (f *postgresCustomerFacade) UpdateCustomer(ctx context.Context, id uuid.UUID, in UpdateCustomer) (CustomerProfile, error) {
	tenantID, companyID, err := customerScope(ctx)
	if err != nil {
		return CustomerProfile{}, err
	}
	if in.CustomerRef != nil {
		return CustomerProfile{}, ErrValidation
	}
	err = f.uow.WithinTx(ctx, func(tx db.Tx) error {
		if in.Name != nil {
			if _, err := tx.Exec(ctx, `UPDATE customers SET name=$1,updated_at=now() WHERE id=$2 AND tenant_id=$3 AND company_id=$4`,
				*in.Name, id, tenantID, companyID); err != nil {
				return err
			}
		}
		if in.PaymentTermsDays != nil {
			if *in.PaymentTermsDays < 0 {
				return ErrValidation
			}
			if _, err := tx.Exec(ctx, `UPDATE customers SET payment_terms_days=$1,updated_at=now() WHERE id=$2 AND tenant_id=$3 AND company_id=$4`,
				*in.PaymentTermsDays, id, tenantID, companyID); err != nil {
				return err
			}
		}
		if in.DefaultCurrency != nil {
			if len(*in.DefaultCurrency) != 3 {
				return ErrValidation
			}
			if _, err := tx.Exec(ctx, `UPDATE customers SET default_currency=$1,updated_at=now() WHERE id=$2 AND tenant_id=$3 AND company_id=$4`,
				*in.DefaultCurrency, id, tenantID, companyID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return CustomerProfile{}, err
	}
	return f.GetCustomerProfile(ctx, id)
}

func (f *postgresCustomerFacade) EnsureCustomerActive(ctx context.Context, id uuid.UUID) error {
	profile, err := f.GetCustomerProfile(ctx, id)
	if err != nil {
		return err
	}
	return ValidateStatusForNewSale(profile)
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
