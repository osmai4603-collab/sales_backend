package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/fulfillment/internal/contracts"
	"github.com/osmai4603-collab/sales_backend/internal/modules/fulfillment/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
)

type deliveryReader struct{}

func NewDeliveryReader() contracts.DeliveryReader { return deliveryReader{} }

func (deliveryReader) GetDeliverySnapshotTx(ctx context.Context, tx db.Tx, tenantID, companyID, deliveryID uuid.UUID) (*contracts.DeliverySnapshot, error) {
	snapshot := &contracts.DeliverySnapshot{ID: deliveryID, TenantID: tenantID, CompanyID: companyID}
	rows, err := tx.Query(ctx, `SELECT order_id FROM deliveries WHERE id=$1 AND tenant_id=$2 AND company_id=$3`,
		deliveryID, tenantID, companyID)
	if err != nil {
		return nil, err
	}
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		rows.Close()
		return nil, domain.ErrDeliveryImmutable
	}
	if err := rows.Scan(&snapshot.OrderID); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	lineRows, err := tx.Query(ctx, `SELECT id,order_line_id,quantity FROM delivery_lines WHERE delivery_id=$1`,
		deliveryID)
	if err != nil {
		return nil, err
	}
	defer lineRows.Close()
	for lineRows.Next() {
		line := domain.DeliveryLine{}
		if err := lineRows.Scan(&line.ID, &line.OrderLineID, &line.Quantity); err != nil {
			return nil, err
		}
		snapshot.Lines = append(snapshot.Lines, line)
	}
	return snapshot, lineRows.Err()
}
