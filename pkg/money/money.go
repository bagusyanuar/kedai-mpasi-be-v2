package money

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
)

// DefaultCurrency is the currency assumed when none is stored (JSON numbers, BIGINT columns).
const DefaultCurrency = "IDR"

// Money is a value object representing monetary amounts.
// It stores amounts in the smallest currency unit (e.g., Rupiah)
// to avoid floating-point precision issues.
//
// Serialization: JSON encodes Money as a plain integer amount (e.g. 25000) and
// database/sql persists it as BIGINT. Neither carries the currency, so decoding
// always yields DefaultCurrency (IDR). Store the currency in its own column if
// multi-currency support is ever required.
//
// Rounding: MultiplyDecimal and Percentage round half away from zero (math.Round)
// to the nearest smallest currency unit.
type Money struct {
	amount   int64
	currency string
}

var (
	ErrNegativeAmount   = errors.New("money: amount cannot be negative")
	ErrCurrencyMismatch = errors.New("money: currency mismatch")
	ErrInvalidScanType  = errors.New("money: unsupported scan source type")
)

// New creates a new Money value object.
func New(amount int64, currency string) (Money, error) {
	if amount < 0 {
		return Money{}, ErrNegativeAmount
	}
	if currency == "" {
		currency = DefaultCurrency
	}
	return Money{amount: amount, currency: currency}, nil
}

// MustNew creates a new Money and panics on error (for testing/seeding).
func MustNew(amount int64, currency string) Money {
	m, err := New(amount, currency)
	if err != nil {
		panic(err)
	}
	return m
}

// IDR is a convenience constructor for Indonesian Rupiah.
func IDR(amount int64) Money {
	return MustNew(amount, DefaultCurrency)
}

// Zero returns a zero-value Money in the given currency.
func Zero(currency string) Money {
	if currency == "" {
		currency = DefaultCurrency
	}
	return Money{amount: 0, currency: currency}
}

// Amount returns the raw amount in smallest currency unit.
func (m Money) Amount() int64 {
	return m.amount
}

// Currency returns the ISO 4217 currency code.
func (m Money) Currency() string {
	return m.currency
}

// IsZero returns true if the amount is zero.
func (m Money) IsZero() bool {
	return m.amount == 0
}

// Add adds two Money values. They must share the same currency.
func (m Money) Add(other Money) (Money, error) {
	if m.currency != other.currency {
		return Money{}, ErrCurrencyMismatch
	}
	return Money{amount: m.amount + other.amount, currency: m.currency}, nil
}

// Subtract subtracts another Money from this one.
func (m Money) Subtract(other Money) (Money, error) {
	if m.currency != other.currency {
		return Money{}, ErrCurrencyMismatch
	}
	result := m.amount - other.amount
	if result < 0 {
		return Money{}, ErrNegativeAmount
	}
	return Money{amount: result, currency: m.currency}, nil
}

// Multiply multiplies the amount by a factor (e.g., quantity).
func (m Money) Multiply(factor int) Money {
	return Money{amount: m.amount * int64(factor), currency: m.currency}
}

// MultiplyDecimal multiplies by a decimal factor (e.g., tax rate 0.11).
func (m Money) MultiplyDecimal(factor float64) Money {
	result := math.Round(float64(m.amount) * factor)
	return Money{amount: int64(result), currency: m.currency}
}

// Percentage calculates a percentage of the money amount.
func (m Money) Percentage(percent float64) Money {
	return m.MultiplyDecimal(percent / 100.0)
}

// GreaterThan returns true if this Money is greater than the other.
func (m Money) GreaterThan(other Money) bool {
	return m.currency == other.currency && m.amount > other.amount
}

// Equals returns true if both amount and currency match.
func (m Money) Equals(other Money) bool {
	return m.amount == other.amount && m.currency == other.currency
}

// String returns a human-readable representation (e.g., "IDR 25000").
func (m Money) String() string {
	return fmt.Sprintf("%s %d", m.currency, m.amount)
}

// FormatIDR formats the amount as Indonesian Rupiah display string.
func (m Money) FormatIDR() string {
	if m.currency != "IDR" {
		return m.String()
	}

	str := fmt.Sprintf("%d", m.amount)
	n := len(str)
	if n <= 3 {
		return fmt.Sprintf("Rp %s", str)
	}

	result := make([]byte, 0, n+(n-1)/3)
	for i, ch := range str {
		if i > 0 && (n-i)%3 == 0 {
			result = append(result, '.')
		}
		result = append(result, byte(ch))
	}
	return fmt.Sprintf("Rp %s", string(result))
}

// MarshalJSON encodes Money as its integer amount in the smallest currency unit.
func (m Money) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.amount)
}

// UnmarshalJSON decodes an integer amount into DefaultCurrency Money.
// Fractional or negative amounts are rejected.
func (m *Money) UnmarshalJSON(data []byte) error {
	var amount int64
	if err := json.Unmarshal(data, &amount); err != nil {
		return fmt.Errorf("money: amount must be an integer: %w", err)
	}
	parsed, err := New(amount, DefaultCurrency)
	if err != nil {
		return err
	}
	*m = parsed
	return nil
}

// Value implements driver.Valuer, persisting the amount as BIGINT.
func (m Money) Value() (driver.Value, error) {
	return m.amount, nil
}

// Scan implements sql.Scanner, reading a BIGINT amount into DefaultCurrency Money.
// A NULL column yields zero Money; use *Money for nullable columns that must stay nil.
func (m *Money) Scan(src any) error {
	var amount int64
	switch v := src.(type) {
	case nil:
		*m = Zero(DefaultCurrency)
		return nil
	case int64:
		amount = v
	case int32:
		amount = int64(v)
	case []byte:
		parsed, err := strconv.ParseInt(string(v), 10, 64)
		if err != nil {
			return fmt.Errorf("money: parse %q: %w", v, err)
		}
		amount = parsed
	case string:
		parsed, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return fmt.Errorf("money: parse %q: %w", v, err)
		}
		amount = parsed
	default:
		return fmt.Errorf("%w: %T", ErrInvalidScanType, src)
	}

	parsed, err := New(amount, DefaultCurrency)
	if err != nil {
		return err
	}
	*m = parsed
	return nil
}
