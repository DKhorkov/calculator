package main

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"github.com/DKhorkov/calculator/internal/calculator"
	"github.com/DKhorkov/calculator/internal/commands"
	"github.com/DKhorkov/calculator/internal/parser"
	"github.com/DKhorkov/calculator/internal/round"
)

const (
	defaultDelimiter byte = '\n'
	outputPrecision  int  = 3
)

func main() {
	run(os.Stdin, os.Stdout, os.Stderr)
}

// run читает одно выражение и записывает результат или ошибку в переданные потоки.
func run(input io.Reader, output, errorOutput io.Writer) {
	commandsMap := commands.New[float64]()

	pars, err := parser.New[float64](commandsMap)
	if err != nil {
		_, _ = fmt.Fprintf(errorOutput, "Error: %s\n", err)

		return
	}

	calc := calculator.New[float64](commandsMap, pars)
	reader := bufio.NewReader(input)

	_, _ = fmt.Fprint(output, "> ")

	expression, _ := reader.ReadString(defaultDelimiter)

	res, err := calc.Execute(expression)
	if err != nil {
		_, _ = fmt.Fprintf(errorOutput, "Error: %s\n", err)

		return
	}

	_, _ = fmt.Fprintf(output, "Result: %v\n", round.Float64(res, outputPrecision))
}
