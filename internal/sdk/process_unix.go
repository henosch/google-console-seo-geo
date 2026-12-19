//go:build !windows

package sdk

import (
	"os/exec"
	"syscall"
	"time"
)

// isolateProcess puts the command into its own process group, so that the
// servers it spawns (npm -> sh -> node) can be stopped together with it.
func isolateProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// killProcessTree asks the whole process group to stop and kills what is left
// after a short grace period.
func killProcessTree(cmd *exec.Cmd) {
	group := -cmd.Process.Pid
	_ = syscall.Kill(group, syscall.SIGTERM)

	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if syscall.Kill(group, 0) != nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	_ = syscall.Kill(group, syscall.SIGKILL)
	<-done
}
