package parser

import (
	"errors"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/DKhorkov/calculator/internal/commands"
	"github.com/DKhorkov/calculator/internal/contracts"
	"github.com/DKhorkov/calculator/internal/expression"
	"github.com/DKhorkov/calculator/internal/operators"
)

func newTestParser[T contracts.Number](t *testing.T) *Parser[T] {
	t.Helper()

	p, err := New[T](commands.New[T]())
	if err != nil {
		t.Fatal(err)
	}

	return p
}

func number[T contracts.Number](value T) contracts.Expression[T] {
	return expression.New[T](nil, nil, operators.Add, &value)
}

func binary[T contracts.Number](
	op operators.Operator,
	left, right contracts.Expression[T],
) contracts.Expression[T] {
	return expression.New[T](left, right, op, nil)
}

func TestParseTree(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input string
		want  contracts.Expression[int]
	}{
		{"42", number(42)},
		{"00012", number(12)},
		{"3+2", binary(operators.Add, number(3), number(2))},
		{
			"3+2*4",
			binary(operators.Add, number(3), binary(operators.Multiply, number(2), number(4))),
		},
		{
			"(3+2)*4",
			binary(operators.Multiply, binary(operators.Add, number(3), number(2)), number(4)),
		},
		{
			"8-3-2",
			binary(operators.Subtract, binary(operators.Subtract, number(8), number(3)), number(2)),
		},
		{
			"16/4/2",
			binary(operators.Divide, binary(operators.Divide, number(16), number(4)), number(2)),
		},
		{
			"8/2*3",
			binary(operators.Multiply, binary(operators.Divide, number(8), number(2)), number(3)),
		},
		{
			"(3 + 2) * (2 - ( 4 * 3     ))",
			binary(
				operators.Multiply,
				binary(operators.Add, number(3), number(2)),
				binary(
					operators.Subtract,
					number(2),
					binary(operators.Multiply, number(4), number(3)),
				),
			),
		},
		{"\t( 1\n2 +\u00a03 )\r\n", binary(operators.Add, number(12), number(3))},
		{"(((7)))", number(7)},
		{"-3", number(-3)},
		{"+3", number(3)},
		{"2*-3", binary(operators.Multiply, number(2), number(-3))},
		{"-2*3", binary(operators.Multiply, number(-2), number(3))},
		{"1--2", binary(operators.Subtract, number(1), number(-2))},
		{"--3", binary(operators.Subtract, number(0), number(-3))},
		{
			"-(2+3)",
			binary(operators.Subtract, number(0), binary(operators.Add, number(2), number(3))),
		},
		{"+(2+3)", binary(operators.Add, number(2), number(3))},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()

			got, err := newTestParser[int](t).Parse(tt.input)
			if err != nil {
				t.Fatalf("Parse(%q): %v", tt.input, err)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Parse(%q) produced an incorrect expression tree", tt.input)
			}
		})
	}
}

func TestParseRejectsInvalidInput(t *testing.T) {
	t.Parallel()

	for _, input := range []string{
		"", " \n\t", "()", "(())", "(", ")", ")(", "(1+2", "1+2)",
		"(3+2)*(2-(4*3)", "1+", "*2", "/2", "1**2", "1//2", "1+*2",
		"2(3+4)", "(2)3", "(1)(2)", "1+(2*)", "-", "+", "1+-",
		"1+a", "1.5", "1,5", "1e3", "0x10", "1_000", "2^3", "２+3",
		"1;2", "1\x002", "1\xff2",
	} {
		t.Run(input, func(t *testing.T) {
			t.Parallel()

			got, err := newTestParser[int](t).Parse(input)
			if err == nil || got != nil {
				t.Fatalf("Parse(%q) = (%v, %v), want (nil, error)", input, got, err)
			}
		})
	}
}

func TestParseValidatesCharactersBeforeSyntax(t *testing.T) {
	t.Parallel()

	_, err := newTestParser[int](t).Parse(") + a")
	if err == nil || !strings.Contains(err.Error(), "invalid character") {
		t.Fatalf("got %v, want an invalid character error before the bracket error", err)
	}
}

func assertNumber[T contracts.Number](t *testing.T, input string, want T) {
	t.Helper()

	got, err := newTestParser[T](t).Parse(input)
	if err != nil {
		t.Fatalf("Parse[%T](%q): %v", want, input, err)
	}

	if got.Value() == nil || *got.Value() != want || got.Operator() != operators.Add {
		t.Errorf("Parse[%T](%q) did not produce the expected numeric leaf %v", want, input, want)
	}
}

func TestParseNumberTypes(t *testing.T) {
	t.Parallel()

	type namedInt int16

	type namedUint uint32

	type namedFloat float64

	assertNumber(t, "123", int(123))
	assertNumber(t, "-128", int8(-128))
	assertNumber(t, "32767", int16(32767))
	assertNumber(t, "-2147483648", int32(-2147483648))
	assertNumber(t, "-9223372036854775808", int64(-9223372036854775808))
	assertNumber(t, "9223372036854775807", int64(9223372036854775807))
	assertNumber(t, "123", uint(123))
	assertNumber(t, "255", uint8(255))
	assertNumber(t, "65535", uint16(65535))
	assertNumber(t, "4294967295", uint32(4294967295))
	assertNumber(t, "18446744073709551615", uint64(18446744073709551615))
	assertNumber(t, "123", uintptr(123))
	assertNumber(t, "123", float32(123))
	assertNumber(t, "-123", float64(-123))
	assertNumber(t, "-123", namedInt(-123))
	assertNumber(t, "123", namedUint(123))
	assertNumber(t, "-123", namedFloat(-123))
}

func assertNumberError[T contracts.Number](t *testing.T, input string) {
	t.Helper()

	if got, err := newTestParser[T](
		t,
	).Parse(input); got != nil ||
		!errors.Is(err, strconv.ErrRange) {
		t.Errorf("Parse(%q) = (%v, %v), want (nil, overflow error)", input, got, err)
	}
}

func TestParseRejectsNumberOverflow(t *testing.T) {
	t.Parallel()

	assertNumberError[int8](t, "128")
	assertNumberError[int8](t, "-129")
	assertNumberError[uint8](t, "256")
	assertNumberError[int64](t, "9223372036854775808")
	assertNumberError[int64](t, "-9223372036854775809")
	assertNumberError[uint64](t, "18446744073709551616")
	assertNumberError[float32](t, strings.Repeat("9", 40))
	assertNumberError[float64](t, strings.Repeat("9", 310))
}

func TestParseUnsignedUnaryMinus(t *testing.T) {
	t.Parallel()

	got, err := newTestParser[uint8](t).Parse("-1")

	want := binary(operators.Subtract, number(uint8(0)), number(uint8(1)))
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Parse(-1) = (%v, %v), want subtraction from unsigned zero", got, err)
	}
}

func TestParseCanBeReused(t *testing.T) {
	t.Parallel()

	p := newTestParser[int](t)
	if _, err := p.Parse("1+"); err == nil {
		t.Fatal("expected syntax error")
	}

	for _, input := range []string{"1+2", "4*5", "7"} {
		got, err := p.Parse(input)
		if err != nil || got == nil {
			t.Errorf("Parse(%q) after a failed parse = (%v, %v)", input, got, err)
		}
	}
}
