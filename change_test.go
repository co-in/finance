package finance_test

import (
	"testing"

	"github.com/co-in/finance"
	"github.com/stretchr/testify/assert"
)

//func TestFloat(t *testing.T) {
//	u2, err := finance.NewUnit(2)
//	assert.NoError(t, err)
//	f := u2.ToFloat(100023)
//	assert.Equal(t, uint64(100023), u2.FromFloat(f))
//
//	u18, err := finance.NewUnit(18)
//	assert.NoError(t, err)
//	f = u18.ToFloat(100023)
//	assert.Equal(t, uint64(100023), u18.FromFloat(f))
//
//	u8, err := finance.NewUnit(8)
//	assert.NoError(t, err)
//	f = u8.ToFloat(18446744073709551615)
//	assert.Equal(t, uint64(18446744073709551615), u8.FromFloat(f))
//}

func Test8(t *testing.T) {
	var v uint64

	u, err := finance.NewUnit(8)
	assert.NoError(t, err)

	assert.Equal(t, "12.34567890", u.Convert(1234567890))
	assert.Equal(t, "0.00000000", u.Convert(0))
	assert.Equal(t, "0.00000001", u.Convert(1))
	assert.Equal(t, "1000.23000000", u.Convert(100023000000))
	assert.Equal(t, "0.33333333", u.Convert(33333333))
	assert.Equal(t, "184467440737.09551615", u.Convert(18446744073709551615))

	assert.Equal(t, uint64(1234567890), backConvert(u, t, 1234567890))
	assert.Equal(t, uint64(0), backConvert(u, t, 0))
	assert.Equal(t, uint64(1), backConvert(u, t, 1))
	assert.Equal(t, uint64(100023000000), backConvert(u, t, 100023000000))
	assert.Equal(t, uint64(18446744073709551615), backConvert(u, t, 18446744073709551615))

	v, err = u.Parse("-0.00000001")
	assert.ErrorContains(t, err, "negative value")

	v, err = u.Parse("hello")
	assert.ErrorContains(t, err, "invalid number format")

	v, err = u.Parse("")
	assert.ErrorContains(t, err, "empty string")

	v, err = u.Parse("184467440737.09551615")
	assert.NoError(t, err)
	assert.Equal(t, uint64(18446744073709551615), v)

	v, err = u.Parse("184467440737.09551616")
	assert.ErrorContains(t, err, "uint64 overflow")

	v, err = u.Parse("9184467440737.09551614")
	assert.ErrorContains(t, err, "uint64 overflow")

	v, err = u.Parse("184467440738")
	assert.ErrorContains(t, err, "uint64 overflow")

	v, err = u.Parse("184467440737.095516141")
	assert.ErrorContains(t, err, "precision overflow")

	v, err = u.Parse("184467440737.09")
	assert.NoError(t, err)
	assert.Equal(t, uint64(18446744073709000000), v)

}

func Test0(t *testing.T) {
	var v uint64
	var err error

	var z finance.Unit
	assert.Equal(t, "0", z.Convert(0))
	assert.Equal(t, "1", z.Convert(1))
	assert.Equal(t, "100023000000", z.Convert(100023000000))
	assert.Equal(t, "18446744073709551615", z.Convert(18446744073709551615))

	v, err = z.Parse("0")
	assert.NoError(t, err)
	assert.Equal(t, uint64(0), v)

	v, err = z.Parse("1")
	assert.NoError(t, err)
	assert.Equal(t, uint64(1), v)

	v, err = z.Parse("100023000000")
	assert.NoError(t, err)
	assert.Equal(t, uint64(100023000000), v)

	v, err = z.Parse("18446744073709551615")
	assert.NoError(t, err)
	assert.Equal(t, uint64(18446744073709551615), v)
}

func Test19(t *testing.T) {
	u, err := finance.NewUnit(19)
	assert.ErrorContains(t, err, "precision too big")

	u, err = finance.NewUnit(18)
	assert.NoError(t, err)
	assert.Equal(t, "18.446744073709551615", u.Convert(18446744073709551615))
}

func backConvert(u finance.Unit, t *testing.T, value uint64) uint64 {
	v, err := u.Parse(u.Convert(value))
	assert.NoError(t, err)

	return v
}
