package parser

import (
	"reflect"
	"testing"

	"github.com/DKhorkov/calculator/internal/contracts"
	"github.com/DKhorkov/calculator/internal/operators"
)

func TestParsePowerAndUnaryPrecedence(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		input string
		want  contracts.Expression[int]
	}{
		{"-25 ^ 2", binary(operators.Power, number(-25), number(2))},
		{"(-25)^2", binary(operators.Power, number(-25), number(2))},
		{"-(25^2)", binary(operators.Subtract, number(0), binary(operators.Power, number(25), number(2)))},
		{
			"-(2+3)^2",
			binary(operators.Power, binary(operators.Subtract, number(0), binary(operators.Add, number(2), number(3))), number(2)),
		},
		{"2^3^2", binary(operators.Power, number(2), binary(operators.Power, number(3), number(2)))},
		{"-2^2^3", binary(operators.Power, number(-2), binary(operators.Power, number(2), number(3)))},
		{"2^-3^2", binary(operators.Power, number(2), binary(operators.Power, number(-3), number(2)))},
		{"--2^2", binary(operators.Power, binary(operators.Subtract, number(0), number(-2)), number(2))},
		{"-+2^2", binary(operators.Power, binary(operators.Subtract, number(0), number(2)), number(2))},
		{"+-2^2", binary(operators.Power, number(-2), number(2))},
		{"2*-3^2", binary(operators.Multiply, number(2), binary(operators.Power, number(-3), number(2)))},
		{"-2*3^2", binary(operators.Multiply, number(-2), binary(operators.Power, number(3), number(2)))},
	} {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()

			got, err := newTestParser[int](t).Parse(tt.input)
			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Parse(%q) = (%v, %v), want unary signs before powers", tt.input, got, err)
			}
		})
	}
}

func TestParsePowerWithMinimumSignedBase(t *testing.T) {
	t.Parallel()

	got, err := newTestParser[int8](t).Parse("-128^1")

	want := binary(operators.Power, number(int8(-128)), number(int8(1)))
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Parse(-128^1) = (%v, %v), want a signed base without overflow", got, err)
	}
}
