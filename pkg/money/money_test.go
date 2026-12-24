package money_test

import (
	"encoding/json"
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

func TestMoney_JSONRoundTrip(t *testing.T) {
	type item struct {
		Price money.Money `json:"price"`
	}

	raw, err := json.Marshal(item{Price: money.IDR(25000)})
	assert.NoError(t, err)
	assert.JSONEq(t, `{"price":25000}`, string(raw))

	var decoded item
	assert.NoError(t, json.Unmarshal([]byte(`{"price":15000}`), &decoded))
	assert.True(t, decoded.Price.Equals(money.IDR(15000)))

	assert.Error(t, json.Unmarshal([]byte(`{"price":12.5}`), &decoded))
	assert.ErrorIs(t, json.Unmarshal([]byte(`{"price":-1}`), &decoded), money.ErrNegativeAmount)
}

func TestMoney_SQLValuerScanner(t *testing.T) {
	v, err := money.IDR(50000).Value()
	assert.NoError(t, err)
	assert.Equal(t, int64(50000), v)

	tests := []struct {
		name    string
		src     any
		want    int64
		wantErr bool
	}{
		{"int64", int64(1200), 1200, false},
		{"bytes", []byte("3400"), 3400, false},
		{"string", "5600", 5600, false},
		{"null", nil, 0, false},
		{"fraction string", "12.5", 0, true},
		{"negative", int64(-5), 0, true},
		{"unsupported", 1.5, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var m money.Money
			err := m.Scan(tt.src)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, m.Amount())
			assert.Equal(t, money.DefaultCurrency, m.Currency())
		})
	}
}
