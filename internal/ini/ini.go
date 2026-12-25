// Package ini edits Unreal Engine INI files without disturbing what it does not
// understand: comments, ordering and repeated keys all survive a round trip.
package ini

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

type File struct{ lines []string }

// Entry is one key=value line.
type Entry struct {
	Section string `json:"section"`
	Key     string `json:"key"`
	Value   string `json:"value"`
}

func Parse(text string) *File {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.TrimSuffix(text, "\n")
	if text == "" {
		return &File{}
	}
	return &File{lines: strings.Split(text, "\n")}
}

// Load reads a file. A missing file is an empty document.
func Load(path string) (*File, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return &File{}, nil
	}
	if err != nil {
		return nil, err
	}
	return Parse(decode(b)), nil
}

// decode handles the UTF-16 files Unreal writes once a value has a non-ASCII character.
func decode(b []byte) string {
	var order binary.ByteOrder
	switch {
	case bytes.HasPrefix(b, []byte{0xEF, 0xBB, 0xBF}):
		return string(b[3:])
	case bytes.HasPrefix(b, []byte{0xFF, 0xFE}):
		order = binary.LittleEndian
	case bytes.HasPrefix(b, []byte{0xFE, 0xFF}):
		order = binary.BigEndian
	default:
		return string(b)
	}
	b = b[2:]
	u := make([]uint16, len(b)/2)
	for i := range u {
		u[i] = order.Uint16(b[i*2:])
	}
	return string(utf16.Decode(u))
}

func encode(s string) []byte {
	ascii := true
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			ascii = false
			break
		}
	}
	if ascii {
		return []byte(s)
	}
	out := []byte{0xFF, 0xFE}
	for _, u := range utf16.Encode([]rune(s)) {
		out = binary.LittleEndian.AppendUint16(out, u)
	}
	return out
}

func (f *File) String() string {
	if len(f.lines) == 0 {
		return ""
	}
	return strings.Join(f.lines, "\n") + "\n"
}

// Save writes the file through a temporary file, so a crash can't truncate it.
func (f *File) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, encode(f.String()), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func section(line string) (string, bool) {
	s := strings.TrimSpace(line)
	if len(s) >= 2 && s[0] == '[' && s[len(s)-1] == ']' {
		return s[1 : len(s)-1], true
	}
	return "", false
}

func keyValue(line string) (string, string, bool) {
	s := strings.TrimSpace(line)
	if s == "" || s[0] == ';' || s[0] == '#' {
		return "", "", false
	}
	k, v, ok := strings.Cut(s, "=")
	return strings.TrimSpace(k), strings.TrimSpace(v), ok
}

func (f *File) Entries() []Entry {
	out := []Entry{}
	cur := ""
	for _, l := range f.lines {
		if s, ok := section(l); ok {
			cur = s
		} else if k, v, ok := keyValue(l); ok {
			out = append(out, Entry{cur, k, v})
		}
	}
	return out
}

// Get returns the last value of a key, which is the one the game uses.
func (f *File) Get(sec, key string) (string, bool) {
	val, found := "", false
	for _, e := range f.Entries() {
		if strings.EqualFold(e.Section, sec) && strings.EqualFold(e.Key, key) {
			val, found = e.Value, true
		}
	}
	return val, found
}

// Set replaces every occurrence of the key with a single one, or adds it.
func (f *File) Set(sec, key, value string) {
	line := key + "=" + value
	out := make([]string, 0, len(f.lines)+2)
	cur, placed, insertAt := "", false, -1
	for _, l := range f.lines {
		if s, ok := section(l); ok {
			cur = s
			out = append(out, l)
			if strings.EqualFold(cur, sec) {
				insertAt = len(out)
			}
			continue
		}
		if strings.EqualFold(cur, sec) {
			if k, _, ok := keyValue(l); ok && strings.EqualFold(k, key) {
				if !placed {
					out = append(out, line)
					placed = true
					insertAt = len(out)
				}
				continue
			}
			out = append(out, l)
			if strings.TrimSpace(l) != "" {
				insertAt = len(out)
			}
			continue
		}
		out = append(out, l)
	}
	if !placed {
		if insertAt < 0 {
			if len(out) > 0 && strings.TrimSpace(out[len(out)-1]) != "" {
				out = append(out, "")
			}
			out = append(out, "["+sec+"]", line)
		} else {
			out = append(out[:insertAt], append([]string{line}, out[insertAt:]...)...)
		}
	}
	f.lines = out
}

// Add appends another line for a key that may repeat.
func (f *File) Add(sec, key, value string) {
	const mark = "\x00new"
	f.Set(sec, mark, "")
	for i, l := range f.lines {
		if l == mark+"=" {
			f.lines[i] = key + "=" + value
		}
	}
}

// Delete removes every occurrence of the key.
func (f *File) Delete(sec, key string) {
	out := f.lines[:0:0]
	cur := ""
	for _, l := range f.lines {
		if s, ok := section(l); ok {
			cur = s
		} else if k, _, ok := keyValue(l); ok && strings.EqualFold(cur, sec) && strings.EqualFold(k, key) {
			continue
		}
		out = append(out, l)
	}
	f.lines = out
}
