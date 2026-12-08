package money

import (
	"errors"

	"github.com/shopspring/decimal"
)

var ErrNegativeAmount = errors.New("negative amount")

func Round(value decimal.Decimal, places int32) decimal.Decimal {
	return value.Round(places)
}

func RequireNonNegative(value decimal.Decimal) error {
	if value.IsNegative() {
		return ErrNegativeAmount
	}
	return nil
}

func Sum(values ...decimal.Decimal) decimal.Decimal {
	total := decimal.Zero
	for _, value := range values {
		total = total.Add(value)
	}
	return total
}

func Equal(a, b decimal.Decimal) bool {
	return a.Equal(b)
}
