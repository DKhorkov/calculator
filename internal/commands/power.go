package commands

import (
	"math"

	"github.com/DKhorkov/calculator/internal/contracts"
)

type Power[T contracts.Number] struct{}

func (Power[T]) Do(a, b T) T {
	return T(math.Pow(float64(a), float64(b)))
}

func (Power[T]) Undo(a, b T) T {
	return T(math.Pow(float64(a), 1.0/float64(b)))
}
