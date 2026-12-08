package domain

import (
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func TestInvoiceAdjustmentTotalsUseOriginalLineValues(t *testing.T) {
	lineID := uuid.New()
	invoice := &SalesInvoice{Lines: []InvoiceLine{{
		ID: lineID, Quantity: decimal.NewFromInt(2), UnitPrice: decimal.NewFromInt(10),
		Discount: decimal.NewFromInt(2), Tax: decimal.NewFromInt(1),
	}}}

	subtotal, discount, tax, total, err := InvoiceAdjustmentTotals(invoice, []InvoiceAdjustmentLine{{
		InvoiceLineID: lineID, Quantity: decimal.NewFromInt(1),
	}}, true)
	if err != nil {
		t.Fatal(err)
	}
	if !subtotal.Equal(decimal.NewFromInt(10)) || !discount.Equal(decimal.NewFromInt(1)) ||
		!tax.Equal(decimal.NewFromFloat(0.5)) || !total.Equal(decimal.NewFromFloat(9.5)) {
		t.Fatalf("unexpected adjustment totals: subtotal=%s discount=%s tax=%s total=%s", subtotal, discount, tax, total)
	}
}

func TestInvoiceAdjustmentTotalsRejectInvalidAndExcessCreditLines(t *testing.T) {
	lineID := uuid.New()
	invoice := &SalesInvoice{Lines: []InvoiceLine{{
		ID: lineID, Quantity: decimal.NewFromInt(2), UnitPrice: decimal.NewFromInt(10),
	}}}
	if _, _, _, _, err := InvoiceAdjustmentTotals(invoice, nil, true); err != ErrInvalidNoteLines {
		t.Fatalf("expected missing lines error, got %v", err)
	}
	lines := []InvoiceAdjustmentLine{
		{InvoiceLineID: lineID, Quantity: decimal.NewFromInt(1)},
		{InvoiceLineID: lineID, Quantity: decimal.NewFromInt(2)},
	}
	if _, _, _, _, err := InvoiceAdjustmentTotals(invoice, lines, true); err != ErrCreditExceedsInvoice {
		t.Fatalf("expected credit quantity error, got %v", err)
	}
}
