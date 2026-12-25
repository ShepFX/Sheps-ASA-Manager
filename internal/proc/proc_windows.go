package proc

import (
	"os/exec"
	"syscall"

	"github.com/shirou/gopsutil/v4/process"
)

const (
	createNewProcessGroup = 0x00000200
	createNoWindow        = 0x08000000
)

func Detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNewProcessGroup | createNoWindow}
}

func Hide(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
}

func Find(_ string, pid int, created int64) []*process.Process { return tree(pid, created) }

func Alive(ps []*process.Process) bool { return len(ps) > 0 }
