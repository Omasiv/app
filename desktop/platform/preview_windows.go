//go:build windows

package platform

import (
	"os/exec"
	"strconv"
)

func inOwnGroup(*exec.Cmd) {}

// taskkill /T ends the whole tree.
func terminate(cmd *exec.Cmd) {
	_ = exec.Command("taskkill", "/T", "/PID", strconv.Itoa(cmd.Process.Pid)).Run()
}

func kill(cmd *exec.Cmd) {
	_ = exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run()
}
