package calculator_test

import (
	"testing"

	"github.com/DKhorkov/calculator/internal/calculator"
	"github.com/DKhorkov/calculator/internal/commands"
	"github.com/DKhorkov/calculator/internal/parser"
)

func TestExecutePowerAndUnaryPrecedence(t *testing.T) {
	t.Parallel()

	available := commands.New[float64]()

	pars, err := parser.New[float64](available)
	if err != nil {
		t.Fatal(err)
	}

	calc := calculator.New[float64](available, pars)

	for _, tt := range []struct {
		input string
		want  float64
	}{
		{"-25 ^ 2", 625},
		{"(-25)^2", 625},
		{"-(25^2)", -625},
		{"-25^3", -15625},
		{"2^3^2", 512},
		{"-2^2^3", 256},
		{"-25^2^0", -25},
		{"2^-3", 0.125},
		{"2^-3^2", 512},
		{"-(2+3)^2", 25},
		{"-.5^2", 0.25},
		{"-(.5)^2", 0.25},
		{"--2^2", 4},
		{"-+2^2", 4},
		{"+-2^2", 4},
		{"2*-3^2", 18},
		{"-2*3^2", -18},
		{"3--25^2", -622},
	} {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()

			if got, err := calc.Execute(tt.input); err != nil || got != tt.want {
				t.Errorf("Execute(%q) = (%v, %v), want %v", tt.input, got, err, tt.want)
			}
		})
	}
}
