package parser

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/DKhorkov/calculator/internal/contracts"
	"github.com/DKhorkov/calculator/internal/operators"
)

func TestParseDecimalNumbers(t *testing.T) {
	t.Parallel()

	type namedFloat float64

	assertNumber(t, "1.25", float64(1.25))
	assertNumber(t, ".5", float64(0.5))
	assertNumber(t, "5.", float64(5))
	assertNumber(t, "-0.25", float64(-0.25))
	assertNumber(t, "-.5", float64(-0.5))
	assertNumber(t, "1.25", float32(1.25))
	assertNumber(t, ".5", float32(0.5))
	assertNumber(t, "5.", float32(5))
	assertNumber(t, "-.25", namedFloat(-0.25))
}

func TestParseDecimalTree(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		input string
		want  contracts.Expression[float64]
	}{
		{
			input: "1.5+2.25*4",
			want: binary(operators.Add, number(1.5),
				binary(operators.Multiply, number(2.25), number(float64(4)))),
		},
		{
			input: "-(.5+1.25)",
			want: binary(operators.Subtract, number(float64(0)),
				binary(operators.Add, number(0.5), number(1.25))),
		},
		{
			input: "1.5--.25",
			want:  binary(operators.Subtract, number(1.5), number(-0.25)),
		},
		{
			input: "1 . 2 5 + . 5",
			want:  binary(operators.Add, number(1.25), number(0.5)),
		},
	} {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()

			got, err := newTestParser[float64](t).Parse(tt.input)
			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Parse(%q) = (%v, %v), want the expected decimal tree", tt.input, got, err)
			}
		})
	}
}

func TestParseRejectsMalformedDecimals(t *testing.T) {
	t.Parallel()

	p := newTestParser[float64](t)

	for _, input := range []string{".", "..", "1..5", "1.2.3", "..5", "1.5.", "+.", "-.", "(.5)(.25)"} {
		t.Run(input, func(t *testing.T) {
			t.Parallel()

			got, err := p.Parse(input)
			if got != nil || !errors.Is(err, ErrInvalidExpression) {
				t.Fatalf("Parse(%q) = (%v, %v), want (nil, ErrInvalidExpression)", input, got, err)
			}
		})
	}
}

func TestParseIntegersRejectDecimalNotation(t *testing.T) {
	t.Parallel()

	ints := newTestParser[int](t)
	unsigned := newTestParser[uint](t)

	for _, input := range []string{"1.5", ".5", "5.", "5.0"} {
		t.Run(input, func(t *testing.T) {
			t.Parallel()

			if got, err := ints.Parse(input); got != nil || !errors.Is(err, ErrInvalidExpression) {
				t.Errorf(
					"integer Parse(%q) = (%v, %v), want a number format error",
					input,
					got,
					err,
				)
			}

			if got, err := unsigned.Parse(
				input,
			); got != nil ||
				!errors.Is(err, ErrInvalidExpression) {
				t.Errorf(
					"unsigned Parse(%q) = (%v, %v), want a number format error",
					input,
					got,
					err,
				)
			}
		})
	}
}

func TestParseRejectsUnsupportedFloatNotation(t *testing.T) {
	t.Parallel()

	p := newTestParser[float64](t)

	for _, input := range []string{"1,5", "1e2", "1E2", "NaN", "Inf"} {
		t.Run(input, func(t *testing.T) {
			t.Parallel()

			if got, err := p.Parse(input); got != nil || !errors.Is(err, ErrInvalidCharacter) {
				t.Errorf("Parse(%q) = (%v, %v), want an invalid character error", input, got, err)
			}
		})
	}
}

func TestParseRejectsDecimalOverflow(t *testing.T) {
	t.Parallel()

	assertNumberError[float32](t, strings.Repeat("9", 40)+".5")
	assertNumberError[float64](t, strings.Repeat("9", 310)+".5")
}

func TestNewReservesDecimalPoint(t *testing.T) {
	t.Parallel()

	for _, symbol := range []operators.Operator{".", "..", ".*"} {
		t.Run(string(symbol), func(t *testing.T) {
			t.Parallel()

			got, err := New[float64](map[operators.Operator]contracts.Command[float64]{symbol: nil})
			if got != nil || !errors.Is(err, ErrInvalidOperator) {
				t.Errorf("New(%q) = (%v, %v), want an invalid operator error", symbol, got, err)
			}
		})
	}
}
