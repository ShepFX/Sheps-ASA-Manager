// Package steam installs and updates the dedicated server through SteamCMD.
package steam

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ShepFX/sheps-asa-manager/internal/download"
	"github.com/ShepFX/sheps-asa-manager/internal/proc"
)

const AppID = "2430930"

// SteamCMD keeps shared state in its own folder and breaks if two copies run at once.
var mu sync.Mutex

type CMD struct {
	Dir string
	Log func(string)
}

func (c CMD) exe() string {
	if runtime.GOOS == "windows" {
		return filepath.Join(c.Dir, "steamcmd.exe")
	}
	return filepath.Join(c.Dir, "steamcmd.sh")
}

func (c CMD) ensure(ctx context.Context) error {
	if _, err := os.Stat(c.exe()); err == nil {
		return nil
	}
	c.Log("Downloading SteamCMD")
	base := "https://steamcdn-a.akamaihd.net/client/installer/"
	if runtime.GOOS == "windows" {
		zip := filepath.Join(c.Dir, "steamcmd.zip")
		if err := download.File(ctx, base+"steamcmd.zip", zip, nil); err != nil {
			return err
		}
		defer os.Remove(zip)
		return download.Unzip(zip, c.Dir)
	}
	tgz := filepath.Join(c.Dir, "steamcmd_linux.tar.gz")
	if err := download.File(ctx, base+"steamcmd_linux.tar.gz", tgz, nil); err != nil {
		return err
	}
	defer os.Remove(tgz)
	return download.Untar(tgz, c.Dir)
}

func (c CMD) run(ctx context.Context, line func(string), args ...string) error {
	cmd := exec.CommandContext(ctx, c.exe(), args...)
	cmd.Dir = c.Dir
	proc.Hide(cmd)
	cmd.WaitDelay = 5 * time.Second
	pr, pw := io.Pipe()
	cmd.Stdout, cmd.Stderr = pw, pw
	if err := cmd.Start(); err != nil {
		if runtime.GOOS == "linux" && errors.Is(err, os.ErrNotExist) {
			return errors.New("SteamCMD could not start; install the 32-bit runtime (Debian/Ubuntu: lib32gcc-s1, Fedora: glibc.i686 libstdc++.i686)")
		}
		return err
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		sc := bufio.NewScanner(pr)
		sc.Buffer(nil, 1<<20)
		sc.Split(splitCRLF)
		for sc.Scan() {
			if s := strings.TrimSpace(sc.Text()); s != "" {
				line(s)
			}
		}
		io.Copy(io.Discard, pr)
	}()
	err := cmd.Wait()
	pw.Close()
	<-done
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

// splitCRLF also breaks on bare carriage returns, which SteamCMD uses to redraw progress.
func splitCRLF(data []byte, eof bool) (int, []byte, error) {
	for i, b := range data {
		if b == '\n' || b == '\r' {
			return i + 1, data[:i], nil
		}
	}
	if eof && len(data) > 0 {
		return len(data), data, nil
	}
	return 0, nil, nil
}

var progressRE = regexp.MustCompile(`Update state \(0x[0-9a-fA-F]+\) ([^,]+), progress: ([\d.]+)`)

// ParseProgress reads lines like " Update state (0x61) downloading, progress: 12.34 (1 / 2)".
func ParseProgress(line string) (stage string, percent float64, ok bool) {
	m := progressRE.FindStringSubmatch(line)
	if m == nil {
		return "", 0, false
	}
	p, err := strconv.ParseFloat(m[2], 64)
	return m[1], p, err == nil
}

// Install downloads or updates the server in dir.
func (c CMD) Install(ctx context.Context, dir string, validate bool, progress func(stage string, percent float64)) error {
	mu.Lock()
	defer mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := c.ensure(ctx); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	args := []string{}
	if runtime.GOOS != "windows" {
		// Valve only publishes a Windows build of the server.
		args = append(args, "+@sSteamCmdForcePlatformType", "windows")
	}
	args = append(args, "+force_install_dir", dir, "+login", "anonymous", "+app_update", AppID)
	if validate {
		args = append(args, "validate")
	}
	args = append(args, "+quit")

	// The first run of a fresh SteamCMD updates itself and often fails the install.
	var last string
	for attempt := 1; ; attempt++ {
		ok := false
		err := c.run(ctx, func(l string) {
			if stage, p, isProgress := ParseProgress(l); isProgress {
				progress(stage, p)
				return
			}
			if strings.HasPrefix(l, "Success!") {
				ok = true
			}
			if strings.HasPrefix(l, "ERROR!") || strings.HasPrefix(l, "Error!") {
				last = l
			}
			c.Log(l)
		}, args...)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if ok {
			return nil
		}
		if attempt == 3 {
			if last != "" {
				return errors.New("SteamCMD: " + last)
			}
			return fmt.Errorf("SteamCMD did not finish the install (%v)", err)
		}
		c.Log("SteamCMD did not finish, trying again")
	}
}

var buildRE = regexp.MustCompile(`"buildid"\s+"(\d+)"`)

// InstalledBuild reads the build number Steam recorded for an install, or "".
func InstalledBuild(dir string) string {
	b, err := os.ReadFile(filepath.Join(dir, "steamapps", "appmanifest_"+AppID+".acf"))
	if err != nil {
		return ""
	}
	if m := buildRE.FindSubmatch(b); m != nil {
		return string(m[1])
	}
	return ""
}

var publicRE = regexp.MustCompile(`(?s)"branches"\s*\{\s*"public"\s*\{[^}]*?"buildid"\s+"(\d+)"`)

func ParseLatestBuild(info string) string {
	if m := publicRE.FindStringSubmatch(info); m != nil {
		return m[1]
	}
	return ""
}

// LatestBuild asks Steam for the current public build number.
func (c CMD) LatestBuild(ctx context.Context) (string, error) {
	mu.Lock()
	defer mu.Unlock()
	if err := c.ensure(ctx); err != nil {
		return "", err
	}
	var out strings.Builder
	err := c.run(ctx, func(l string) { out.WriteString(l + "\n") },
		"+login", "anonymous", "+app_info_update", "1", "+app_info_print", AppID, "+quit")
	if b := ParseLatestBuild(out.String()); b != "" {
		return b, nil
	}
	if err == nil {
		err = errors.New("Steam did not report a build number")
	}
	return "", err
}
