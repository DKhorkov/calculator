package calculator_test

import (
	"errors"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/DKhorkov/calculator/internal/calculator"
	"github.com/DKhorkov/calculator/internal/commands"
	"github.com/DKhorkov/calculator/internal/contracts"
	"github.com/DKhorkov/calculator/internal/expression"
	"github.com/DKhorkov/calculator/internal/operators"
	"github.com/DKhorkov/calculator/internal/parser"
	mockcommand "github.com/DKhorkov/calculator/mocks/command"
	mockexpression "github.com/DKhorkov/calculator/mocks/expression"
	mockparser "github.com/DKhorkov/calculator/mocks/parser"
)

func number(value int) contracts.Expression[int] {
	return expression.New[int](nil, nil, operators.Add, &value)
}

func TestExecutePropagatesParserError(t *testing.T) {
	t.Parallel()

	p := mockparser.NewMockParser[int](gomock.NewController(t))
	want := errors.New("invalid expression")
	p.EXPECT().Parse("1+").Return(nil, want)

	calc := calculator.New[int](commands.New[int](), p)
	if got, err := calc.Execute("1+"); got != 0 || !errors.Is(err, want) {
		t.Fatalf("Execute = (%d, %v), want (0, parser error)", got, err)
	}
}

func TestExecuteReturnsCachedValue(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	p := mockparser.NewMockParser[int](ctrl)
	exp := mockexpression.NewMockExpression[int](ctrl)
	value := 42

	p.EXPECT().Parse("42").Return(exp, nil)
	exp.EXPECT().IsOperand().Return(true)
	exp.EXPECT().Value().Return(&value).AnyTimes()

	calc := calculator.New[int](nil, p)
	if got, err := calc.Execute("42"); err != nil || got != 42 {
		t.Fatalf("Execute = (%d, %v), want (42, nil)", got, err)
	}
}

func TestExecuteSelectsOperatorCommand(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	p := mockparser.NewMockParser[int](ctrl)
	command := mockcommand.NewMockCommand[int](ctrl)
	command.EXPECT().Do(8, 3).Return(5)

	exp := expression.New[int](number(8), number(3), operators.Subtract, nil)
	p.EXPECT().Parse("8-3").Return(exp, nil)

	calc := calculator.New[int](
		map[operators.Operator]contracts.Command[int]{operators.Subtract: command},
		p,
	)
	if got, err := calc.Execute("8-3"); err != nil || got != 5 {
		t.Fatalf("Execute = (%d, %v), want (5, nil)", got, err)
	}
}

func TestExecuteEvaluatesBothBranches(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	p := mockparser.NewMockParser[int](ctrl)
	add := mockcommand.NewMockCommand[int](ctrl)
	multiply := mockcommand.NewMockCommand[int](ctrl)
	subtract := mockcommand.NewMockCommand[int](ctrl)
	gomock.InOrder(
		add.EXPECT().Do(6, 2).Return(8),
		multiply.EXPECT().Do(9, 3).Return(27),
		subtract.EXPECT().Do(8, 27).Return(-19),
	)

	left := expression.New[int](number(6), number(2), operators.Add, nil)
	right := expression.New[int](number(9), number(3), operators.Multiply, nil)
	exp := expression.New[int](left, right, operators.Subtract, nil)
	p.EXPECT().Parse("(6+2)-(9*3)").Return(exp, nil)

	available := map[operators.Operator]contracts.Command[int]{
		operators.Add: add, operators.Multiply: multiply, operators.Subtract: subtract,
	}

	calc := calculator.New[int](available, p)
	if got, err := calc.Execute("(6+2)-(9*3)"); err != nil || got != -19 {
		t.Fatalf("Execute = (%d, %v), want (-19, nil)", got, err)
	}
}

func TestExecuteIntegration(t *testing.T) {
	t.Parallel()

	available := commands.New[int]()

	pars, err := parser.New[int](available)
	if err != nil {
		t.Fatal(err)
	}

	calc := calculator.New[int](available, pars)

	for _, tt := range []struct {
		input string
		want  int
	}{
		{"42", 42},
		{"3+2*4", 11},
		{"(3+2)*4", 20},
		{"8-3-2", 3},
		{"16/4/2", 2},
		{"2*(3+4)", 14},
		{"(3+4)*2", 14},
		{"1+2*(3+4)", 15},
		{"((1+2)*3)+4", 13},
		{"(3 + 2) * (2 - (4 * 3))", -50},
		{"-(2+3)*4", -20},
		{"2*-3", -6},
		{"--3", 3},
		{"1--2", 3},
		{"7/2", 3},
		{"1 2+3", 15},
		{"((1+2)+(3*4))*((5-1)/(3-1))", 30},
	} {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()

			if got, err := calc.Execute(tt.input); err != nil || got != tt.want {
				t.Fatalf("Execute(%q) = (%d, %v), want %d", tt.input, got, err, tt.want)
			}
		})
	}

	if _, err := calc.Execute("1+"); err == nil {
		t.Fatal("expected parser error")
	}
}

func TestExecuteFloatAndUnsigned(t *testing.T) {
	t.Parallel()

	floats := commands.New[float64]()

	floatParser, err := parser.New[float64](floats)
	if err != nil {
		t.Fatal(err)
	}

	floatCalc := calculator.New[float64](floats, floatParser)
	if got, err := floatCalc.Execute("7/2"); err != nil || got != 3.5 {
		t.Fatalf("float division = (%v, %v), want 3.5", got, err)
	}

	unsigned := commands.New[uint8]()

	unsignedParser, err := parser.New[uint8](unsigned)
	if err != nil {
		t.Fatal(err)
	}

	unsignedCalc := calculator.New[uint8](unsigned, unsignedParser)
	if got, err := unsignedCalc.Execute("-1"); err != nil || got != 255 {
		t.Fatalf("unsigned negation = (%v, %v), want 255", got, err)
	}
}

func TestExecuteDecimalExpressions(t *testing.T) {
	t.Parallel()

	available := commands.New[float64]()

	pars, err := parser.New[float64](available)
	if err != nil {
		t.Fatal(err)
	}

	calc := calculator.New[float64](available, pars)

	for _, tt := range []struct {
		input string
		want  float64
	}{
		{input: "1.5+2.25", want: 3.75},
		{input: "1.5+2.25*4", want: 10.5},
		{input: "(1.5+2.5)/.5", want: 8},
		{input: "-(1.5+.25)*2", want: -3.5},
		{input: "5./2.", want: 2.5},
		{input: ".5*-.25", want: -0.125},
		{input: "1.5--.25", want: 1.75},
		{input: "1 . 2 5 + . 5", want: 1.75},
	} {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()

			if got, err := calc.Execute(tt.input); err != nil || got != tt.want {
				t.Errorf("Execute(%q) = (%v, %v), want %v", tt.input, got, err, tt.want)
			}
		})
	}
}
