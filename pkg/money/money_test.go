package money_test

import (
	"testing"

	"github.com/bagusyanuar/kedai-mpasi-be-v2/pkg/money"
	"github.com/stretchr/testify/assert"
)

func TestMoneyOperations(t *testing.T) {
	price := money.IDR(50000)
	tax := price.Percentage(10)
	total, err := price.Add(tax)
	assert.NoError(t, err)
	assert.Equal(t, int64(55000), total.Amount())
	assert.Equal(t, "Rp 55.000", total.FormatIDR())

	sub, err := total.Subtract(money.IDR(5000))
	assert.NoError(t, err)
	assert.Equal(t, int64(50000), sub.Amount())

	_, err = price.Subtract(money.IDR(60000))
	assert.ErrorIs(t, err, money.ErrNegativeAmount)

	usd := money.MustNew(100, "USD")
	_, err = price.Add(usd)
	assert.ErrorIs(t, err, money.ErrCurrencyMismatch)
}
