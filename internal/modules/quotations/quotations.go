package quotations

import (
	quotationpostgres "github.com/osmai4603-collab/sales_backend/internal/modules/quotations/internal/adapters/postgres"
	quotationapplication "github.com/osmai4603-collab/sales_backend/internal/modules/quotations/internal/application"
	"github.com/osmai4603-collab/sales_backend/internal/modules/quotations/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/platform/clock"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
)

type Status = quotationapplication.Status

const (
	Draft     = quotationapplication.Draft
	Sent      = quotationapplication.Sent
	Confirmed = quotationapplication.Confirmed
	Expired   = quotationapplication.Expired
	Cancelled = quotationapplication.Cancelled
	Converted = quotationapplication.Converted
)

var (
	ErrInvalidValidityDate        = quotationapplication.ErrInvalidValidityDate
	ErrQuotationExpired           = quotationapplication.ErrQuotationExpired
	ErrQuotationAlreadyConverted  = quotationapplication.ErrQuotationAlreadyConverted
	ErrInvalidQuotationTransition = quotationapplication.ErrInvalidQuotationTransition
	ErrQuotationHasNoLines        = quotationapplication.ErrQuotationHasNoLines
)

type Quotation = domain.Quotation
type QuotationLine = domain.QuotationLine
type QuotationService = quotationapplication.QuotationService

func NewQuotationService(c clock.Clock) QuotationService {
	return quotationapplication.NewQuotationService(c)
}

func NewPostgresQuotationService(uow db.UnitOfWork, c clock.Clock) QuotationService {
	return quotationpostgres.NewService(uow, c)
}
