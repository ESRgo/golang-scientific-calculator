# golang-scientific-calculator

A scientific calculator for the command line, written in Go.

## Build

```sh
git clone https://github.com/ESRgo/golang-scientific-calculator.git
cd golang-scientific-calculator
go build -o calculator .
```

## Use

```sh
./calculator '2 * sqrt(16) + 1'         # 9
./calculator -angle deg 'sin(30)'       # 0.5
./calculator -format sci -precision 2 'fact(20)'   # 2.43e+18
./calculator -- '-2^2'                  # -4 (use -- before a leading minus)
```

Without an expression, it reads one per line from standard input.

Operators are `+ - * / ^` and parentheses. See [parameters.md](parameters.md)
for all settings, functions and constants.

## Test

```sh
go test ./...
```
