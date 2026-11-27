// Package round содержит функции округления чисел.
package round

import "math"

// Float64 округляет число до precision знаков после десятичной точки.
// Половинные значения округляются от нуля, нулевой результат нормализуется до +0.
// Отрицательная точность задаёт округление разрядов целой части.
func Float64(value float64, precision int) float64 {
	if value == 0 {
		return 0
	}

	if math.IsNaN(value) || math.IsInf(value, 0) {
		return value
	}

	factor := math.Pow10(precision)
	if factor == 0 {
		return 0
	}

	step := math.Pow10(-precision)
	if step == 0 || math.Abs(value-math.Nextafter(value, 0)) > step {
		return value
	}

	var result float64

	if precision < 0 || math.IsInf(factor, 0) {
		result = math.Round(value/step) * step
	} else {
		result = math.Round(value*factor) / factor
	}

	if result == 0 {
		return 0
	}

	return result
}
