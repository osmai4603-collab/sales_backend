package customers

import (
	customerpostgres "github.com/osmai4603-collab/sales_backend/internal/modules/customers/internal/adapters/postgres"
	customercontracts "github.com/osmai4603-collab/sales_backend/internal/modules/customers/internal/contracts"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
)

var (
	ErrCustomerNotFound       = customercontracts.ErrCustomerNotFound
	ErrCustomerInactive       = customercontracts.ErrCustomerInactive
	ErrCustomerSuspended      = customercontracts.ErrCustomerSuspended
	ErrCustomerBlocked        = customercontracts.ErrCustomerBlocked
	ErrValidation             = customercontracts.ErrValidation
	ErrBillingAddressRequired = customercontracts.ErrBillingAddressRequired
)

type Status = customercontracts.Status

const (
	StatusActive    = customercontracts.StatusActive
	StatusSuspended = customercontracts.StatusSuspended
	StatusBlocked   = customercontracts.StatusBlocked
)

type CustomerAddress = customercontracts.CustomerAddress
type CustomerProfile = customercontracts.CustomerProfile
type CreateCustomer = customercontracts.CreateCustomer
type UpdateCustomer = customercontracts.UpdateCustomer
type CustomerFacade = customercontracts.CustomerFacade

type CustomerOrderSnapshot = customercontracts.CustomerOrderSnapshot
type CustomerReader = customercontracts.CustomerReader

func NewPostgresCustomerReader() CustomerReader { return customerpostgres.NewCustomerReader() }

func ValidateCreate(in CreateCustomer) error { return customercontracts.ValidateCreate(in) }

func ValidateStatusForNewSale(profile CustomerProfile) error {
	return customercontracts.ValidateStatusForNewSale(profile)
}

func ValidateDeferredActivation(profile CustomerProfile) error {
	return customercontracts.ValidateDeferredActivation(profile)
}

func NewPostgresCustomerFacade(uow db.UnitOfWork) CustomerFacade {
	return customerpostgres.NewCustomerFacade(uow)
}
