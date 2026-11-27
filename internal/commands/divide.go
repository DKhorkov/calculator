package commands

import "github.com/DKhorkov/calculator/internal/contracts"

type Divide[T contracts.Number] struct{}

func (Divide[T]) Do(a, b T) T {
	return a / b
}

func (Divide[T]) Undo(a, b T) T {
	return a * b
}
