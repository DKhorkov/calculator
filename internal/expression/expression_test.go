package expression_test

import (
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/DKhorkov/calculator/internal/expression"
	"github.com/DKhorkov/calculator/internal/operators"
	mockcommand "github.com/DKhorkov/calculator/mocks/command"
	mockexpression "github.com/DKhorkov/calculator/mocks/expression"
)

func leaf(value int) *expression.Expression[int] {
	return expression.New[int](nil, nil, operators.Add, &value)
}

func TestEvaluateUsesCommandAndCachesResult(t *testing.T) {
	t.Parallel()

	command := mockcommand.NewMockCommand[int](gomock.NewController(t))
	command.EXPECT().Do(8, 3).Return(5).Times(1)

	exp := expression.New[int](leaf(8), leaf(3), operators.Subtract, nil)
	exp.Evaluate(command)

	if exp.Value() == nil || *exp.Value() != 5 {
		t.Fatal("command result was not stored")
	}

	exp.Evaluate(command)

	if *exp.Value() != 5 {
		t.Fatal("cached result changed")
	}
}

func TestEvaluateNumberDoesNotCallCommand(t *testing.T) {
	t.Parallel()

	command := mockcommand.NewMockCommand[int](gomock.NewController(t))
	exp := leaf(42)

	defer func() {
		if err := recover(); err != nil {
			t.Errorf("evaluating a numeric leaf panicked: %v", err)
		}
	}()

	exp.Evaluate(command)

	if *exp.Value() != 42 {
		t.Fatal("numeric leaf changed")
	}
}

func TestEvaluateWaitsForChildren(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	child := mockexpression.NewMockExpression[int](ctrl)
	child.EXPECT().Value().Return(nil).AnyTimes()

	command := mockcommand.NewMockCommand[int](ctrl)

	for _, exp := range []*expression.Expression[int]{
		expression.New[int](child, leaf(2), operators.Add, nil),
		expression.New[int](leaf(2), child, operators.Add, nil),
	} {
		if exp.IsOperand() {
			t.Fatal("an unresolved child must prevent evaluation")
		}

		exp.Evaluate(command)

		if exp.Value() != nil {
			t.Fatal("unresolved expression was evaluated")
		}
	}
}

func TestTraversalSkipsNumericChildren(t *testing.T) {
	t.Parallel()

	for _, numericOnLeft := range []bool{true, false} {
		pending := expression.New[int](leaf(3), leaf(4), operators.Multiply, nil)

		left, right := leaf(2), pending
		if !numericOnLeft {
			left, right = pending, leaf(2)
		}

		root := expression.New[int](left, right, operators.Add, nil)
		if got := root.Left(); got != pending {
			t.Error("Left() must find an unresolved operation instead of a numeric leaf")
		}

		if got := root.Right(); got != pending {
			t.Error("Right() must find an unresolved operation instead of a numeric leaf")
		}
	}
}

func TestTraversalFindsBothBranches(t *testing.T) {
	t.Parallel()

	left := expression.New[int](leaf(1), leaf(2), operators.Add, nil)
	right := expression.New[int](leaf(3), leaf(4), operators.Multiply, nil)

	root := expression.New[int](left, right, operators.Subtract, nil)
	if root.Left() != left || root.Right() != right {
		t.Fatal("traversal did not find both ready subexpressions")
	}

	if left.Left() != left || right.Right() != right {
		t.Fatal("a ready operation must return itself")
	}
}
