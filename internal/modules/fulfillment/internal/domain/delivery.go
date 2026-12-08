package domain

import (
	"errors"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

var (
	ErrOrderNotConfirmed      = errors.New("order is not confirmed")
	ErrOverDeliveryNotAllowed = errors.New("delivery quantity exceeds remaining quantity")
	ErrDeliveryImmutable      = errors.New("confirmed delivery cannot be modified")
)

type DeliveryLine struct {
	ID          uuid.UUID       `json:"id"`
	OrderLineID uuid.UUID       `json:"order_line_id"`
	Quantity    decimal.Decimal `json:"quantity"`
}

type Delivery struct {
	ID             uuid.UUID      `json:"id"`
	TenantID       uuid.UUID      `json:"tenant_id"`
	CompanyID      uuid.UUID      `json:"company_id"`
	OrderID        uuid.UUID      `json:"order_id"`
	DeliveryNumber string         `json:"delivery_number"`
	Status         string         `json:"status"`
	Lines          []DeliveryLine `json:"lines"`
}

func NewDelivery(id, tenant, company, order uuid.UUID, number, orderStatus string, lines []DeliveryLine, ordered map[uuid.UUID]decimal.Decimal, delivered map[uuid.UUID]decimal.Decimal) (*Delivery, error) {
	if orderStatus != "Confirmed" {
		return nil, ErrOrderNotConfirmed
	}
	if len(lines) == 0 {
		return nil, ErrOverDeliveryNotAllowed
	}
	for _, line := range lines {
		if line.Quantity.LessThanOrEqual(decimal.Zero) {
			return nil, ErrOverDeliveryNotAllowed
		}
		remaining := ordered[line.OrderLineID].Sub(delivered[line.OrderLineID])
		if remaining.LessThan(decimal.Zero) || line.Quantity.GreaterThan(remaining) {
			return nil, ErrOverDeliveryNotAllowed
		}
	}
	return &Delivery{ID: id, TenantID: tenant, CompanyID: company, OrderID: order, DeliveryNumber: number, Status: "Recorded", Lines: append([]DeliveryLine(nil), lines...)}, nil
}
