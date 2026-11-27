package parser

import "errors"

var (
	// ErrInvalidOperator означает некорректное обозначение оператора в настройках.
	ErrInvalidOperator = errors.New("parser: invalid operator")
	// ErrInvalidCharacter означает запрещённый символ в исходной строке.
	ErrInvalidCharacter = errors.New("parser: invalid character")
	// ErrInvalidExpression означает ошибку синтаксиса или числового литерала.
	ErrInvalidExpression = errors.New("parser: invalid expression")
)
