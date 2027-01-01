package main

import (
	"io"
	"os"
	"strings"

	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
	"golang.org/x/term"
)

const passwordArgWarning = "-password exposes the password in the process list and shell history; " +
	"leave it out (create) or pass -password= (edit) to be prompted, or pipe it on stdin"

// entrySecret reads an entry password: a hidden prompt at a terminal,
// otherwise one line of stdin.
func entrySecret(logger *logrus.Logger, args *Args, msg string) string {
	if term.IsTerminal(int(os.Stdin.Fd())) {
		if *args.nonInteractive {
			logger.Fatalf("no %s: pipe it on stdin", msg)
		}
		return prompt(logger, args, msg)
	}

	secret, err := readLine(os.Stdin)
	if err != nil {
		logger.WithError(err).Fatalf("could not read %s from stdin", msg)
	}
	return secret
}

// readLine reads byte by byte, so that the following lines stay unread for
// the prompts after this one.
func readLine(input io.Reader) (string, error) {
	var line strings.Builder
	next := make([]byte, 1)
	for {
		count, err := input.Read(next)
		if count == 1 {
			if next[0] == '\n' {
				break
			}
			line.WriteByte(next[0])
		}
		if errors.Is(err, io.EOF) && line.Len() > 0 {
			break
		}
		if err != nil {
			return "", err
		}
	}
	return strings.TrimSuffix(line.String(), "\r"), nil
}
