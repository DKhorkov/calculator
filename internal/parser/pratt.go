package parser

import (
	"fmt"
	"reflect"

	"github.com/DKhorkov/calculator/internal/contracts"
	"github.com/DKhorkov/calculator/internal/expression"
	"github.com/DKhorkov/calculator/internal/operators"
)

const prefixPrecedence = 30

// prattParser хранит состояние одного разбора выражения.
// Токены читаются слева направо; вложенность узлов дерева определяется
// приоритетом и ассоциативностью операторов, описанными в operatorInfo.
type prattParser[T contracts.Number] struct {
	parser *Parser[T]
	tokens []token
	index  int
}

// current возвращает текущий токен без изменения позиции разбора.
func (p *prattParser[T]) current() token {
	return p.tokens[p.index]
}

// parseExpression строит поддерево из операторов с достаточной силой связывания.
func (p *prattParser[T]) parseExpression(minPrecedence int) (contracts.Expression[T], error) {
	left, err := p.parsePrefix()
	if err != nil {
		return nil, err
	}

	for p.current().kind == tokenOperator {
		tok := p.current()
		op := operators.Operator(tok.text)

		info, ok := p.parser.operators[op]
		if !ok || info.precedence == 0 {
			return nil, fmt.Errorf(
				"%w: unsupported infix operator %q at byte %d", ErrInvalidExpression,
				op,
				tok.offset,
			)
		}

		if info.precedence < minPrecedence {
			break
		}

		p.index++

		rightPrecedence := info.precedence + 1

		if info.rightAssociative {
			rightPrecedence = info.precedence
		}

		right, err := p.parseExpression(rightPrecedence)
		if err != nil {
			return nil, err
		}

		left = expression.New[T](left, right, op, nil)
	}

	return left, nil
}

// parsePrefix разбирает число, выражение в скобках или унарный знак.
func (p *prattParser[T]) parsePrefix() (contracts.Expression[T], error) {
	tok := p.current()

	switch tok.kind {
	case tokenNumber:
		p.index++

		return parseNumber[T](tok.text)
	case tokenOpen:
		p.index++

		result, err := p.parseExpression(0)
		if err != nil {
			return nil, err
		}

		if p.current().kind != tokenClose {
			return nil, fmt.Errorf(
				"%w: expected %q for %q at byte %d",
				ErrInvalidExpression,
				closeParenthesis,
				openParenthesis,
				tok.offset,
			)
		}

		p.index++

		return result, nil
	case tokenOperator:
		return p.parseUnary(tok)
	default:
		return nil, fmt.Errorf(
			"%w: expected a number, unary sign or %q at byte %d, got %q", ErrInvalidExpression,
			openParenthesis,
			tok.offset,
			tok.text,
		)
	}
}

// parseUnary разбирает унарный знак и строит выражение для его операнда.
func (p *prattParser[T]) parseUnary(tok token) (contracts.Expression[T], error) {
	op := operators.Operator(tok.text)

	if op != operators.Add && op != operators.Subtract {
		return nil, fmt.Errorf(
			"%w: unexpected prefix operator %q at byte %d", ErrInvalidExpression,
			op,
			tok.offset,
		)
	}

	p.index++

	// Сворачиваем отрицательный литерал, чтобы, например, -128 помещалось в int8.
	// Более сильный оператор запрещает свёртку: -2^2 должно остаться 0-(2^2).
	kind := reflect.TypeFor[T]().Kind()
	unsigned := kind >= reflect.Uint && kind <= reflect.Uintptr

	if op == operators.Subtract && !unsigned && p.current().kind == tokenNumber {
		next := p.tokens[p.index+1]
		info, infix := p.parser.operators[operators.Operator(next.text)]

		if !infix || info.precedence < prefixPrecedence {
			text := p.current().text
			p.index++

			return parseNumber[T]("-" + text)
		}
	}

	right, err := p.parseExpression(prefixPrecedence)
	if err != nil {
		return nil, err
	}

	if op == operators.Add {
		return right, nil
	}

	var zero T

	left := expression.New[T](nil, nil, operators.Add, &zero)

	return expression.New[T](left, right, operators.Subtract, nil), nil
}
