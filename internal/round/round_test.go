package round_test

import (
	"math"
	"testing"

	"github.com/DKhorkov/calculator/internal/round"
)

func TestFloat64(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name      string
		value     float64
		precision int
		want      float64
	}{
		{name: "floating point tail", value: 18.900000000000002, precision: 3, want: 18.9},
		{name: "fraction", value: 1.23456, precision: 3, want: 1.235},
		{name: "negative fraction", value: -1.23456, precision: 3, want: -1.235},
		{name: "positive midpoint", value: 1.25, precision: 1, want: 1.3},
		{name: "negative midpoint", value: -1.25, precision: 1, want: -1.3},
		{name: "integer", value: 100, precision: 0, want: 100},
		{name: "integer with fractional places", value: 100, precision: 3, want: 100},
		{name: "round to integer", value: 1.75, precision: 0, want: 2},
		{name: "round carry", value: 9.999, precision: 2, want: 10},
		{name: "zero", value: 0, precision: 3, want: 0},
		{name: "negative zero", value: math.Copysign(0, -1), precision: 3, want: 0},
		{name: "rounded negative zero", value: -0.0004, precision: 3, want: 0},
		{name: "large integer", value: 1234567890123456, precision: 3, want: 1234567890123456},
		{name: "maximum value", value: math.MaxFloat64, precision: 3, want: math.MaxFloat64},
		{name: "large fraction", value: 12345678901234.5, precision: 3, want: 12345678901234.5},
		{name: "subnormal fraction", value: 1.4e-310, precision: 310, want: 1e-310},
		{name: "very fine precision", value: 1.23456, precision: 400, want: 1.23456},
		{name: "very coarse precision", value: 123, precision: -400, want: 0},
		{name: "small fraction", value: 0.000000000001, precision: 12, want: 0.000000000001},
		{name: "round to tens", value: 1234.56, precision: -1, want: 1230},
		{name: "coarse midpoint", value: 5e307, precision: -308, want: 1e308},
		{name: "coarse negative midpoint", value: -5e307, precision: -308, want: -1e308},
		{name: "positive infinity", value: math.Inf(1), precision: 3, want: math.Inf(1)},
		{name: "negative infinity", value: math.Inf(-1), precision: 3, want: math.Inf(-1)},
		{name: "not a number", value: math.NaN(), precision: 3, want: math.NaN()},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := round.Float64(tt.value, tt.precision)
			if math.IsNaN(tt.want) {
				if !math.IsNaN(got) {
					t.Errorf("Float64(NaN, %d) = %v, want NaN", tt.precision, got)
				}

				return
			}

			if got != tt.want {
				t.Errorf("Float64(%v, %d) = %v, want %v", tt.value, tt.precision, got, tt.want)
			}

			if got == 0 && math.Signbit(got) {
				t.Error("rounded zero must not retain a negative sign")
			}
		})
	}
}
