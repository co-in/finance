package finance

import (
	"fmt"
	"math/big"
	"strconv"
)

type Unit struct {
	precision         int
	denominatorBigInt *big.Int

	//denominator       		uint64
	//denominatorFloat  		float64
	//doubleDenominatorFloat	float64
}

// NewUnit creates a new Unit with the specified precision, ensuring the precision does not exceed 18
func NewUnit(precision uint) (Unit, error) {
	if precision > 18 {
		return Unit{}, fmt.Errorf("precision too big")
	}

	denominator := uint64(1)

	for i := uint(0); i < precision; i++ {
		denominator *= 10
	}

	//df := float64(denominator)

	return Unit{
		precision:         int(precision),
		denominatorBigInt: new(big.Int).SetUint64(denominator),

		//denominator:      denominator,
		//denominatorFloat: df,
		//doubleDenominatorFloat: df * df,
	}, nil
}

func (m Unit) Precision() uint32 {
	return uint32(m.precision)
}

// Convert converts the given uint64 amount into a string representation based on the Unit's precision
func (m Unit) Convert(amount uint64) string {
	if m.precision == 0 {
		return strconv.FormatUint(amount, 10)
	}

	r := new(big.Rat).SetFrac(
		new(big.Int).SetUint64(amount),
		m.denominatorBigInt,
	)

	return r.FloatString(m.precision)
}

// Parse converts a string representation of a number into an uint64 based on the Unit's precision
func (m Unit) Parse(value string) (uint64, error) {
	if m.precision == 0 {
		return strconv.ParseUint(value, 10, 64)
	}

	if value == "" {
		return 0, fmt.Errorf("empty string")
	}

	rat, ok := new(big.Rat).SetString(value)
	if !ok {
		return 0, fmt.Errorf("invalid number format")
	}

	if rat.Sign() < 0 {
		return 0, fmt.Errorf("negative value")
	}

	result := new(big.Rat).Mul(rat, new(big.Rat).SetInt(m.denominatorBigInt))

	if !result.IsInt() {
		return 0, fmt.Errorf("precision overflow")
	}

	n := result.Num()
	if !n.IsUint64() {
		return 0, fmt.Errorf("uint64 overflow")
	}

	return n.Uint64(), nil
}

//// FromFloat converts a floating-point number to an integer representation based on the Unit's precision
//func (m Unit) FromFloat(amount float64) uint64 {
//	if m.precision == 0 {
//		return uint64(amount)
//	}
//
//	i, frac := math.Modf(amount)
//
//	return uint64(i)*m.denominatorBigInt.Uint64() + uint64(math.Round(frac*m.doubleDenominatorFloat)/m.denominatorFloat)
//}
//// ToFloat converts the given uint64 amount to a floating-point number using the Unit's denominatorFloat value
//func (m Unit) ToFloat(amount uint64) float64 {
//	if m.precision == 0 {
//		return float64(amount)
//	}
//
//	return float64(amount) / m.denominatorFloat
//}
