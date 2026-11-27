package commands

import "github.com/DKhorkov/calculator/internal/contracts"

type Multiply[T contracts.Number] struct {
}

func (Multiply[T]) Do(a T, b T) T {
	return a * b
}

func (Multiply[T]) Undo(a, b T) T {
	return a / b
}
