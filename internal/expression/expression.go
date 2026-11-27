package expression

import (
	"github.com/DKhorkov/calculator/internal/contracts"
	"github.com/DKhorkov/calculator/internal/operators"
)

// Expression - выражение, которое может содержать подвыражения. Например: 4 + 3 * (5 - 1).
type Expression[T contracts.Number] struct {
	value    *T
	left     contracts.Expression[T]
	right    contracts.Expression[T]
	operator operators.Operator
}

// New создаёт числовой лист или узел операции с дочерними выражениями.
func New[T contracts.Number](
	left, right contracts.Expression[T],
	operator operators.Operator,
	value *T,
) *Expression[T] {
	return &Expression[T]{
		left:     left,
		right:    right,
		operator: operator,
		value:    value,
	}
}

// Left находит готовое к вычислению подвыражение, начиная с левой ветви.
func (e *Expression[T]) Left() contracts.Expression[T] {
	if e.IsOperand() {
		return e
	}

	if e.left.Value() == nil {
		return e.left.Left()
	}

	return e.right.Left()
}

// Right находит готовое к вычислению подвыражение, начиная с правой ветви.
func (e *Expression[T]) Right() contracts.Expression[T] {
	if e.IsOperand() {
		return e
	}

	if e.right.Value() == nil {
		return e.right.Right()
	}

	return e.left.Right()
}

// Operator возвращает оператор выражения.
func (e *Expression[T]) Operator() operators.Operator {
	return e.operator
}

// Evaluate вычисляет выражение, когда оба операнда известны, и сохраняет результат.
// Числа и уже вычисленные выражения повторно не вычисляются.
func (e *Expression[T]) Evaluate(command contracts.Command[T]) {
	if e.value != nil || !e.IsOperand() {
		return
	}

	result := command.Do(*e.left.Value(), *e.right.Value())
	e.value = new(result)
}

// IsOperand определяет, известны ли значения обоих операндов выражения.
// Числовой лист также считается готовым операндом.
func (e *Expression[T]) IsOperand() bool {
	if e.left != nil && e.left.Value() == nil {
		return false
	}

	if e.right != nil && e.right.Value() == nil {
		return false
	}

	return true
}

// Value возвращает значение числа или результат вычисления; nil означает неизвестное значение.
func (e *Expression[T]) Value() *T {
	return e.value
}
