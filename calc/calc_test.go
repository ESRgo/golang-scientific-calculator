package calc

import (
	"math"
	"testing"
)

func TestEval(t *testing.T) {
	tests := []struct {
		expr  string
		angle Angle
		want  float64
	}{
		{"1 + 2 * 3", Rad, 7},
		{"(1 + 2) * 3", Rad, 9},
		{"10 - 4 - 3", Rad, 3},
		{"8 / 4 / 2", Rad, 1},
		{"-2^2", Rad, -4},
		{"(-2)^2", Rad, 4},
		{"2^3^2", Rad, 512},
		{"2^-1", Rad, 0.5},
		{"2 * -3", Rad, -6},
		{"1.5e3 + .5", Rad, 1500.5},
		{"2*e", Rad, 2 * math.E},
		{"sin(pi/2)", Rad, 1},
		{"sin(30)", Deg, 0.5},
		{"sin(180)", Deg, 0},
		{"cos(-90)", Deg, 0},
		{"tan(45)", Deg, 1},
		{"asin(1)", Deg, 90},
		{"acos(0)", Rad, math.Pi / 2},
		{"atan(1)", Deg, 45},
		{"sinh(0) + cosh(0) + tanh(0)", Rad, 1},
		{"ln(exp(2))", Rad, 2},
		{"log10(1000)", Rad, 3},
		{"log(8, 2)", Rad, 3},
		{"log(81, 3)", Rad, 4},
		{"sqrt(abs(-16))", Rad, 4},
		{"pow(-2, 3)", Rad, -8},
		{"fact(0) + fact(5)", Rad, 121},
	}
	for _, tt := range tests {
		got, err := Eval(tt.expr, tt.angle)
		if err != nil || math.Abs(got-tt.want) > 1e-12 {
			t.Errorf("Eval(%q, %s) = %v, %v; want %v", tt.expr, tt.angle, got, err, tt.want)
		}
	}
}

func TestEvalErrors(t *testing.T) {
	for _, expr := range []string{
		"", "1 +", "(1", "1)", "1 2", "2 $ 3", "é", "foo", "foo(1)", "sin()", "sin(1, 2)", "sin(1,)",
		"1/0", "1e999", "exp(1000)", "1e308*10", "tan(pi/2)", "asin(2)", "acos(-2)", "ln(0)", "log10(-1)",
		"log(2, 1)", "sqrt(-1)", "0^0", "0^-1", "(-8)^0.5", "fact(-1)", "fact(1.5)", "fact(171)",
	} {
		if got, err := Eval(expr, Rad); err == nil {
			t.Errorf("Eval(%q) = %v; want error", expr, got)
		}
	}
	if got, err := Eval("tan(90)", Deg); err == nil {
		t.Errorf("tan(90 deg) = %v; want error", got)
	}
}

func TestFormatResult(t *testing.T) {
	tests := []struct {
		v         float64
		format    Format
		precision int
		want      string
	}{
		{0.1 + 0.2, Auto, 10, "0.3"},
		{100, Auto, 0, "100"},
		{-0.2, Auto, 0, "0"},
		{math.Copysign(0, -1), Fixed, 1, "0.0"},
		{1e20, Auto, 10, "1e+20"},
		{0.0000125, Auto, 10, "1.25e-05"},
		{2, Fixed, 3, "2.000"},
		{1234, Sci, 2, "1.23e+03"},
	}
	for _, tt := range tests {
		if got := FormatResult(tt.v, tt.format, tt.precision); got != tt.want {
			t.Errorf("FormatResult(%v, %s, %d) = %q; want %q", tt.v, tt.format, tt.precision, got, tt.want)
		}
	}
}
