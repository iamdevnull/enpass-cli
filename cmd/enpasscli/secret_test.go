package main

import (
	"io"
	"strings"
	"testing"
)

func TestReadLineLeavesTheRestUnread(t *testing.T) {
	input := strings.NewReader(" pass word \r\ny\n")

	for _, want := range []string{" pass word ", "y"} {
		got, err := readLine(input)
		if err != nil || got != want {
			t.Fatalf("got %q, %v; want %q", got, err, want)
		}
	}
	if _, err := readLine(input); err != io.EOF {
		t.Fatalf("empty input: got %v, want EOF", err)
	}
}

func TestReadLineWithoutNewline(t *testing.T) {
	got, err := readLine(strings.NewReader("secret"))
	if err != nil || got != "secret" {
		t.Fatalf("got %q, %v", got, err)
	}
}
