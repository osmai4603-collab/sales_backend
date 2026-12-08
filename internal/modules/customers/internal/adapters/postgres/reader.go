package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/customers/internal/contracts"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
)

type customerReader struct{}

func NewCustomerReader() contracts.CustomerReader { return customerReader{} }

func (customerReader) GetCustomerRef(ctx context.Context, tx db.Tx, tenantID, companyID, customerID uuid.UUID) (string, error) {
	var customerRef string
	rows, err := tx.Query(ctx, `SELECT customer_ref FROM customers WHERE id=$1 AND tenant_id=$2 AND company_id=$3`,
		customerID, tenantID, companyID)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return "", err
		}
		return "", contracts.ErrValidation
	}
	if err := rows.Scan(&customerRef); err != nil {
		return "", err
	}
	return customerRef, rows.Err()
}

func (customerReader) GetActiveCustomerForOrder(ctx context.Context, tx db.Tx, tenantID, companyID, customerID uuid.UUID) (contracts.CustomerOrderSnapshot, error) {
	var snapshot contracts.CustomerOrderSnapshot
	rows, err := tx.Query(ctx, `
		SELECT c.customer_ref,c.default_currency,
		       EXISTS (SELECT 1 FROM customer_addresses a WHERE a.customer_id=c.id AND a.is_billing_default)
		FROM customers c
		WHERE c.id=$1 AND c.tenant_id=$2 AND c.company_id=$3 AND c.status='Active'
		FOR UPDATE OF c`,
		customerID, tenantID, companyID)
	if err != nil {
		return snapshot, err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return snapshot, err
		}
		return snapshot, contracts.ErrValidation
	}
	err = rows.Scan(&snapshot.CustomerRef, &snapshot.DefaultCurrency, &snapshot.HasDefaultBillingAddress)
	return snapshot, err
}

func (customerReader) GetCustomerPaymentSnapshot(ctx context.Context, tx db.Tx, tenantID, companyID, customerID uuid.UUID) (contracts.CustomerOrderSnapshot, error) {
	var snapshot contracts.CustomerOrderSnapshot
	rows, err := tx.Query(ctx, `SELECT customer_ref,default_currency,status FROM customers WHERE id=$1 AND tenant_id=$2 AND company_id=$3`,
		customerID, tenantID, companyID)
	if err != nil {
		return snapshot, err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return snapshot, err
		}
		return snapshot, contracts.ErrValidation
	}
	err = rows.Scan(&snapshot.CustomerRef, &snapshot.DefaultCurrency, &snapshot.Status)
	return snapshot, err
}
