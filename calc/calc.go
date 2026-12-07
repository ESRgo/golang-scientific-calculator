// Package calc parses and evaluates scientific calculator expressions.
package calc

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Angle is the unit used by trigonometric functions.
type Angle string

const (
	Rad Angle = "rad"
	Deg Angle = "deg"
)

var (
	numberRE = regexp.MustCompile(`^(?:[0-9]+\.?[0-9]*|\.[0-9]+)(?:[eE][+-]?[0-9]+)?`)
	nameRE   = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9]*`)

	errDomain = errors.New("argument outside domain")
)

var constants = map[string]float64{"pi": math.Pi, "e": math.E}

// Eval evaluates an expression such as "2 * sin(pi / 6) ^ 2".
func Eval(expr string, angle Angle) (float64, error) {
	p := &parser{rest: expr, angle: angle}
	v, err := p.sum()
	if err != nil {
		return 0, err
	}
	if p.peek() != 0 {
		return 0, p.unexpected()
	}
	return v, nil
}

// parser is a recursive descent parser that evaluates as it goes.
type parser struct {
	rest  string
	angle Angle
}

// peek skips whitespace and returns the next byte, or 0 at the end.
func (p *parser) peek() byte {
	p.rest = strings.TrimSpace(p.rest)
	if p.rest == "" {
		return 0
	}
	return p.rest[0]
}

func (p *parser) accept(c byte) bool {
	if p.peek() != c {
		return false
	}
	p.rest = p.rest[1:]
	return true
}

func (p *parser) unexpected() error {
	if p.peek() == 0 {
		return errors.New("unexpected end of expression")
	}
	return fmt.Errorf("unexpected %q", []rune(p.rest)[0])
}

// sum = product { ("+" | "-") product }
func (p *parser) sum() (float64, error) {
	v, err := p.product()
	for err == nil {
		var r float64
		switch {
		case p.accept('+'):
			r, err = p.product()
			v += r
		case p.accept('-'):
			r, err = p.product()
			v -= r
		default:
			return v, nil
		}
		if err == nil {
			v, err = finite(v)
		}
	}
	return 0, err
}

// product = unary { ("*" | "/") unary }
func (p *parser) product() (float64, error) {
	v, err := p.unary()
	for err == nil {
		var r float64
		switch {
		case p.accept('*'):
			r, err = p.unary()
			v *= r
		case p.accept('/'):
			r, err = p.unary()
			if err == nil && r == 0 {
				err = errors.New("division by zero")
			}
			v /= r
		default:
			return v, nil
		}
		if err == nil {
			v, err = finite(v)
		}
	}
	return 0, err
}

// unary = ("+" | "-") unary | power
func (p *parser) unary() (float64, error) {
	if p.accept('-') {
		v, err := p.unary()
		return -v, err
	}
	if p.accept('+') {
		return p.unary()
	}
	return p.power()
}

// power = primary [ "^" unary ]
//
// It is right-associative and binds tighter than unary minus: -2^2 is -4.
func (p *parser) power() (float64, error) {
	base, err := p.primary()
	if err != nil || !p.accept('^') {
		return base, err
	}
	exp, err := p.unary()
	if err != nil {
		return 0, err
	}
	v, err := pow(base, exp)
	if err != nil {
		return 0, fmt.Errorf("power: %w", err)
	}
	return finite(v)
}

// primary = number | constant | name "(" args ")" | "(" sum ")"
func (p *parser) primary() (float64, error) {
	if p.accept('(') {
		v, err := p.sum()
		if err == nil && !p.accept(')') {
			err = p.unexpected()
		}
		return v, err
	}
	if s := numberRE.FindString(p.rest); s != "" {
		p.rest = p.rest[len(s):]
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return 0, fmt.Errorf("number out of range: %s", s)
		}
		return v, nil
	}
	name := nameRE.FindString(p.rest)
	if name == "" {
		return 0, p.unexpected()
	}
	p.rest = p.rest[len(name):]
	if !p.accept('(') {
		if v, ok := constants[name]; ok {
			return v, nil
		}
		return 0, fmt.Errorf("unknown constant %q", name)
	}
	var args []float64
	if !p.accept(')') {
		for {
			v, err := p.sum()
			if err != nil {
				return 0, err
			}
			args = append(args, v)
			if p.accept(')') {
				break
			}
			if !p.accept(',') {
				return 0, p.unexpected()
			}
		}
	}
	v, err := call(name, args, p.angle)
	if err != nil {
		return 0, err
	}
	return finite(v)
}

func finite(v float64) (float64, error) {
	if math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, errors.New("result out of range")
	}
	return v, nil
}
