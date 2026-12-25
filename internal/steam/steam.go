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
	"sync/atomic"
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

// installArgs names the branch only when it matters: to leave the normal one or to come back.
func installArgs(dir, branch string, validate bool) []string {
	args := []string{"+force_install_dir", dir, "+login", "anonymous", "+app_update", AppID}
	if branch != Stable || InstalledBranch(dir) != Stable {
		args = append(args, "-beta", branch)
	}
	if validate {
		args = append(args, "validate")
	}
	return append(args, "+quit")
}

// Install downloads or updates the server in dir.
func (c CMD) Install(ctx context.Context, dir, branch string, validate bool, progress func(stage string, percent float64)) error {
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
	args = append(args, installArgs(dir, branch, validate)...)

	// The first run of a fresh SteamCMD updates itself and often fails the install.
	var last string
	for attempt := 1; ; attempt++ {
		ok := false
		var live atomic.Bool
		watch, stop := context.WithCancel(ctx)
		go c.follow(watch, 500*time.Millisecond, dir, &live, progress)
		err := c.run(ctx, func(l string) {
			if stage, p, isProgress := ParseProgress(l); isProgress {
				if !live.Load() {
					progress(stage, p)
				}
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
		stop()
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
	// Steam writes 0 until the first install is complete.
	if m := buildRE.FindSubmatch(b); m != nil && string(m[1]) != "0" {
		return string(m[1])
	}
	return ""
}

// InstalledBranch reads which branch Steam last installed, "public" being the normal one.
func InstalledBranch(dir string) string {
	b, err := os.ReadFile(filepath.Join(dir, "steamapps", "appmanifest_"+AppID+".acf"))
	if err != nil {
		return Stable
	}
	if m := betaRE.FindSubmatch(b); m != nil && len(m[1]) > 0 {
		return string(m[1])
	}
	return Stable
}

var betaRE = regexp.MustCompile(`(?i)"betakey"\s+"([^"]*)"`)

const (
	Stable       = "public"
	Experimental = "public_test_realm"
)

// Branch is one version line of the server that anyone may install.
type Branch struct {
	Name    string `json:"name"`
	Build   string `json:"build"`
	Note    string `json:"note"`
	Updated int64  `json:"updated"`
}

var tokenRE = regexp.MustCompile(`"((?:[^"\\]|\\.)*)"|[{}]`)

// ParseBranches reads the "branches" block of SteamCMD's app info. It leaves out
// branches that need a password.
func ParseBranches(info string) []Branch {
	_, info, ok := strings.Cut(info, `"branches"`)
	if !ok {
		return nil
	}
	var out []Branch
	var cur Branch
	locked, depth, key := false, 0, ""
	for _, t := range tokenRE.FindAllStringSubmatch(info, -1) {
		switch {
		case t[0] == "{":
			depth++
			if depth == 2 {
				cur, locked = Branch{Name: key}, false
			}
			key = ""
		case t[0] == "}":
			if depth == 2 && !locked && cur.Build != "" {
				out = append(out, cur)
			}
			depth--
			if depth <= 0 {
				return out
			}
		case key == "":
			key = t[1]
		default:
			if depth == 2 {
				switch key {
				case "buildid":
					cur.Build = t[1]
				case "description":
					cur.Note = t[1]
				case "timeupdated":
					cur.Updated, _ = strconv.ParseInt(t[1], 10, 64)
				case "pwdrequired":
					locked = t[1] == "1"
				}
			}
			key = ""
		}
	}
	return out
}

// Branches asks Steam which versions of the server there are.
func (c CMD) Branches(ctx context.Context) ([]Branch, error) {
	mu.Lock()
	defer mu.Unlock()
	if err := c.ensure(ctx); err != nil {
		return nil, err
	}
	var out strings.Builder
	err := c.run(ctx, func(l string) { out.WriteString(l + "\n") },
		"+login", "anonymous", "+app_info_update", "1", "+app_info_print", AppID, "+quit")
	if b := ParseBranches(out.String()); len(b) > 0 {
		return b, nil
	}
	if err == nil {
		err = errors.New("Steam did not report any versions")
	}
	return nil, err
}
