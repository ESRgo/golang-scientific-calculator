package calc

import (
	"math"
	"strconv"
	"strings"
)

// Format is the notation used to print a result.
type Format string

const (
	Auto  Format = "auto"
	Fixed Format = "fixed"
	Sci   Format = "sci"
)

// FormatResult prints v with the given number of digits after the decimal
// point. Auto drops trailing zeros and uses scientific notation for very large
// or very small values.
func FormatResult(v float64, format Format, precision int) string {
	if v == 0 {
		v = 0 // print negative zero as 0
	}
	switch format {
	case Fixed:
		return strconv.FormatFloat(v, 'f', precision, 64)
	case Sci:
		return strconv.FormatFloat(v, 'e', precision, 64)
	}
	verb := byte('f')
	if a := math.Abs(v); a != 0 && (a < 1e-4 || a >= 1e15) {
		verb = 'e'
	}
	mantissa, exp, hasExp := strings.Cut(strconv.FormatFloat(v, verb, precision, 64), "e")
	if strings.Contains(mantissa, ".") {
		mantissa = strings.TrimRight(strings.TrimRight(mantissa, "0"), ".")
	}
	if hasExp {
		return mantissa + "e" + exp
	}
	if mantissa == "-0" {
		return "0"
	}
	return mantissa
}
