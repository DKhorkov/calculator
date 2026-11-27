package commands

import "github.com/DKhorkov/calculator/internal/contracts"

type Add[T contracts.Number] struct{}

func (Add[T]) Do(a, b T) T {
	return a + b
}

func (Add[T]) Undo(a, b T) T {
	return a - b
}
