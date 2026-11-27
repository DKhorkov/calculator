package calculator

import (
	"github.com/DKhorkov/calculator/internal/contracts"
	"github.com/DKhorkov/calculator/internal/operators"
)

type Calculator[T contracts.Number] struct {
	commands map[operators.Operator]contracts.Command[T]
	parser   contracts.Parser[T]
}

func New[T contracts.Number](
	commands map[operators.Operator]contracts.Command[T],
	parser contracts.Parser[T],
) Calculator[T] {
	return Calculator[T]{
		commands: commands,
		parser:   parser,
	}
}

// Execute вычисляет значение полученного выражения, если оно валидно. С помощью лексического парсера строковый
// ввод пользователя преображается в доменное выражение типа contracts.Expression.
//
// Если выражение является просто введенной цифрой (например, "6"), то калькулятор сразу вернет ее.
//
// Если же выражение уже является операндом (например, "3 + 2"), то калькулятор вычислит его и вернет результат.
//
// В случае, если выражение является сложным и содержит подвыражения, калькулятор будет рекурсивно вычислять значения
// подвыражений и схлопывать их с двух сторон бинарного дерева снизу вверх, пока текущее выражение не станет операндом,
// который можно вычислить для получения результата.
func (c *Calculator[T]) Execute(expression string) (T, error) {
	exp, err := c.parser.Parse(expression)
	if err != nil {
		return 0, err
	}

	for !exp.IsOperand() {
		left := exp.Left()
		if left.IsOperand() {
			left.Evaluate(c.commands[left.Operator()])
		}

		right := exp.Right()
		if right.IsOperand() {
			right.Evaluate(c.commands[right.Operator()])
		}
	}

	if exp.Value() != nil {
		return *exp.Value(), nil
	}

	exp.Evaluate(c.commands[exp.Operator()])

	return *exp.Value(), nil
}
