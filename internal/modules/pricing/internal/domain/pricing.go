package domain

import (
	"errors"
	"strings"

	"github.com/shopspring/decimal"
)

var ErrInvalidPricingAmount = errors.New("invalid pricing amount")

type Money struct {
	Currency string
	Amount   decimal.Decimal
}

type PricingRequest struct {
	Currency            string
	Lines               []LineQuote
	DocumentDiscountPct decimal.Decimal
	MaxRoleDiscountPct  decimal.Decimal
	Role                string
}

type LineQuote struct {
	ProductID       string
	Quantity        decimal.Decimal
	UnitPrice       decimal.Decimal
	LineDiscountPct decimal.Decimal
	TaxRate         decimal.Decimal
}

type LinePricing struct {
	ProductID    string
	Quantity     decimal.Decimal
	UnitPrice    decimal.Decimal
	LineDiscount decimal.Decimal
	Tax          decimal.Decimal
	Net          decimal.Decimal
	Total        decimal.Decimal
}

type PricingBreakdown struct {
	Currency                 string
	Subtotal                 decimal.Decimal
	LineDiscountTotal        decimal.Decimal
	DocumentDiscountTotal    decimal.Decimal
	TaxTotal                 decimal.Decimal
	Total                    decimal.Decimal
	Lines                    []LinePricing
	RequiresDiscountApproval bool
}

func CurrencyPlaces(currency string) int32 {
	switch strings.ToUpper(currency) {
	case "BHD", "IQD", "JOD", "KWD", "LYD", "OMR", "TND":
		return 3
	case "JPY", "KRW", "VND":
		return 0
	default:
		return 2
	}
}

type PricingCalculator struct{}

func (PricingCalculator) Calculate(req PricingRequest) (PricingBreakdown, error) {
	if strings.TrimSpace(req.Currency) == "" {
		return PricingBreakdown{}, ErrInvalidPricingAmount
	}
	if req.DocumentDiscountPct.IsNegative() || req.DocumentDiscountPct.GreaterThan(decimal.NewFromInt(100)) {
		return PricingBreakdown{}, ErrInvalidPricingAmount
	}
	if req.MaxRoleDiscountPct.IsNegative() || req.MaxRoleDiscountPct.GreaterThan(decimal.NewFromInt(100)) {
		return PricingBreakdown{}, ErrInvalidPricingAmount
	}

	places := CurrencyPlaces(req.Currency)
	subtotal := decimal.Zero
	lineDiscountTotal := decimal.Zero
	taxTotal := decimal.Zero
	lines := make([]LinePricing, 0, len(req.Lines))
	requiresApproval := false

	for _, line := range req.Lines {
		if line.Quantity.IsNegative() || line.Quantity.IsZero() ||
			line.UnitPrice.IsNegative() ||
			line.LineDiscountPct.IsNegative() || line.LineDiscountPct.GreaterThan(decimal.NewFromInt(100)) ||
			line.TaxRate.IsNegative() {
			return PricingBreakdown{}, ErrInvalidPricingAmount
		}
		base := line.Quantity.Mul(line.UnitPrice).Round(places)
		lineDiscount := base.Mul(line.LineDiscountPct).Div(decimal.NewFromInt(100)).Round(places)
		lineNet := base.Sub(lineDiscount).Round(places)
		tax := lineNet.Mul(line.TaxRate).Div(decimal.NewFromInt(100)).Round(places)
		lineTotal := lineNet.Add(tax).Round(places)

		subtotal = subtotal.Add(base)
		lineDiscountTotal = lineDiscountTotal.Add(lineDiscount)
		taxTotal = taxTotal.Add(tax)
		if line.LineDiscountPct.GreaterThan(req.MaxRoleDiscountPct) {
			requiresApproval = true
		}
		lines = append(lines, LinePricing{
			ProductID:    line.ProductID,
			Quantity:     line.Quantity,
			UnitPrice:    line.UnitPrice,
			LineDiscount: lineDiscount,
			Tax:          tax,
			Net:          lineNet,
			Total:        lineTotal,
		})
	}
	subtotal = subtotal.Round(places)
	lineDiscountTotal = lineDiscountTotal.Round(places)

	netBeforeDocumentDiscount := subtotal.Sub(lineDiscountTotal).Round(places)
	documentDiscount := netBeforeDocumentDiscount.Mul(req.DocumentDiscountPct).Div(decimal.NewFromInt(100)).Round(places)
	taxable := netBeforeDocumentDiscount.Sub(documentDiscount).Round(places)

	// Recalculate tax from the document-discounted amount while preserving line tax rates.
	taxTotal = decimal.Zero
	for i, line := range req.Lines {
		lineNet := line.Quantity.Mul(line.UnitPrice).Round(places).
			Sub(line.Quantity.Mul(line.UnitPrice).Mul(line.LineDiscountPct).Div(decimal.NewFromInt(100)).Round(places)).
			Round(places)
		documentShare := decimal.Zero
		if netBeforeDocumentDiscount.Sign() > 0 {
			documentShare = documentDiscount.Mul(lineNet).Div(netBeforeDocumentDiscount).Round(places)
		}
		lineTaxable := lineNet.Sub(documentShare).Round(places)
		lineTax := lineTaxable.Mul(line.TaxRate).Div(decimal.NewFromInt(100)).Round(places)
		lines[i].Tax = lineTax
		lines[i].Net = lineNet.Sub(documentShare).Round(places)
		lines[i].Total = lines[i].Net.Add(lineTax).Round(places)
		taxTotal = taxTotal.Add(lineTax)
	}

	taxTotal = taxTotal.Round(places)
	total := taxable.Add(taxTotal).Round(places)
	if req.DocumentDiscountPct.GreaterThan(req.MaxRoleDiscountPct) {
		requiresApproval = true
	}

	return PricingBreakdown{
		Currency:                 req.Currency,
		Subtotal:                 subtotal,
		LineDiscountTotal:        lineDiscountTotal,
		DocumentDiscountTotal:    documentDiscount,
		TaxTotal:                 taxTotal,
		Total:                    total,
		Lines:                    lines,
		RequiresDiscountApproval: requiresApproval,
	}, nil
}
