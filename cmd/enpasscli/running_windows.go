package main

import (
	"os/exec"
	"strings"
)

func appRunning() (bool, error) {
	out, err := exec.Command("tasklist", "/FI", "IMAGENAME eq Enpass.exe", "/NH").Output()
	return strings.Contains(string(out), "Enpass.exe"), err
}
