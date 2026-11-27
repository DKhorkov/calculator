package commands

import (
	"github.com/DKhorkov/calculator/internal/contracts"
	"github.com/DKhorkov/calculator/internal/operators"
)

type Map[T contracts.Number] map[operators.Operator]contracts.Command[T]

func New[T contracts.Number]() Map[T] {
	return Map[T]{
		operators.Add:      Add[T]{},
		operators.Subtract: Subtract[T]{},
		operators.Multiply: Multiply[T]{},
		operators.Divide:   Divide[T]{},
		operators.Power:    Power[T]{},
	}
}
