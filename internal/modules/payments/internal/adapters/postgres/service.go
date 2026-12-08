package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/audit"
	paymentdomain "github.com/osmai4603-collab/sales_backend/internal/modules/payments/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
	"github.com/shopspring/decimal"
)

type Payment = paymentdomain.Payment
type PaymentAllocation = paymentdomain.PaymentAllocation
type Refund = paymentdomain.Refund

var (
	ErrInvalidPaymentAmount     = paymentdomain.ErrInvalidPaymentAmount
	ErrInvalidAllocationTarget  = paymentdomain.ErrInvalidAllocationTarget
	ErrExceedsInvoiceBalance    = paymentdomain.ErrExceedsInvoiceBalance
	ErrExceedsPaymentAmount     = paymentdomain.ErrExceedsPaymentAmount
	ErrExceedsRefundableBalance = paymentdomain.ErrExceedsRefundableBalance
)

type postgresPaymentService struct {
	uow   db.UnitOfWork
	bus   eventbus.EventBus
	audit audit.AuditRecorder
}

func NewService(uow db.UnitOfWork, bus eventbus.EventBus, recorder audit.AuditRecorder) *postgresPaymentService {
	return &postgresPaymentService{uow: uow, bus: bus, audit: recorder}
}

func clonePayment(p *Payment) *Payment {
	copy := *p
	copy.Allocations = append([]PaymentAllocation(nil), p.Allocations...)
	return &copy
}

func (s *postgresPaymentService) RecordPayment(ctx context.Context, payment *Payment) (*Payment, error) {
	return s.record(ctx, payment, "PAYMENT")
}
func (s *postgresPaymentService) RecordAdvance(ctx context.Context, payment *Payment) (*Payment, error) {
	return s.record(ctx, payment, "ADVANCE")
}
func (s *postgresPaymentService) record(ctx context.Context, payment *Payment, paymentType string) (*Payment, error) {
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, security.ErrUnauthorized
	}
	if payment == nil {
		return nil, ErrInvalidPaymentAmount
	}
	if payment.ID == uuid.Nil {
		payment.ID = uuid.New()
	}
	created, err := NewPostgresPayment(payment, auth, paymentType)
	if err != nil {
		return nil, err
	}
	var persisted *Payment
	err = s.uow.WithinTx(ctx, func(tx db.Tx) error {
		tag, err := tx.Exec(ctx, `
			INSERT INTO payments(id,tenant_id,company_id,customer_id,payment_type,amount,currency,idempotency_key,status)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'Recorded')
			ON CONFLICT (tenant_id,company_id,idempotency_key) DO NOTHING`,
			created.ID, auth.TenantID, auth.CompanyID, created.CustomerID, created.PaymentType, created.Amount, created.Currency, created.IdempotencyKey)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			rows, err := tx.Query(ctx, `
				SELECT id,customer_id,payment_type,amount,currency,idempotency_key
				FROM payments WHERE tenant_id=$1 AND company_id=$2 AND idempotency_key=$3`,
				auth.TenantID, auth.CompanyID, created.IdempotencyKey)
			if err != nil {
				return err
			}
			defer rows.Close()
			if !rows.Next() {
				return ErrInvalidPaymentAmount
			}
			existing := &Payment{TenantID: auth.TenantID, CompanyID: auth.CompanyID}
			if err := rows.Scan(&existing.ID, &existing.CustomerID, &existing.PaymentType, &existing.Amount, &existing.Currency, &existing.IdempotencyKey); err != nil {
				return err
			}
			persisted = existing
			return nil
		}
		customerRows, err := tx.Query(ctx, `
			SELECT default_currency,customer_ref FROM customers
			WHERE id=$1 AND tenant_id=$2 AND company_id=$3 AND status='Active'`,
			created.CustomerID, auth.TenantID, auth.CompanyID)
		if err != nil {
			return err
		}
		if !customerRows.Next() {
			customerRows.Close()
			return ErrInvalidAllocationTarget
		}
		var customerCurrency, customerRef string
		if err := customerRows.Scan(&customerCurrency, &customerRef); err != nil {
			customerRows.Close()
			return err
		}
		customerRows.Close()
		if customerCurrency != created.Currency {
			return ErrInvalidAllocationTarget
		}
		if s.audit != nil {
			if err := s.audit.RecordStateTransition(ctx, tx, audit.TransitionEntry{
				TenantID: auth.TenantID, CompanyID: auth.CompanyID, AggregateType: "payment", AggregateID: created.ID,
				FromStatus: "None", ToStatus: "Recorded", ActorID: auth.UserID, CorrelationID: auth.CorrelationID,
			}); err != nil {
				return err
			}
		}
		if created.PaymentType == "ADVANCE" && s.bus != nil {
			if err := s.bus.PublishWithinTx(ctx, tx, eventbus.Event{Type: "AdvanceReceived", TenantID: auth.TenantID, CompanyID: auth.CompanyID, AggregateID: created.ID, Payload: map[string]any{"payment_id": created.ID, "document_id": created.ID.String(), "customer_ref": customerRef, "amount": created.Amount.String(), "currency": created.Currency}}); err != nil {
				return err
			}
		}
		persisted = created
		return nil
	})
	if err != nil {
		return nil, err
	}
	return clonePayment(persisted), nil
}
func NewPostgresPayment(payment *Payment, auth security.AuthContext, paymentType string) (*Payment, error) {
	payment.PaymentType = paymentType
	return domainNewPayment(payment, auth)
}
func domainNewPayment(payment *Payment, auth security.AuthContext) (*Payment, error) {
	return paymentdomain.NewPayment(payment.ID, auth.TenantID, auth.CompanyID, payment.CustomerID, payment.PaymentType, payment.Amount, payment.Currency, payment.IdempotencyKey)
}

func (s *postgresPaymentService) AllocatePayment(ctx context.Context, paymentID, allocationID, invoiceID, customerID, companyID uuid.UUID, currency, status string, openBalance, amount decimal.Decimal) (*Payment, error) {
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, security.ErrUnauthorized
	}
	var result *Payment
	err := s.uow.WithinTx(ctx, func(tx db.Tx) error {
		payRows, err := tx.Query(ctx, `
			SELECT id,customer_id,company_id,payment_type,amount,currency
			FROM payments WHERE id=$1 AND tenant_id=$2 AND company_id=$3 FOR UPDATE`,
			paymentID, auth.TenantID, auth.CompanyID)
		if err != nil {
			return err
		}
		defer payRows.Close()
		if !payRows.Next() {
			return ErrInvalidAllocationTarget
		}
		p := &Payment{ID: paymentID, TenantID: auth.TenantID, CompanyID: auth.CompanyID}
		if err := payRows.Scan(&p.ID, &p.CustomerID, &p.CompanyID, &p.PaymentType, &p.Amount, &p.Currency); err != nil {
			return err
		}
		if err := payRows.Err(); err != nil {
			payRows.Close()
			return err
		}
		payRows.Close()
		invoiceRows, err := tx.Query(ctx, `
			SELECT customer_id,company_id,currency,commercial_status,total,order_id,invoice_number
			FROM sales_invoices WHERE id=$1 AND tenant_id=$2 AND company_id=$3 FOR UPDATE`,
			invoiceID, auth.TenantID, auth.CompanyID)
		if err != nil {
			return err
		}
		defer invoiceRows.Close()
		if !invoiceRows.Next() {
			return ErrInvalidAllocationTarget
		}
		var invCustomer, invCompany uuid.UUID
		var invCurrency, commercial, invoiceNumber string
		var orderID uuid.UUID
		var total decimal.Decimal
		if err := invoiceRows.Scan(&invCustomer, &invCompany, &invCurrency, &commercial, &total, &orderID, &invoiceNumber); err != nil {
			return err
		}
		if err := invoiceRows.Err(); err != nil {
			invoiceRows.Close()
			return err
		}
		invoiceRows.Close()
		customerRows, err := tx.Query(ctx, `
			SELECT customer_ref FROM customers
			WHERE id=$1 AND tenant_id=$2 AND company_id=$3`,
			invCustomer, auth.TenantID, auth.CompanyID)
		if err != nil {
			return err
		}
		if !customerRows.Next() {
			customerRows.Close()
			return ErrInvalidAllocationTarget
		}
		var customerRef string
		if err := customerRows.Scan(&customerRef); err != nil {
			customerRows.Close()
			return err
		}
		customerRows.Close()
		allocatedRows, err := tx.Query(ctx, `SELECT coalesce(sum(allocated_amount),0) FROM payment_allocations WHERE invoice_id=$1`, invoiceID)
		if err != nil {
			return err
		}
		defer allocatedRows.Close()
		var invoiceAllocated decimal.Decimal
		if allocatedRows.Next() {
			if err := allocatedRows.Scan(&invoiceAllocated); err != nil {
				return err
			}
		}
		if err := allocatedRows.Err(); err != nil {
			allocatedRows.Close()
			return err
		}
		allocatedRows.Close()
		open := total.Sub(invoiceAllocated)
		paymentTotalRows, err := tx.Query(ctx, `SELECT coalesce(sum(allocated_amount),0) FROM payment_allocations WHERE payment_id=$1`, paymentID)
		if err != nil {
			return err
		}
		defer paymentTotalRows.Close()
		var paymentAllocated decimal.Decimal
		if paymentTotalRows.Next() {
			if err := paymentTotalRows.Scan(&paymentAllocated); err != nil {
				return err
			}
		}
		if err := paymentTotalRows.Err(); err != nil {
			paymentTotalRows.Close()
			return err
		}
		paymentTotalRows.Close()
		if err := p.Allocate(allocationID, invoiceID, invCustomer, invCompany, invCurrency, commercial, open, amount); err != nil {
			return err
		}
		if paymentAllocated.Add(amount).GreaterThan(p.Amount) {
			return ErrExceedsPaymentAmount
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO payment_allocations(id,tenant_id,company_id,payment_id,invoice_id,allocated_amount)
			VALUES ($1,$2,$3,$4,$5,$6)`,
			allocationID, auth.TenantID, auth.CompanyID, paymentID, invoiceID, amount); err != nil {
			return err
		}
		if s.bus != nil {
			newAllocated := invoiceAllocated.Add(amount)
			paymentStatus := "Unpaid"
			if total.GreaterThan(decimal.Zero) && newAllocated.GreaterThanOrEqual(total) {
				paymentStatus = "Paid"
			} else if newAllocated.GreaterThan(decimal.Zero) {
				paymentStatus = "Partial"
			}
			if err := s.bus.PublishWithinTx(ctx, tx, eventbus.Event{
				Type: "CustomerPaymentRecorded", TenantID: auth.TenantID, CompanyID: auth.CompanyID, AggregateID: paymentID,
				Payload: map[string]any{
					"payment_id": paymentID, "invoice_id": invoiceID, "order_id": orderID,
					"document_id": invoiceNumber, "customer_ref": customerRef, "currency": invCurrency,
					"amount": amount.String(), "payment_status": paymentStatus,
				},
			}); err != nil {
				return err
			}
		}
		result = clonePayment(p)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *postgresPaymentService) RecordRefund(ctx context.Context, refund *Refund) (*Refund, error) {
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, security.ErrUnauthorized
	}
	if refund == nil {
		return nil, ErrExceedsRefundableBalance
	}
	if refund.ID == uuid.Nil {
		refund.ID = uuid.New()
	}
	var created *Refund
	err := s.uow.WithinTx(ctx, func(tx db.Tx) error {
		if (refund.PaymentID == uuid.Nil) == (refund.CreditNoteID == uuid.Nil) {
			return ErrExceedsRefundableBalance
		}
		var refundableBalance decimal.Decimal
		if refund.PaymentID != uuid.Nil {
			rows, err := tx.Query(ctx, `
				SELECT amount,customer_id FROM payments
				WHERE id=$1 AND tenant_id=$2 AND company_id=$3 FOR UPDATE`,
				refund.PaymentID, auth.TenantID, auth.CompanyID)
			if err != nil {
				return err
			}
			if !rows.Next() {
				rows.Close()
				return ErrExceedsRefundableBalance
			}
			var paymentAmount decimal.Decimal
			var customerID uuid.UUID
			if err := rows.Scan(&paymentAmount, &customerID); err != nil {
				rows.Close()
				return err
			}
			rows.Close()
			if customerID != refund.CustomerID {
				return ErrExceedsRefundableBalance
			}
			allocRows, err := tx.Query(ctx, `SELECT coalesce(sum(allocated_amount),0) FROM payment_allocations WHERE payment_id=$1`, refund.PaymentID)
			if err != nil {
				return err
			}
			var allocated decimal.Decimal
			if allocRows.Next() {
				if err := allocRows.Scan(&allocated); err != nil {
					allocRows.Close()
					return err
				}
			}
			allocRows.Close()
			refundRows, err := tx.Query(ctx, `SELECT coalesce(sum(amount),0) FROM refunds WHERE payment_id=$1`, refund.PaymentID)
			if err != nil {
				return err
			}
			var refunded decimal.Decimal
			if refundRows.Next() {
				if err := refundRows.Scan(&refunded); err != nil {
					refundRows.Close()
					return err
				}
			}
			refundRows.Close()
			refundableBalance = paymentAmount.Sub(allocated).Sub(refunded)
		} else {
			rows, err := tx.Query(ctx, `
				SELECT total,customer_id,commercial_status FROM credit_notes
				WHERE id=$1 AND tenant_id=$2 AND company_id=$3 FOR UPDATE`,
				refund.CreditNoteID, auth.TenantID, auth.CompanyID)
			if err != nil {
				return err
			}
			if !rows.Next() {
				rows.Close()
				return ErrExceedsRefundableBalance
			}
			var creditTotal decimal.Decimal
			var customerID uuid.UUID
			var status string
			if err := rows.Scan(&creditTotal, &customerID, &status); err != nil {
				rows.Close()
				return err
			}
			rows.Close()
			if customerID != refund.CustomerID || status != "COMMERCIAL_POSTED" {
				return ErrExceedsRefundableBalance
			}
			refundRows, err := tx.Query(ctx, `SELECT coalesce(sum(amount),0) FROM refunds WHERE credit_note_id=$1`, refund.CreditNoteID)
			if err != nil {
				return err
			}
			var refunded decimal.Decimal
			if refundRows.Next() {
				if err := refundRows.Scan(&refunded); err != nil {
					refundRows.Close()
					return err
				}
			}
			refundRows.Close()
			refundableBalance = creditTotal.Sub(refunded)
		}
		newRefund, err := NewPostgresRefund(refund, auth, refundableBalance)
		if err != nil {
			return err
		}
		created = newRefund
		if _, err := tx.Exec(ctx, `
			INSERT INTO refunds(id,tenant_id,company_id,customer_id,payment_id,credit_note_id,amount,reason,status)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'Issued')`,
			created.ID, auth.TenantID, auth.CompanyID, created.CustomerID, nullablePaymentID(created.PaymentID), nullableCreditNoteID(created.CreditNoteID), created.Amount, refund.Reason); err != nil {
			return err
		}
		if s.audit != nil {
			if err := s.audit.RecordStateTransition(ctx, tx, audit.TransitionEntry{
				TenantID: auth.TenantID, CompanyID: auth.CompanyID, AggregateType: "refund", AggregateID: created.ID,
				FromStatus: "None", ToStatus: "Issued", ActorID: auth.UserID, CorrelationID: auth.CorrelationID,
			}); err != nil {
				return err
			}
		}
		if s.bus != nil {
			var customerRef, currency string
			customerRows, err := tx.Query(ctx, `
				SELECT customer_ref,default_currency FROM customers
				WHERE id=$1 AND tenant_id=$2 AND company_id=$3`,
				refund.CustomerID, auth.TenantID, auth.CompanyID)
			if err != nil {
				return err
			}
			if !customerRows.Next() {
				customerRows.Close()
				return ErrExceedsRefundableBalance
			}
			if err := customerRows.Scan(&customerRef, &currency); err != nil {
				customerRows.Close()
				return err
			}
			customerRows.Close()
			if err := s.bus.PublishWithinTx(ctx, tx, eventbus.Event{
				Type: "SalesRefundIssued", TenantID: auth.TenantID, CompanyID: auth.CompanyID, AggregateID: created.ID,
				Payload: map[string]any{
					"refund_id": created.ID, "document_id": created.ID.String(),
					"customer_ref": customerRef, "currency": currency,
					"amount": created.Amount.String(),
				},
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}
func nullablePaymentID(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil {
		return nil
	}
	return &id
}
func nullableCreditNoteID(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil {
		return nil
	}
	return &id
}

func NewPostgresRefund(refund *Refund, auth security.AuthContext, refundable decimal.Decimal) (*Refund, error) {
	if refund.Amount.LessThanOrEqual(decimal.Zero) || refund.Amount.GreaterThan(refundable) {
		return nil, ErrExceedsRefundableBalance
	}
	return &Refund{ID: refund.ID, TenantID: auth.TenantID, CompanyID: auth.CompanyID, CustomerID: refund.CustomerID, PaymentID: refund.PaymentID, CreditNoteID: refund.CreditNoteID, Amount: refund.Amount, Reason: refund.Reason}, nil
}
