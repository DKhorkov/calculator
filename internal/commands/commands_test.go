package commands_test

import (
	"testing"

	"github.com/DKhorkov/calculator/internal/commands"
	"github.com/DKhorkov/calculator/internal/operators"
)

func TestIntegerCommands(t *testing.T) {
	t.Parallel()

	available := commands.New[int]()

	for _, tt := range []struct {
		op       operators.Operator
		a, b     int
		do, undo int
	}{
		{operators.Add, 7, 2, 9, 5},
		{operators.Subtract, 7, 2, 5, 9},
		{operators.Multiply, 7, 2, 14, 3},
		{operators.Divide, 7, 2, 3, 14},
		{operators.Add, -3, 2, -1, -5},
		{operators.Subtract, -3, 2, -5, -1},
		{operators.Multiply, -3, 2, -6, -1},
		{operators.Divide, -3, 2, -1, -6},
	} {
		t.Run(string(tt.op), func(t *testing.T) {
			t.Parallel()

			command, ok := available[tt.op]
			if !ok {
				t.Fatalf("command %q is not registered", tt.op)
			}

			if got := command.Do(tt.a, tt.b); got != tt.do {
				t.Errorf("Do(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.do)
			}

			if got := command.Undo(tt.a, tt.b); got != tt.undo {
				t.Errorf("Undo(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.undo)
			}
		})
	}
}

func TestFloatingPointCommands(t *testing.T) {
	t.Parallel()

	available := commands.New[float64]()
	for _, tt := range []struct {
		op   operators.Operator
		want float64
	}{
		{operators.Add, 9.5},
		{operators.Subtract, 5.5},
		{operators.Multiply, 15},
		{operators.Divide, 3.75},
	} {
		command := available[tt.op]
		if got := command.Do(7.5, 2); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.op, got, tt.want)
		}

		if got := command.Undo(tt.want, 2); got != 7.5 {
			t.Errorf("%s: Undo did not restore 7.5: %v", tt.op, got)
		}
	}
}
