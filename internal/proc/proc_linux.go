package proc

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/shirou/gopsutil/v4/process"
)

func Detach(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }

func Hide(*exec.Cmd) {}

// Find returns everything started for a server. Wine re-parents its processes, so
// walking the tree from the PID would miss the game; the inherited tag does not.
func Find(id string, pid int, created int64) []*process.Process {
	want := []byte(Tag + "=" + id)
	var out []*process.Process
	dirs, _ := filepath.Glob("/proc/[0-9]*/environ")
	for _, d := range dirs {
		b, err := os.ReadFile(d)
		if err != nil {
			continue
		}
		for _, kv := range bytes.Split(b, []byte{0}) {
			if bytes.Equal(kv, want) {
				n, _ := strconv.Atoi(filepath.Base(filepath.Dir(d)))
				if p, err := process.NewProcess(int32(n)); err == nil && !zombie(n) {
					out = append(out, p)
				}
				break
			}
		}
	}
	return out
}

func zombie(pid int) bool {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return true
	}
	i := bytes.LastIndexByte(b, ')')
	return i < 0 || i+2 >= len(b) || b[i+2] == 'Z'
}

// Alive reports whether the game itself is running, ignoring leftover Wine helpers.
func Alive(ps []*process.Process) bool {
	for _, p := range ps {
		b, _ := os.ReadFile("/proc/" + strconv.Itoa(int(p.Pid)) + "/cmdline")
		c := strings.ToLower(string(b))
		if strings.Contains(c, "arkascendedserver") || strings.Contains(c, "asaapiloader") {
			return true
		}
	}
	return false
}
