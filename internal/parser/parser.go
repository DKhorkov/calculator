package parser

import (
	"github.com/DKhorkov/calculator/internal/contracts"
	"github.com/DKhorkov/calculator/internal/expression"
	"github.com/DKhorkov/calculator/internal/operators"
	"github.com/DKhorkov/libs/pointers"
)

type Parser[T contracts.Number] struct {
}

func New[T contracts.Number]() *Parser[T] {
	return &Parser[T]{}
}

func (p *Parser[T]) Parse(exp string) (contracts.Expression[T], error) {
	return expression.New[T](
		expression.New[T](
			expression.New[T](
				nil,
				nil,
				operators.Add,
				pointers.New[T](1),
			),
			expression.New[T](
				nil,
				nil,
				operators.Add,
				pointers.New[T](5),
			),
			operators.Add,
			nil,
		),
		expression.New[T](
			nil,
			nil,
			operators.Add,
			pointers.New[T](4),
		),
		operators.Add,
		nil,
	), nil

	//return expression.New[T](
	//	nil,
	//	nil,
	//	operators.Add,
	//	pointers.New[T](4),
	//), nil

	//return expression.New[T](
	//	expression.New[T](
	//		nil,
	//		nil,
	//		operators.Add,
	//		pointers.New[T](5),
	//	),
	//	expression.New[T](
	//		nil,
	//		nil,
	//		operators.Add,
	//		pointers.New[T](4),
	//	),
	//	operators.Multiply,
	//	nil,
	//), nil
}
