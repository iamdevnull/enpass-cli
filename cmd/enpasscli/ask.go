package main

import (
	"fmt"
	"io"
	"os"

	"golang.org/x/term"
)

// askHidden reads a secret without echo. The prompt goes to the terminal, or
// to stderr without one: stdout carries only the command's result.
func askHidden(prompt string) (string, error) {
	input, output := os.Stdin, io.Writer(os.Stderr)
	if tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0); err == nil {
		defer tty.Close()
		input, output = tty, tty
	}

	fmt.Fprint(output, prompt)
	defer fmt.Fprintln(output)

	if !term.IsTerminal(int(input.Fd())) {
		return readLine(input)
	}
	secret, err := term.ReadPassword(int(input.Fd()))
	return string(secret), err
}
