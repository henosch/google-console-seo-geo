//go:build windows

package sdk

import (
	"os/exec"
	"strconv"
)

func isolateProcess(cmd *exec.Cmd) {}

// killProcessTree stops the command and all processes it started.
func killProcessTree(cmd *exec.Cmd) {
	_ = exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run()
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
}
