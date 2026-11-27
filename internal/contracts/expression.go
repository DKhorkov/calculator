package contracts

import "github.com/DKhorkov/calculator/internal/operators"

//go:generate mockgen -source=expression.go -destination=../../mocks/expression/expression.go -package=mockexpression
type Expression[T Number] interface {
	Left() Expression[T]
	Right() Expression[T]
	Operator() operators.Operator
	Evaluate(command Command[T])
	IsOperand() bool
	Value() *T
}
