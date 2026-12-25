package manager

import (
	"bytes"
	"io"
	"os"
	"strings"
)

// tail follows a log the game renames and recreates on every start.
type tail struct {
	path string
	info os.FileInfo
	off  int64
	rest []byte
}

// skip starts reading keep bytes before the current end.
func (t *tail) skip(keep int64) {
	t.rest = nil
	st, err := os.Stat(t.path)
	if err != nil {
		t.info, t.off = nil, 0
		return
	}
	t.info, t.off = st, max(0, st.Size()-keep)
}

func (t *tail) read() []string {
	f, err := os.Open(t.path)
	if err != nil {
		return nil
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil
	}
	if t.info == nil || !os.SameFile(st, t.info) || st.Size() < t.off {
		t.off, t.rest = 0, nil
	}
	t.info = st
	b, err := io.ReadAll(io.NewSectionReader(f, t.off, 1<<20))
	if err != nil || len(b) == 0 {
		return nil
	}
	t.off += int64(len(b))
	b = append(t.rest, b...)
	i := bytes.LastIndexByte(b, '\n')
	if i < 0 {
		t.rest = b
		return nil
	}
	t.rest = append([]byte(nil), b[i+1:]...)
	var out []string
	for _, l := range strings.Split(string(b[:i]), "\n") {
		l = strings.TrimSpace(strings.TrimPrefix(l, "\ufeff"))
		if l != "" && !strings.Contains(l, "GameAnalytics") {
			out = append(out, l)
		}
	}
	return out
}
