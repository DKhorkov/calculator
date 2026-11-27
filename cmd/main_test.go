package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestMainValidInput(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		input string
		want  string
	}{
		{"42\n", "> Result: 42\n"},
		{"(3 + 2) * (2 - (4 * 3))\n", "> Result: -50\n"},
		{"-(3+2)\n", "> Result: -5\n"},
		{"7/2", "> Result: 3.5\n"},
		{"1.5+2.25\n", "> Result: 3.75\n"},
		{"(-1.5 - 2.5 - -10.3) * 3\n", "> Result: 18.9\n"},
		{"1/3\n", "> Result: 0.333\n"},
		{"1.23456\n", "> Result: 1.235\n"},
		{"-1.23456\n", "> Result: -1.235\n"},
		{"-0.0004\n", "> Result: 0\n"},
	} {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()

			var stdout, stderr bytes.Buffer

			run(strings.NewReader(tt.input), &stdout, &stderr)

			if stdout.String() != tt.want || stderr.Len() != 0 {
				t.Fatalf(
					"stdout=%q stderr=%q, want stdout=%q",
					stdout.String(),
					stderr.String(),
					tt.want,
				)
			}
		})
	}
}

func TestMainInvalidInput(t *testing.T) {
	t.Parallel()

	for _, input := range []string{"1+\n", "(1+2\n", "1+a\n", ""} {
		t.Run(input, func(t *testing.T) {
			t.Parallel()

			var stdout, stderr bytes.Buffer

			run(strings.NewReader(input), &stdout, &stderr)

			if stdout.String() != "> " || !strings.Contains(stderr.String(), "Error:") {
				t.Fatalf(
					"stdout=%q stderr=%q: invalid input must only print an error",
					stdout.String(),
					stderr.String(),
				)
			}
		})
	}
}
