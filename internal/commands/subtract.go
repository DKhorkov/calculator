package commands

import "github.com/DKhorkov/calculator/internal/contracts"

type Subtract[T contracts.Number] struct{}

func (Subtract[T]) Do(a, b T) T {
	return a - b
}

func (Subtract[T]) Undo(a, b T) T {
	return a + b
}
