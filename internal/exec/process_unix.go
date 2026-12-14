//go:build unix

package exec

import (
	osexec "os/exec"
	"syscall"
)

// configureProcessGroup puts the command in its own process group and kills
// that whole group when the context is cancelled. CommandContext's default
// only kills the direct child: descendants keep stdout/stderr pipes open, so
// Run() would block long past the timeout while a termux-api helper lingers.
func configureProcessGroup(cmd *osexec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Setpgid = true
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		return cmd.Process.Kill()
	}
}

// killProcessGroup is a fallback for contexts that ended before Cancel ran.
func killProcessGroup(cmd *osexec.Cmd) {
	if cmd.Process == nil {
		return
	}
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
}
