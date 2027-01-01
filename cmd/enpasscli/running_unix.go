//go:build !windows

package main

import (
	"os"
	"os/exec"
	"strconv"

	"github.com/pkg/errors"
)

// appRunning looks for an Enpass process of this user. pgrep exits 1 when
// there is none.
func appRunning() (bool, error) {
	err := exec.Command("pgrep", "-U", strconv.Itoa(os.Getuid()), "-x", "Enpass").Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return false, nil
	}
	return err == nil, err
}
