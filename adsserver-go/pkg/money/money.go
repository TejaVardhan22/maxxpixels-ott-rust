package money

import (
	"database/sql/driver"

	"github.com/shopspring/decimal"
)

// Decimal wraps decimal.Decimal to represent monetary amounts.
type Decimal struct {
	decimal.Decimal
}

var Zero = Decimal{decimal.Zero}

func New(val int64, exp int32) Decimal {
	return Decimal{decimal.New(val, exp)}
}

func FromFloat(f float64) Decimal {
	return Decimal{decimal.NewFromFloat(f)}
}

func FromString(s string) (Decimal, error) {
	d, err := decimal.NewFromString(s)
	if err != nil {
		return Zero, err
	}
	return Decimal{d}, nil
}

func (d Decimal) Add(other Decimal) Decimal {
	return Decimal{d.Decimal.Add(other.Decimal)}
}

func (d Decimal) Sub(other Decimal) Decimal {
	return Decimal{d.Decimal.Sub(other.Decimal)}
}

func (d Decimal) Mul(other Decimal) Decimal {
	return Decimal{d.Decimal.Mul(other.Decimal)}
}

func (d Decimal) Div(other Decimal) Decimal {
	return Decimal{d.Decimal.Div(other.Decimal)}
}

func (d Decimal) LessThan(other Decimal) bool {
	return d.Decimal.LessThan(other.Decimal)
}

func (d Decimal) GreaterThan(other Decimal) bool {
	return d.Decimal.GreaterThan(other.Decimal)
}

func (d Decimal) IsZero() bool {
	return d.Decimal.IsZero()
}

// Scan implements the sql.Scanner interface for database retrieval.
func (d *Decimal) Scan(value interface{}) error {
	var dec decimal.Decimal
	if err := (&dec).Scan(value); err != nil {
		return err
	}
	d.Decimal = dec
	return nil
}

// Value implements the driver.Valuer interface for database storage.
func (d Decimal) Value() (driver.Value, error) {
	return d.Decimal.Value()
}

// MarshalJSON implements JSON marshaling.
func (d Decimal) MarshalJSON() ([]byte, error) {
	return d.Decimal.MarshalJSON()
}

// UnmarshalJSON implements JSON unmarshaling.
func (d *Decimal) UnmarshalJSON(decimalBytes []byte) error {
	var dec decimal.Decimal
	if err := (&dec).UnmarshalJSON(decimalBytes); err != nil {
		return err
	}
	d.Decimal = dec
	return nil
}

func (d Decimal) String() string {
	return d.Decimal.StringFixed(4)
}

func (d Decimal) Display() string {
	return d.Decimal.StringFixed(2)
}
