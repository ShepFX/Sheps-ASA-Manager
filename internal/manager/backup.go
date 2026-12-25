package manager

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/ShepFX/sheps-asa-manager/internal/download"
	"github.com/ShepFX/sheps-asa-manager/internal/store"
)

type Backup struct {
	File   string    `json:"file"`
	Time   time.Time `json:"time"`
	Size   int64     `json:"size"`
	Reason string    `json:"reason"`
}

const stamp = "20060102-150405"

var (
	backupRE = regexp.MustCompile(`^(\d{8}-\d{6})_([a-z-]+)\.zip$`)
	// The game keeps its own dated copies beside the live save.
	gameCopyRE = regexp.MustCompile(`_\d{2}\.\d{2}\.\d{4}_`)
)

func (m *Manager) backupDir(id string) string {
	return filepath.Join(m.Store.Settings().BackupDir, id)
}

// saveRoots are the folders under Saved that hold the world and mod data.
func saveRoots(s *store.Server) []string {
	dir := s.AltSaveDir
	if dir == "" {
		dir = "SavedArks"
	}
	return []string{dir, "SaveGames"}
}

func skipSave(name string) bool {
	l := strings.ToLower(name)
	return strings.HasSuffix(l, ".bak") || strings.HasSuffix(l, ".tmp") || gameCopyRE.MatchString(name)
}

// eachSave calls fn for every live save file with its path relative to Saved.
func eachSave(s *store.Server, fn func(full, rel string) error) error {
	base := savedDir(s)
	for _, root := range saveRoots(s) {
		err := filepath.WalkDir(filepath.Join(base, root), func(p string, d fs.DirEntry, err error) error {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			if err != nil {
				return err
			}
			if !d.Type().IsRegular() || skipSave(d.Name()) {
				return nil
			}
			rel, err := filepath.Rel(base, p)
			if err != nil {
				return err
			}
			return fn(p, filepath.ToSlash(rel))
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func addFile(z *zip.Writer, full, name string) error {
	f, err := os.Open(full)
	if errors.Is(err, fs.ErrNotExist) {
		return nil // the game replaced it while we were walking
	}
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	w, err := z.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: st.ModTime()})
	if err != nil {
		return err
	}
	_, err = io.Copy(w, f)
	return err
}

func (m *Manager) createBackup(s *store.Server, reason string) (string, error) {
	dir := m.backupDir(s.ID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	var name string
	for t := time.Now(); ; t = t.Add(time.Second) {
		name = t.Format(stamp) + "_" + reason + ".zip"
		if m, _ := filepath.Glob(filepath.Join(dir, t.Format(stamp)+"_*.zip")); len(m) == 0 {
			break
		}
	}
	tmp := filepath.Join(dir, name+".part")
	defer os.Remove(tmp)
	f, err := os.Create(tmp)
	if err != nil {
		return "", err
	}
	z := zip.NewWriter(f)
	n := 0
	err = eachSave(s, func(full, rel string) error {
		n++
		return addFile(z, full, "saved/"+rel)
	})
	if err == nil {
		for key, file := range ConfigFiles {
			if err = addFile(z, m.configPath(s.ID, key), "config/"+file); err != nil {
				break
			}
		}
	}
	if cerr := z.Close(); err == nil {
		err = cerr
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", err
	}
	if n == 0 {
		return "", errNoSaves
	}
	if err := os.Rename(tmp, filepath.Join(dir, name)); err != nil {
		return "", err
	}
	m.prune(s)
	return name, nil
}

var errNoSaves = errors.New("there is no saved world to back up yet")

func (m *Manager) prune(s *store.Server) {
	list, err := m.Backups(s.ID)
	if err != nil {
		return
	}
	for i := max(1, s.BackupKeep); i < len(list); i++ {
		os.Remove(filepath.Join(m.backupDir(s.ID), list[i].File))
	}
}

// Backups lists a server's backups, newest first.
func (m *Manager) Backups(id string) ([]Backup, error) {
	out := []Backup{}
	es, err := os.ReadDir(m.backupDir(id))
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	for _, e := range es {
		g := backupRE.FindStringSubmatch(e.Name())
		if g == nil {
			continue
		}
		t, err := time.ParseInLocation(stamp, g[1], time.Local)
		if err != nil {
			continue
		}
		if st, err := e.Info(); err == nil {
			out = append(out, Backup{e.Name(), t, st.Size(), g[2]})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].File > out[j].File })
	return out, nil
}

// BackupPath resolves a backup name, refusing anything that is not one.
func (m *Manager) BackupPath(id, file string) (string, error) {
	if !backupRE.MatchString(file) {
		return "", errors.New("no such backup")
	}
	p := filepath.Join(m.backupDir(id), file)
	if _, err := os.Stat(p); err != nil {
		return "", errors.New("no such backup")
	}
	return p, nil
}

// restoreBackup replaces the live save. It unpacks everything first, so a damaged
// archive leaves the current world alone.
func (m *Manager) restoreBackup(s *store.Server, file string, withConfig bool) error {
	src, err := m.BackupPath(s.ID, file)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(savedDir(s), 0o755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(savedDir(s), "restore-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := download.Unzip(src, tmp); err != nil {
		return fmt.Errorf("could not read the backup: %w", err)
	}
	var old []string
	if err := eachSave(s, func(full, _ string) error { old = append(old, full); return nil }); err != nil {
		return err
	}
	for _, p := range old {
		if err := os.Remove(p); err != nil {
			return err
		}
	}
	unpacked := filepath.Join(tmp, "saved")
	err = filepath.WalkDir(unpacked, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(unpacked, p)
		if err != nil {
			return err
		}
		// A backup taken before the save folder was renamed goes to the current one.
		parts := strings.SplitN(filepath.ToSlash(rel), "/", 2)
		if parts[0] != "SaveGames" && len(parts) == 2 {
			rel = filepath.FromSlash(path.Join(saveRoots(s)[0], parts[1]))
		}
		dst := filepath.Join(savedDir(s), rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		return os.Rename(p, dst)
	})
	if err != nil {
		return err
	}
	if withConfig {
		for key, name := range ConfigFiles {
			b, err := os.ReadFile(filepath.Join(tmp, "config", name))
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(m.configPath(s.ID, key)), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(m.configPath(s.ID, key), b, 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}
