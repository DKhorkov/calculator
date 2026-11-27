package expression

import (
	"github.com/DKhorkov/calculator/internal/contracts"
	"github.com/DKhorkov/calculator/internal/operators"
	"github.com/DKhorkov/libs/pointers"
)

// Expression - выражение, которое может содержать подвыражения. Например: 4 + 3 * (5 - 1).
type Expression[T contracts.Number] struct {
	value    *T
	a        contracts.Expression[T]
	b        contracts.Expression[T]
	operator operators.Operator
}

func New[T contracts.Number](
	a, b contracts.Expression[T],
	operator operators.Operator,
	value *T,
) *Expression[T] {
	return &Expression[T]{
		a:        a,
		b:        b,
		operator: operator,
		value:    value,
	}
}

func (e *Expression[T]) A() contracts.Expression[T] {
	if e.IsOperand() {
		return e
	}

	return e.a.A()
}

func (e *Expression[T]) B() contracts.Expression[T] {
	if e.IsOperand() {
		return e
	}

	return e.b.B()
}

func (e *Expression[T]) Operator() operators.Operator {
	return e.operator
}

// Evaluate вполучает команду на основе оператора выражения, которую необходимо выполнить над двумя
// членами выражения А и Б, если текущее выражение является операндом.
func (e *Expression[T]) Evaluate(command contracts.Command[T]) {
	if !e.IsOperand() {
		return
	}

	result := command.Do(*e.a.Value(), *e.b.Value())
	e.value = pointers.New[T](result)
}

// IsOperand определеяет, является ли выражение операндом. То есть, что А и/или Б не являются
// подвыражениями, а содержат значение.
func (e *Expression[T]) IsOperand() bool {
	if e.a != nil && e.a.Value() == nil {
		return false
	}

	if e.b != nil && e.b.Value() == nil {
		return false
	}

	return true
}

func (e *Expression[T]) Value() *T {
	return e.value
}
