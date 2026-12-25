package steam

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

// SteamCMD holds its output back when it isn't writing to a console, so its progress would
// only arrive at the end. It writes the same lines to a log file as they happen.
func (c CMD) logFiles() []string {
	out := []string{filepath.Join(c.Dir, "logs", "console_log.txt")}
	if home, err := os.UserHomeDir(); err == nil {
		for _, d := range []string{"Steam", ".local/share/Steam", ".steam/steam"} {
			out = append(out, filepath.Join(home, d, "logs", "console_log.txt"))
		}
	}
	return out
}

func fileSize(path string) int64 {
	st, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return st.Size()
}

// follow reports progress from the log files until ctx ends, and sets live once it has any.
// While the log says nothing, it reports how much the server's folder has grown instead.
func (c CMD) follow(ctx context.Context, every time.Duration, dir string, live *atomic.Bool, progress func(string, float64)) {
	files := c.logFiles()
	at, rest := make([]int64, len(files)), make([]string, len(files))
	for i, f := range files {
		at[i] = fileSize(f)
	}
	start := dirSize(dir)
	tick := time.NewTicker(every)
	defer tick.Stop()
	for n := 1; ; n++ {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		for i, path := range files {
			if fileSize(path) < at[i] { // started afresh
				at[i], rest[i] = 0, ""
			}
			text := readFrom(path, at[i])
			at[i] += int64(len(text))
			lines := strings.FieldsFunc(rest[i]+text, func(r rune) bool { return r == '\r' || r == '\n' })
			rest[i] = ""
			if len(lines) > 0 && !strings.HasSuffix(text, "\n") && !strings.HasSuffix(text, "\r") {
				rest[i], lines = lines[len(lines)-1], lines[:len(lines)-1]
			}
			for k := len(lines) - 1; k >= 0; k-- { // only the newest matters
				if stage, p, ok := ParseProgress(lines[k]); ok {
					live.Store(true)
					progress(stage, p)
					break
				}
			}
		}
		if n%10 == 0 && !live.Load() {
			if grown := dirSize(dir) - start; grown > 50<<20 {
				progress(fmt.Sprintf("downloading, %.1f GB so far", float64(grown)/(1<<30)), -1)
			}
		}
	}
}

func readFrom(path string, at int64) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	b, _ := io.ReadAll(io.NewSectionReader(f, at, 1<<20))
	return string(b)
}

func dirSize(dir string) int64 {
	var n int64
	filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if st, err := d.Info(); err == nil {
				n += st.Size()
			}
		}
		return nil
	})
	return n
}
