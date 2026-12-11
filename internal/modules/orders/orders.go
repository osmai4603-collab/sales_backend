package orders

import (
	"context"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/audit"
	"github.com/osmai4603-collab/sales_backend/internal/modules/catalog"
	"github.com/osmai4603-collab/sales_backend/internal/modules/credit"
	"github.com/osmai4603-collab/sales_backend/internal/modules/customers"
	postgresadapter "github.com/osmai4603-collab/sales_backend/internal/modules/orders/internal/adapters/postgres"
	"github.com/osmai4603-collab/sales_backend/internal/modules/orders/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/modules/pricing"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
	"github.com/shopspring/decimal"
)

type OrderStatus = domain.OrderStatus
type FulfillmentStatus = domain.FulfillmentStatus
type InvoicingStatus = domain.InvoicingStatus
type PaymentStatus = domain.PaymentStatus
type InvoicingPolicy = domain.InvoicingPolicy
type SalesOrder = domain.SalesOrder
type OrderLine = domain.OrderLine
type OrderApproval = domain.OrderApproval

const (
	Draft                = domain.Draft
	Pending              = domain.Pending
	Confirmed            = domain.Confirmed
	Closed               = domain.Closed
	Cancelled            = domain.Cancelled
	NotStarted           = domain.NotStarted
	PartialFulfillment   = domain.PartialFulfillment
	FulfillmentCompleted = domain.FulfillmentCompleted
	NotInvoiced          = domain.NotInvoiced
	PartialInvoicing     = domain.PartialInvoicing
	FullyInvoiced        = domain.FullyInvoiced
	Unpaid               = domain.Unpaid
	PartialPayment       = domain.PartialPayment
	Paid                 = domain.Paid
	Ordered              = domain.Ordered
	Delivered            = domain.Delivered
)

var (
	ErrEmptyOrInvalidOrder     = domain.ErrEmptyOrInvalidOrder
	ErrSegregationOfDuties     = domain.ErrSegregationOfDuties
	ErrInvalidApproval         = domain.ErrInvalidApproval
	ErrOrderAlreadyInExecution = domain.ErrOrderAlreadyInExecution
	ErrInvalidOrderTransition  = domain.ErrInvalidOrderTransition
	ErrOrderNotConfirmed       = domain.ErrOrderNotConfirmed
	ErrOrderCannotBeClosed     = domain.ErrOrderCannotBeClosed
	ErrCreditBlocked           = domain.ErrCreditBlocked
)

type OrderService interface {
	CreateOrder(ctx context.Context, order *SalesOrder) (*SalesOrder, error)
	ConfirmOrder(ctx context.Context, id uuid.UUID) (*SalesOrder, error)
	ApproveOrder(ctx context.Context, id uuid.UUID, approvalType string, requester, approver uuid.UUID) (*SalesOrder, error)
	CancelOrder(ctx context.Context, id uuid.UUID) (*SalesOrder, error)
	GetOrderSnapshot(ctx context.Context, id uuid.UUID) (*SalesOrder, error)
	ListOrders(ctx context.Context, status string, page, pageSize int) ([]*SalesOrder, int, error)
	UpdateFulfillmentStatus(ctx context.Context, id uuid.UUID, status FulfillmentStatus) (*SalesOrder, error)
	UpdateInvoicingStatus(ctx context.Context, id uuid.UUID, status InvoicingStatus) (*SalesOrder, error)
	UpdatePaymentStatus(ctx context.Context, id uuid.UUID, status PaymentStatus) (*SalesOrder, error)
}

type OrderReader interface {
	GetOrderSnapshotTx(ctx context.Context, tx db.Tx, tenantID, companyID, orderID uuid.UUID) (*SalesOrder, error)
	AddDeliveredQuantitiesTx(ctx context.Context, tx db.Tx, tenantID, companyID, orderID uuid.UUID, quantities map[uuid.UUID]decimal.Decimal) error
}

func NewPostgresOrderReader(customerReader customers.CustomerReader, catalogReader catalog.CatalogReader) OrderReader {
	return postgresadapter.NewOrderReader(customerReader, catalogReader)
}

func NewPostgresOrderService(
	uow db.UnitOfWork,
	bus eventbus.EventBus,
	recorder audit.AuditRecorder,
	customerReader customers.CustomerReader,
	catalogReader catalog.CatalogReader,
	pricingReader pricing.PricingReader,
	creditReader credit.CreditReader,
	authorizer security.Authorizer,
) OrderService {
	return postgresadapter.NewService(uow, bus, recorder, customerReader, catalogReader, pricingReader, creditReader, authorizer)
}
