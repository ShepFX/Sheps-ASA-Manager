package manager

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"os"
	"path/filepath"

	"github.com/ShepFX/sheps-asa-manager/internal/store"
)

// MaxPicture is far more than the browser sends, because it shrinks pictures first.
const MaxPicture = 512 << 10

// PicturePath is where a server's own picture is kept.
func (m *Manager) PicturePath(id string) string {
	return filepath.Join(m.Store.Dir, "pictures", id)
}

// PictureType names the kind of picture, or "" if it isn't one the manager accepts.
func PictureType(b []byte) string {
	switch t := http.DetectContentType(b); t {
	case "image/png", "image/jpeg", "image/webp":
		return t
	}
	return ""
}

// SetPicture keeps a picture for a server. An empty one brings back the map's letters.
func (m *Manager) SetPicture(id string, b []byte) error {
	if m.Store.Server(id) == nil {
		return errors.New("no such server")
	}
	version, path := "", m.PicturePath(id)
	if len(b) == 0 {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	} else {
		if len(b) > MaxPicture || PictureType(b) == "" {
			return errors.New("Choose a PNG, JPEG or WebP picture")
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return err
		}
		if old, err := os.ReadFile(path); err != nil || !bytes.Equal(old, b) {
			if err := os.WriteFile(path+".tmp", b, 0o600); err != nil {
				return err
			}
			if err := os.Rename(path+".tmp", path); err != nil {
				return err
			}
		}
		sum := sha256.Sum256(b)
		version = hex.EncodeToString(sum[:6])
	}
	err := m.Store.UpdateServer(id, func(s *store.Server) error {
		s.Picture = version
		return nil
	})
	m.Push(id)
	return err
}
