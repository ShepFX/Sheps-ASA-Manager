// Package proton runs the Windows server on Linux with GE-Proton.
package proton

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/ShepFX/sheps-asa-manager/internal/download"
)

var mu sync.Mutex

var versionRE = regexp.MustCompile(`^GE-Proton[0-9]+-[0-9]+$`)

func ValidVersion(v string) bool { return versionRE.MatchString(v) }

// Ensure returns the path of the proton script, downloading the release if needed.
func Ensure(ctx context.Context, dir, version string, log func(string), progress func(int)) (string, error) {
	mu.Lock()
	defer mu.Unlock()
	if !ValidVersion(version) {
		return "", fmt.Errorf("%q is not a GE-Proton release name", version)
	}
	script := filepath.Join(dir, version, "proton")
	if _, err := os.Stat(script); err == nil {
		return script, nil
	}
	base := "https://github.com/GloriousEggroll/proton-ge-custom/releases/download/" + version + "/" + version
	log("Downloading " + version + " (about 500 MB)")
	want, err := checksum(ctx, base+".sha512sum")
	if err != nil {
		return "", err
	}
	tgz := filepath.Join(dir, version+".tar.gz")
	defer os.Remove(tgz)
	if err := download.File(ctx, base+".tar.gz", tgz, progress); err != nil {
		return "", err
	}
	got, err := sum(tgz)
	if err != nil {
		return "", err
	}
	if got != want {
		return "", errors.New("the Proton download does not match its published checksum")
	}
	log("Unpacking " + version)
	// Unpack beside the target and rename, so a half-unpacked copy is never used.
	tmp := filepath.Join(dir, version+".unpack")
	os.RemoveAll(tmp)
	defer os.RemoveAll(tmp)
	if err := download.Untar(tgz, tmp); err != nil {
		return "", err
	}
	if err := os.Rename(filepath.Join(tmp, version), filepath.Join(dir, version)); err != nil {
		return "", err
	}
	return script, nil
}

func checksum(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 4096))
	if err != nil {
		return "", err
	}
	f := strings.Fields(string(b))
	if res.StatusCode != http.StatusOK || len(f) == 0 || len(f[0]) != 128 {
		return "", fmt.Errorf("could not get the Proton checksum: %s", res.Status)
	}
	return strings.ToLower(f[0]), nil
}

func sum(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha512.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Env is what proton needs when Steam itself is not there to set it.
func Env(prefix, steamDir string) ([]string, error) {
	for _, d := range []string{prefix, steamDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return nil, err
		}
	}
	env := []string{
		"STEAM_COMPAT_DATA_PATH=" + prefix,
		"STEAM_COMPAT_CLIENT_INSTALL_PATH=" + steamDir,
		"SteamAppId=2430930",
		"PROTON_USE_XALIA=0",
	}
	if os.Getenv("XDG_RUNTIME_DIR") == "" {
		run := filepath.Join(prefix, "run")
		if err := os.MkdirAll(run, 0o700); err != nil {
			return nil, err
		}
		env = append(env, "XDG_RUNTIME_DIR="+run)
	}
	return env, nil
}
