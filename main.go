// Shep's ASA Manager runs ARK: Survival Ascended servers on Windows and Linux.
package main

import (
	"context"
	"embed"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"time"

	"github.com/ShepFX/sheps-asa-manager/internal/manager"
	"github.com/ShepFX/sheps-asa-manager/internal/store"
	"github.com/ShepFX/sheps-asa-manager/internal/web"
)

//go:embed all:web/dist
var dist embed.FS

var version = "dev"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func dataDir() string {
	if runtime.GOOS == "windows" {
		// Kept off the roaming profile: a server install is tens of gigabytes.
		return filepath.Join(os.Getenv("LOCALAPPDATA"), "ShepsASAManager")
	}
	if d := os.Getenv("XDG_DATA_HOME"); d != "" {
		return filepath.Join(d, "sheps-asa-manager")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "sheps-asa-manager")
}

func run() error {
	listen := flag.String("listen", "127.0.0.1:8470", "address to serve on; use 0.0.0.0:8470 to reach it from other machines")
	dir := flag.String("data", dataDir(), "folder for settings, servers and backups")
	noBrowser := flag.Bool("no-browser", false, "do not open a browser")
	showVersion := flag.Bool("version", false, "print the version")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return nil
	}

	// Listen first: a second copy must fail here, before it touches any data.
	ln, err := net.Listen("tcp", *listen)
	if err != nil {
		return fmt.Errorf("could not listen on %s (is the manager already running?): %w", *listen, err)
	}
	st, err := store.Open(*dir)
	if err != nil {
		return err
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	addr := ln.Addr().(*net.TCPAddr)
	self := net.JoinHostPort("127.0.0.1", strconv.Itoa(addr.Port))
	if !addr.IP.IsUnspecified() && !addr.IP.IsLoopback() {
		self = addr.String()
	}
	m := manager.New(ctx, st, "http://"+self)

	m.SetVersion(version)
	code := ""
	if !addr.IP.IsLoopback() && st.Settings().PasswordHash == "" {
		code = store.NewID()
		log.Printf("No password is set yet. Setup code: %s", code)
	}
	ui, err := fs.Sub(dist, "web/dist")
	if err != nil {
		return err
	}
	go web.ServeMap(ctx, m, ui)
	srv := &http.Server{Handler: web.Handler(m, ui, version, code), ReadHeaderTimeout: 10 * time.Second,
		BaseContext: func(net.Listener) context.Context { return ctx }}
	url := fmt.Sprintf("http://localhost:%d", addr.Port)
	log.Printf("Shep's ASA Manager %s is at %s", version, url)
	log.Printf("Data folder: %s", st.Dir)
	if !*noBrowser {
		openBrowser(url)
	}
	go func() {
		<-ctx.Done()
		c, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		srv.Shutdown(c)
	}()
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	log.Print("Stopped. Game servers keep running and will be picked up again.")
	return nil
}

func openBrowser(url string) {
	if runtime.GOOS == "windows" {
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	} else if os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != "" {
		exec.Command("xdg-open", url).Start()
	}
}
