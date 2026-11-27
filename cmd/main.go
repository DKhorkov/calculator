package main

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"github.com/DKhorkov/calculator/internal/calculator"
	"github.com/DKhorkov/calculator/internal/commands"
	"github.com/DKhorkov/calculator/internal/parser"
)

const defaultDelimiter byte = '\n'

func main() {
	run(os.Stdin, os.Stdout, os.Stderr)
}

// run читает одно выражение и записывает результат или ошибку в переданные потоки.
func run(input io.Reader, output, errorOutput io.Writer) {
	commandsMap := commands.New[int]()

	pars, err := parser.New[int](commandsMap)
	if err != nil {
		_, _ = fmt.Fprintf(errorOutput, "Error: %s\n", err)

		return
	}

	calc := calculator.New[int](commandsMap, pars)
	reader := bufio.NewReader(input)

	_, _ = fmt.Fprint(output, "> ")

	expression, _ := reader.ReadString(defaultDelimiter)

	res, err := calc.Execute(expression)
	if err != nil {
		_, _ = fmt.Fprintf(errorOutput, "Error: %s\n", err)

		return
	}

	_, _ = fmt.Fprintf(output, "Result: %d\n", res)
}
