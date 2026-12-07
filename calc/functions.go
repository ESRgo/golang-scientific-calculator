package calc

import (
	"fmt"
	"math"
)

type function struct {
	arity int
	eval  func(args []float64, angle Angle) (float64, error)
}

// within wraps a one-argument function that is defined where ok returns true.
func within(f func(float64) float64, ok func(float64) bool) function {
	return function{1, func(a []float64, _ Angle) (float64, error) {
		if !ok(a[0]) {
			return 0, errDomain
		}
		return f(a[0]), nil
	}}
}

// inverse wraps an inverse trigonometric function, which returns an angle.
func inverse(f func(float64) float64, ok func(float64) bool) function {
	return function{1, func(a []float64, angle Angle) (float64, error) {
		if !ok(a[0]) {
			return 0, errDomain
		}
		v := f(a[0])
		if angle == Deg {
			v *= 180 / math.Pi
		}
		return v, nil
	}}
}

func anyReal(float64) bool       { return true }
func positive(x float64) bool    { return x > 0 }
func unitRange(x float64) bool   { return x >= -1 && x <= 1 }
func isInteger(x float64) bool   { return x == math.Trunc(x) }
func factRange(n float64) bool   { return n >= 0 && n <= 170 && isInteger(n) }
func nonNegative(x float64) bool { return x >= 0 }

var functions = map[string]function{
	"sin": {1, func(a []float64, angle Angle) (float64, error) {
		s, _ := sincos(a[0], angle)
		return s, nil
	}},
	"cos": {1, func(a []float64, angle Angle) (float64, error) {
		_, c := sincos(a[0], angle)
		return c, nil
	}},
	"tan": {1, func(a []float64, angle Angle) (float64, error) {
		s, c := sincos(a[0], angle)
		// Multiples of pi/2 are not exact in float64, so cos is not exactly 0.
		if math.Abs(c) < 1e-15 {
			return 0, errDomain
		}
		return s / c, nil
	}},
	"asin":  inverse(math.Asin, unitRange),
	"acos":  inverse(math.Acos, unitRange),
	"atan":  inverse(math.Atan, anyReal),
	"sinh":  within(math.Sinh, anyReal),
	"cosh":  within(math.Cosh, anyReal),
	"tanh":  within(math.Tanh, anyReal),
	"exp":   within(math.Exp, anyReal),
	"ln":    within(math.Log, positive),
	"log10": within(math.Log10, positive),
	"sqrt":  within(math.Sqrt, nonNegative),
	"abs":   within(math.Abs, anyReal),
	"fact":  within(fact, factRange),
	"log": {2, func(a []float64, _ Angle) (float64, error) {
		x, b := a[0], a[1]
		if x <= 0 || b <= 0 || b == 1 {
			return 0, errDomain
		}
		switch b {
		case 2:
			return math.Log2(x), nil
		case 10:
			return math.Log10(x), nil
		}
		return math.Log(x) / math.Log(b), nil
	}},
	"pow": {2, func(a []float64, _ Angle) (float64, error) {
		return pow(a[0], a[1])
	}},
}

func call(name string, args []float64, angle Angle) (float64, error) {
	f, ok := functions[name]
	if !ok {
		return 0, fmt.Errorf("unknown function %q", name)
	}
	if len(args) != f.arity {
		return 0, fmt.Errorf("%s: want %d argument(s), got %d", name, f.arity, len(args))
	}
	v, err := f.eval(args, angle)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	return v, nil
}

// sincos is exact for multiples of 90 degrees.
func sincos(x float64, angle Angle) (sin, cos float64) {
	if angle != Deg {
		return math.Sincos(x)
	}
	x = math.Mod(x, 360)
	if x < 0 {
		x += 360
	}
	switch x {
	case 0, 360:
		return 0, 1
	case 90:
		return 1, 0
	case 180:
		return 0, -1
	case 270:
		return -1, 0
	}
	return math.Sincos(x * math.Pi / 180)
}

func pow(x, y float64) (float64, error) {
	if x == 0 && y <= 0 || x < 0 && !isInteger(y) {
		return 0, errDomain
	}
	return math.Pow(x, y), nil
}

func fact(n float64) float64 {
	v := 1.0
	for i := 2.0; i <= n; i++ {
		v *= i
	}
	return v
}
