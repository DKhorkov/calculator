package parser

import (
	"fmt"
	"sort"
	"strings"
	"unicode"

	"github.com/DKhorkov/calculator/internal/contracts"
	"github.com/DKhorkov/calculator/internal/operators"
)

const (
	sumPrecedence     = 10
	productPrecedence = 20
	powerPrecedence   = 30
	prefixPrecedence  = 40 // Унарный знак связывается сильнее степени: -25^2 → (-25)^2, -(25^2) → -625.

	firstDigit       = '0'
	lastDigit        = '9'
	decimalPoint     = '.'
	openParenthesis  = '('
	closeParenthesis = ')'
)

// operatorInfo задаёт приоритет и направление группировки бинарного оператора.
type operatorInfo struct {
	// precedence задаёт приоритет: чем больше значение, тем сильнее связь.
	// Например, приоритет умножения выше сложения: 3 + 2 * 4 → 3 + (2 * 4).
	precedence int

	// rightAssociative задаёт группировку операторов одинакового приоритета.
	// true группирует справа налево, false — слева направо.
	//
	// Примеры для оператора возведения в степень (^):
	//
	//	true:  2 ^ 3 ^ 2 → 2 ^ (3 ^ 2) → 512.
	//	false: 2 ^ 3 ^ 2 → (2 ^ 3) ^ 2 → 64.
	//
	// Для вычитания используется левая ассоциативность:
	//
	//	false: 8 - 3 - 2 → (8 - 3) - 2 → 3.
	rightAssociative bool
}

// Parser строит дерево выражения без вычисления его значения.
// После создания настройки не меняются, поэтому Parse можно вызывать параллельно.
type Parser[T contracts.Number] struct {
	operators map[operators.Operator]operatorInfo
	symbols   []string
}

// New создаёт парсер для операторов из переданной карты команд.
// Ошибки в обозначениях операторов возвращаются сразу при создании.
func New[T contracts.Number](
	commands map[operators.Operator]contracts.Command[T],
) (*Parser[T], error) {
	definitions := map[operators.Operator]operatorInfo{
		operators.Add:      {precedence: sumPrecedence, rightAssociative: false},
		operators.Subtract: {precedence: sumPrecedence, rightAssociative: false},
		operators.Multiply: {precedence: productPrecedence, rightAssociative: false},
		operators.Divide:   {precedence: productPrecedence, rightAssociative: false},
		operators.Power:    {precedence: powerPrecedence, rightAssociative: true},
	}

	p := &Parser[T]{
		operators: make(map[operators.Operator]operatorInfo, len(commands)),
		symbols:   make([]string, 0, len(commands)),
	}

	for op := range commands {
		if op == "" {
			return nil, fmt.Errorf("%w: empty symbol", ErrInvalidOperator)
		}

		for _, r := range op {
			if unicode.IsSpace(r) || r >= firstDigit && r <= lastDigit || r == decimalPoint ||
				r == openParenthesis ||
				r == closeParenthesis {
				return nil, fmt.Errorf("%w: %q", ErrInvalidOperator, op)
			}
		}

		p.operators[op] = definitions[op]
		p.symbols = append(p.symbols, string(op))
	}

	// Сначала ищем длинные операторы: например, "**" раньше "*".
	sort.Slice(p.symbols, func(i, j int) bool {
		if len(p.symbols[i]) == len(p.symbols[j]) {
			return p.symbols[i] < p.symbols[j]
		}

		return len(p.symbols[i]) > len(p.symbols[j])
	})

	return p, nil
}

// Parse проверяет строку, удаляет пробельные символы и строит доменное выражение.
func (p *Parser[T]) Parse(input string) (contracts.Expression[T], error) {
	// Проверяем всю строку до удаления пробелов и синтаксического разбора.
	for offset, r := range input {
		if unicode.IsSpace(r) || r >= firstDigit && r <= lastDigit || r == decimalPoint ||
			r == openParenthesis ||
			r == closeParenthesis {
			continue
		}

		allowed := false

		for _, symbol := range p.symbols {
			if strings.ContainsRune(symbol, r) {
				allowed = true

				break
			}
		}

		if !allowed {
			return nil, fmt.Errorf("%w: %q at byte %d", ErrInvalidCharacter, r, offset)
		}
	}

	input = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}

		return r
	}, input)

	tokens, err := p.tokenize(input)
	if err != nil {
		return nil, err
	}

	state := prattParser[T]{parser: p, tokens: tokens, index: 0}

	result, err := state.parseExpression(0)
	if err != nil {
		return nil, err
	}

	if token := state.current(); token.kind != tokenEOF {
		return nil, fmt.Errorf(
			"%w: unexpected token %q at byte %d",
			ErrInvalidExpression,
			token.text,
			token.offset,
		)
	}

	return result, nil
}

// tokenize разбивает строку без пробелов на числа, операторы и скобки.
func (p *Parser[T]) tokenize(input string) ([]token, error) {
	var tokens []token

	for offset := 0; offset < len(input); {
		start := offset
		kind := tokenOperator

		switch c := input[offset]; {
		case c >= firstDigit && c <= lastDigit || c == decimalPoint:
			kind = tokenNumber

			// Формат литерала и допустимость дроби для T проверяет parseNumber.
			for offset < len(input) && (input[offset] >= firstDigit && input[offset] <= lastDigit || input[offset] == decimalPoint) {
				offset++
			}
		case c == openParenthesis:
			kind = tokenOpen
			offset++
		case c == closeParenthesis:
			kind = tokenClose
			offset++
		default:
			for _, symbol := range p.symbols {
				if strings.HasPrefix(input[offset:], symbol) {
					offset += len(symbol)

					break
				}
			}

			if offset == start {
				return nil, fmt.Errorf(
					"%w: unknown operator at byte %d",
					ErrInvalidExpression,
					start,
				)
			}
		}

		tokens = append(tokens, token{kind: kind, text: input[start:offset], offset: start})
	}

	return append(tokens, token{kind: tokenEOF, text: "", offset: len(input)}), nil
}
