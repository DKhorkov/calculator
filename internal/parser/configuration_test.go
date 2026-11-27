package parser

import (
	"reflect"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/DKhorkov/calculator/internal/commands"
	"github.com/DKhorkov/calculator/internal/contracts"
	"github.com/DKhorkov/calculator/internal/operators"
	mockcommand "github.com/DKhorkov/calculator/mocks/command"
)

func TestParseCustomOperators(t *testing.T) {
	t.Parallel()

	for _, symbol := range []operators.Operator{"^", "**"} {
		t.Run(string(symbol), func(t *testing.T) {
			t.Parallel()

			available := commands.New[int]()
			available[symbol] = mockcommand.NewMockCommand[int](gomock.NewController(t))

			p, err := New[int](available)
			if err != nil {
				t.Fatal(err)
			}

			p.operators[symbol] = operatorInfo{precedence: 40, rightAssociative: true}
			for _, tt := range []struct {
				input string
				want  contracts.Expression[int]
			}{
				{"2" + string(symbol) + "3" + string(symbol) + "2", binary(symbol, number(2), binary(symbol, number(3), number(2)))},
				{"-2" + string(symbol) + "2", binary(operators.Subtract, number(0), binary(symbol, number(2), number(2)))},
				{"(-2)" + string(symbol) + "2", binary(symbol, number(-2), number(2))},
				{"2" + string(symbol) + "-3", binary(symbol, number(2), number(-3))},
				{"2*3" + string(symbol) + "2", binary(operators.Multiply, number(2), binary(symbol, number(3), number(2)))},
			} {
				got, err := p.Parse(tt.input)
				if err != nil || !reflect.DeepEqual(got, tt.want) {
					t.Errorf(
						"Parse(%q) = (%v, %v), want the expected custom-operator tree",
						tt.input,
						got,
						err,
					)
				}
			}
		})
	}
}

func TestParseUsesCommandMap(t *testing.T) {
	t.Parallel()

	available := map[operators.Operator]contracts.Command[int]{operators.Add: commands.Add[int]{}}

	p, err := New[int](available)
	if err != nil {
		t.Fatal(err)
	}

	delete(available, operators.Add)
	available[operators.Multiply] = commands.Multiply[int]{}

	if _, err := p.Parse("1+2"); err != nil {
		t.Fatalf("command map must be copied at construction: %v", err)
	}

	for _, input := range []string{"1*2", "-1", "1-2"} {
		if _, err := p.Parse(input); err == nil {
			t.Errorf("Parse(%q) accepted an operator outside the configured map", input)
		}
	}
}

func TestParseEmptyCommands(t *testing.T) {
	t.Parallel()

	p, err := New[int](nil)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := p.Parse("(123)"); err != nil {
		t.Fatal(err)
	}

	if _, err := p.Parse("1+2"); err == nil {
		t.Fatal("expected operator rejection")
	}
}

func TestParseOverridePrecedence(t *testing.T) {
	t.Parallel()

	p := newTestParser[int](t)
	p.operators[operators.Add] = operatorInfo{precedence: 40, rightAssociative: false}
	got, err := p.Parse("1+2*3")

	want := binary(operators.Multiply, binary(operators.Add, number(1), number(2)), number(3))
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("overridden precedence was not respected: %v", err)
	}
}

func TestNewRejectsInvalidOperators(t *testing.T) {
	t.Parallel()

	for _, symbol := range []operators.Operator{"", "1", "(", ")", "a b"} {
		p, err := New[int](map[operators.Operator]contracts.Command[int]{symbol: nil})
		if err == nil || p != nil {
			t.Errorf("New(%q) = (%v, %v), want (nil, error)", symbol, p, err)
		}
	}
}

func TestParseRequiresBothCommandAndPrecedence(t *testing.T) {
	t.Parallel()

	available := commands.New[int]()
	available["^"] = nil

	withoutPrecedence, err := New[int](available)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := withoutPrecedence.Parse("2^3"); err == nil {
		t.Fatal("expected missing precedence error")
	}

	withoutCommand := newTestParser[int](t)

	withoutCommand.operators["^"] = operatorInfo{precedence: 40, rightAssociative: true}
	if _, err := withoutCommand.Parse("2^3"); err == nil {
		t.Fatal("a precedence must not enable an unavailable command")
	}
}

func TestParseRejectsPartialOperator(t *testing.T) {
	t.Parallel()

	p, err := New[int](map[operators.Operator]contracts.Command[int]{"!=": nil})
	if err != nil {
		t.Fatal(err)
	}

	p.operators["!="] = operatorInfo{precedence: sumPrecedence, rightAssociative: false}
	if _, err := p.Parse("1!2"); err == nil {
		t.Fatal("expected incomplete operator error")
	}
}

func TestParseConcurrent(t *testing.T) {
	t.Parallel()

	p := newTestParser[int](t)
	for range 20 {
		t.Run("parse", func(t *testing.T) {
			t.Parallel()

			got, err := p.Parse("1+2*3")

			want := binary(
				operators.Add,
				number(1),
				binary(operators.Multiply, number(2), number(3)),
			)
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("concurrent parse failed: %v", err)
			}
		})
	}
}
