package web

import (
	"errors"
	"io"
	"net/http"
	"os"

	"github.com/ShepFX/sheps-asa-manager/internal/manager"
)

// serverPicture serves a server's own picture to anyone who may see the server.
func (a *api) serverPicture(w http.ResponseWriter, r *http.Request) {
	u, id := a.auth.who(r), r.PathValue("id")
	if u == nil {
		fail(w, http.StatusUnauthorized, errors.New("Sign in first"))
		return
	}
	// Looking the server up first keeps made-up names away from the disk.
	if a.m.Store.Server(id) == nil || !u.sees(id) {
		http.NotFound(w, r)
		return
	}
	b, err := os.ReadFile(a.m.PicturePath(id))
	kind := manager.PictureType(b)
	if err != nil || kind == "" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", kind)
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable") // the address changes with the picture
	w.Write(b)
}

func (a *api) setPicture(w http.ResponseWriter, r *http.Request) (any, error) {
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, manager.MaxPicture))
	if err != nil {
		return nil, errors.New("That picture is too large")
	}
	if len(b) == 0 {
		return nil, errors.New("Choose a picture")
	}
	return nil, a.m.SetPicture(r.PathValue("id"), b)
}
