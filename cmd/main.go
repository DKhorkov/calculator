package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/DKhorkov/calculator/internal/calculator"
	"github.com/DKhorkov/calculator/internal/commands"
	"github.com/DKhorkov/calculator/internal/parser"
	"github.com/DKhorkov/calculator/internal/round"
)

const (
	defaultDelimiter byte = '\n'
	outputPrecision  int  = 3
	errorTimeout          = time.Millisecond * 200
	enterSymbol           = "> "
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

	for {
		_, _ = fmt.Fprint(output, enterSymbol)

		expression, _ := reader.ReadString(defaultDelimiter)

		res, err := calc.Execute(expression)
		if err != nil {
			_, _ = fmt.Fprintf(errorOutput, "Error: %s\n", err)

			time.Sleep(errorTimeout)

			continue
		}

		_, _ = fmt.Fprintf(output, "Result: %v\n", round.Float64(res, outputPrecision))
	}
}
