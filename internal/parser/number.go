package parser

import (
	"fmt"
	"reflect"
	"strconv"

	"github.com/DKhorkov/calculator/internal/contracts"
	"github.com/DKhorkov/calculator/internal/expression"
	"github.com/DKhorkov/calculator/internal/operators"
)

// parseNumber преобразует десятичный литерал в числовой лист с проверкой диапазона T.
func parseNumber[T contracts.Number](text string) (contracts.Expression[T], error) {
	var value T

	// Базовый вид типа позволяет поддержать также именованные числовые типы.
	target := reflect.ValueOf(&value).Elem()
	bits := target.Type().Bits()

	var err error

	switch target.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		var number int64

		number, err = strconv.ParseInt(text, 10, bits)
		target.SetInt(number)
	case reflect.Uint,
		reflect.Uint8,
		reflect.Uint16,
		reflect.Uint32,
		reflect.Uint64,
		reflect.Uintptr:
		var number uint64

		number, err = strconv.ParseUint(text, 10, bits)
		target.SetUint(number)
	case reflect.Float32, reflect.Float64:
		var number float64

		number, err = strconv.ParseFloat(text, bits)
		target.SetFloat(number)
	default:
		return nil, fmt.Errorf("%w: unsupported numeric type %T", ErrInvalidExpression, value)
	}

	if err != nil {
		return nil, fmt.Errorf(
			"%w: invalid number %q for %T: %w",
			ErrInvalidExpression,
			text,
			value,
			err,
		)
	}

	return expression.New[T](nil, nil, operators.Add, &value), nil
}
