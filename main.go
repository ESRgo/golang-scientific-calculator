// Command golang-scientific-calculator evaluates scientific expressions given
// as arguments, or one per line on standard input.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/ESRgo/golang-scientific-calculator/calc"
)

func main() {
	angle := flag.String("angle", "rad", "angle unit: rad or deg")
	precision := flag.Int("precision", 10, "digits after the decimal point, 0 to 15")
	format := flag.String("format", "auto", "output notation: auto, fixed or sci")
	flag.Parse()

	a, f := calc.Angle(*angle), calc.Format(*format)
	switch {
	case a != calc.Rad && a != calc.Deg:
		usageError("angle must be rad or deg")
	case f != calc.Auto && f != calc.Fixed && f != calc.Sci:
		usageError("format must be auto, fixed or sci")
	case *precision < 0 || *precision > 15:
		usageError("precision must be between 0 and 15")
	}

	run := func(expr string) bool {
		v, err := calc.Eval(expr, a)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return false
		}
		fmt.Println(calc.FormatResult(v, f, *precision))
		return true
	}

	ok := true
	if flag.NArg() > 0 {
		ok = run(strings.Join(flag.Args(), " "))
	} else {
		in := bufio.NewScanner(os.Stdin)
		for in.Scan() {
			if line := strings.TrimSpace(in.Text()); line != "" {
				ok = run(line) && ok
			}
		}
		if err := in.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			ok = false
		}
	}
	if !ok {
		os.Exit(1)
	}
}

func usageError(msg string) {
	fmt.Fprintln(os.Stderr, "error:", msg)
	os.Exit(2)
}
