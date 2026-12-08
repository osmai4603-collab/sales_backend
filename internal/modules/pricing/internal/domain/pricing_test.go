package domain

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestPricingCompoundDiscountAndRounding(t *testing.T) {
	req := PricingRequest{
		Currency: "USD",
		Lines: []LineQuote{{
			ProductID: "A", Quantity: decimal.NewFromInt(3),
			UnitPrice:       decimal.RequireFromString("10.005"),
			LineDiscountPct: decimal.NewFromInt(10),
			TaxRate:         decimal.NewFromInt(20),
		}},
		DocumentDiscountPct: decimal.NewFromInt(5),
		MaxRoleDiscountPct:  decimal.NewFromInt(15),
	}
	got, err := (PricingCalculator{}).Calculate(req)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Subtotal.Equal(decimal.RequireFromString("30.02")) {
		t.Fatalf("subtotal=%s", got.Subtotal)
	}
	if !got.LineDiscountTotal.Equal(decimal.RequireFromString("3.00")) {
		t.Fatalf("line discount=%s", got.LineDiscountTotal)
	}
	if !got.DocumentDiscountTotal.Equal(decimal.RequireFromString("1.35")) {
		t.Fatalf("document discount=%s", got.DocumentDiscountTotal)
	}
	if got.RequiresDiscountApproval {
		t.Fatal("discount should not require approval")
	}
	if !got.Total.GreaterThan(decimal.Zero) {
		t.Fatal("total must be positive")
	}
}

func TestPricingRejectsNegativeAndOverHundred(t *testing.T) {
	calculator := PricingCalculator{}
	tests := []PricingRequest{
		{Currency: "USD", Lines: []LineQuote{{Quantity: decimal.NewFromInt(1), UnitPrice: decimal.NewFromInt(-1)}}},
		{Currency: "USD", Lines: []LineQuote{{Quantity: decimal.NewFromInt(1), UnitPrice: decimal.NewFromInt(1), LineDiscountPct: decimal.NewFromInt(101)}}},
		{Currency: "USD", DocumentDiscountPct: decimal.NewFromInt(101)},
	}
	for _, req := range tests {
		if _, err := calculator.Calculate(req); err != ErrInvalidPricingAmount {
			t.Fatalf("expected ErrInvalidPricingAmount, got %v", err)
		}
	}
}
