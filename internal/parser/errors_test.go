package parser

import (
	"errors"
	"strconv"
	"testing"

	"github.com/DKhorkov/calculator/internal/contracts"
	"github.com/DKhorkov/calculator/internal/operators"
)

func TestErrorCategories(t *testing.T) {
	t.Parallel()

	p := newTestParser[int8](t)

	for _, tt := range []struct {
		input string
		want  error
	}{
		{input: "1+a", want: ErrInvalidCharacter},
		{input: "1+", want: ErrInvalidExpression},
		{input: "128", want: ErrInvalidExpression},
	} {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()

			_, err := p.Parse(tt.input)
			if !errors.Is(err, tt.want) {
				t.Fatalf("Parse(%q) = %v, want error category %v", tt.input, err, tt.want)
			}
		})
	}

	_, err := New[int](map[operators.Operator]contracts.Command[int]{"": nil})
	if !errors.Is(err, ErrInvalidOperator) {
		t.Errorf("New = %v, want ErrInvalidOperator", err)
	}

	_, err = p.Parse("128")
	if !errors.Is(err, strconv.ErrRange) {
		t.Errorf("Parse(128) = %v, want the underlying range error", err)
	}
}
