package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/DKhorkov/calculator/internal/calculator"
	"github.com/DKhorkov/calculator/internal/commands"
	"github.com/DKhorkov/calculator/internal/parser"
)

const defaultDelimiter byte = '\n'

func main() {
	commandsMap := commands.New[int]()
	pars := parser.New[int]()
	calc := calculator.New[int](commandsMap, pars)
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("> ")
	expression, _ := reader.ReadString(defaultDelimiter)

	res, err := calc.Execute(expression)
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, fmt.Sprintf("Error: %s", err.Error()))
	}

	_, _ = fmt.Fprintln(os.Stdout, fmt.Sprintf("Result: %d", res))
}
