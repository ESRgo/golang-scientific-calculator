# Parameters

Settings are command-line flags, for example `-angle deg`.

## Settings

| Parameter   | Type   | Default | Values                | Description                        |
|-------------|--------|---------|-----------------------|------------------------------------|
| `angle`     | string | `rad`   | `rad`, `deg`          | Unit for trigonometric functions   |
| `precision` | int    | `10`    | `0` to `15`           | Digits after the decimal point     |
| `format`    | string | `auto`  | `auto`, `fixed`, `sci`| Output notation                    |

## Functions

| Function                   | Parameters       | Domain                                   |
|----------------------------|------------------|------------------------------------------|
| `sin(x)`, `cos(x)`         | `x`: angle       | all reals                                |
| `tan(x)`                   | `x`: angle       | `x` ≠ π/2 + kπ (90° + k·180°)            |
| `asin(x)`, `acos(x)`       | `x`: number      | -1 ≤ `x` ≤ 1                             |
| `atan(x)`                  | `x`: number      | all reals                                |
| `sinh(x)`, `cosh(x)`, `tanh(x)` | `x`: number | all reals                                |
| `exp(x)`                   | `x`: number      | all reals                                |
| `ln(x)`, `log10(x)`        | `x`: number      | `x` > 0                                  |
| `log(x, b)`                | `x`: number, `b`: base | `x` > 0, `b` > 0, `b` ≠ 1          |
| `sqrt(x)`                  | `x`: number      | `x` ≥ 0                                  |
| `pow(x, y)`                | `x`: base, `y`: exponent | `x` > 0; `x` = 0 if `y` > 0; `x` < 0 if `y` is an integer |
| `abs(x)`                   | `x`: number      | all reals                                |
| `fact(n)`                  | `n`: integer     | 0 ≤ `n` ≤ 170 (`float64` limit)          |

`asin`, `acos` and `atan` return an angle in the unit set by `angle`.

## Constants

| Name | Value             |
|------|-------------------|
| `pi` | 3.141592653589793 |
| `e`  | 2.718281828459045 |
