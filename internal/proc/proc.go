// Package proc finds, measures and stops game server processes. Servers are started
// detached so they outlive the manager, and are found again by a tag or saved PID.
package proc

import (
	"time"

	"github.com/shirou/gopsutil/v4/process"
)

// Tag is the environment variable that marks every process belonging to a server.
const Tag = "SHEPS_ASA_SERVER"

type Stats struct {
	CPU float64 `json:"cpu"` // percent of one core
	RSS uint64  `json:"rss"`
}

// Meter turns cumulative CPU time into a percentage between calls.
type Meter struct {
	last map[int32]float64
	at   time.Time
}

func (m *Meter) Read(ps []*process.Process) Stats {
	var s Stats
	now := time.Now()
	cur := map[int32]float64{}
	used := 0.0
	for _, p := range ps {
		if mem, err := p.MemoryInfo(); err == nil && mem != nil {
			s.RSS += mem.RSS
		}
		if t, err := p.Times(); err == nil && t != nil {
			c := t.User + t.System
			cur[p.Pid] = c
			if prev, ok := m.last[p.Pid]; ok && c > prev {
				used += c - prev
			}
		}
	}
	if dt := now.Sub(m.at).Seconds(); m.last != nil && dt > 0 {
		s.CPU = used / dt * 100
	}
	m.last, m.at = cur, now
	return s
}

// tree returns the process and its descendants, if it is still the one we started.
func tree(pid int, created int64) []*process.Process {
	if pid <= 0 {
		return nil
	}
	root, err := process.NewProcess(int32(pid))
	if err != nil {
		return nil
	}
	if c, err := root.CreateTime(); err != nil || created != 0 && abs(c-created) > 2000 {
		return nil // the PID was reused
	}
	out := []*process.Process{root}
	for i := 0; i < len(out); i++ {
		kids, _ := out[i].Children()
		out = append(out, kids...)
	}
	return out
}

func abs(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

func Created(pid int) int64 {
	p, err := process.NewProcess(int32(pid))
	if err != nil {
		return 0
	}
	c, _ := p.CreateTime()
	return c
}

func Kill(ps []*process.Process) {
	for _, p := range ps {
		p.Kill()
	}
}
