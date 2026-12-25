package manager

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/ShepFX/sheps-asa-manager/internal/download"
	"github.com/ShepFX/sheps-asa-manager/internal/store"
)

func (i *instance) prerequisites(context.Context) error { return nil }

const xaudioURL = "https://api.nuget.org/v3-flatcontainer/microsoft.xaudio2.redist/1.2.11/microsoft.xaudio2.redist.1.2.11.nupkg"

// patch works around two problems the Windows server has under Proton. Updates undo
// both, so it runs before every start.
func (i *instance) patch(ctx context.Context, s *store.Server) error {
	// Shipped by accident since build 74.24; loading it crashes the server.
	if err := os.Remove(filepath.Join(binDir(s), "steamclient64.dll")); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	// Since build 77.34 some mods need the real XAudio2 instead of Wine's.
	dst := filepath.Join(binDir(s), "xaudio2_9.dll")
	if _, err := os.Stat(dst); err == nil {
		return nil
	}
	dir := filepath.Join(i.m.Store.Dir, "xaudio2")
	dll := filepath.Join(dir, "build", "native", "release", "bin", "x64", "xaudio2_9redist.dll")
	if _, err := os.Stat(dll); err != nil {
		pkg := filepath.Join(i.m.Store.Dir, "xaudio2.nupkg")
		defer os.Remove(pkg)
		if err = download.File(ctx, xaudioURL, pkg, nil); err == nil {
			err = download.Unzip(pkg, dir)
		}
		if err != nil {
			// Most servers run without it.
			i.say("manager", "Could not fetch Microsoft XAudio2, some mods may crash: "+err.Error())
			return ctx.Err()
		}
	}
	b, err := os.ReadFile(dll)
	if err != nil {
		i.say("manager", "The XAudio2 package has an unexpected layout, so it was skipped")
		return nil
	}
	return os.WriteFile(dst, b, 0o644)
}
