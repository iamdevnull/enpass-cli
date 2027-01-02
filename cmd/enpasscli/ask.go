package main

import (
	"fmt"
	"os"

	"github.com/miquella/ask"
)

// askHidden reads a secret. Without a terminal the library would print its
// prompt to stdout, which carries only the command's result.
func askHidden(prompt string) (string, error) {
	if ask.IsInteractive() {
		return ask.HiddenAsk(prompt)
	}
	fmt.Fprint(os.Stderr, prompt)
	defer fmt.Fprintln(os.Stderr)

	return readLine(os.Stdin)
}
