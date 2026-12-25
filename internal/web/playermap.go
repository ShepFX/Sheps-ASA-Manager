package web

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/ShepFX/sheps-asa-manager/internal/manager"
)

func picture(m *manager.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name, _ := strings.CutSuffix(r.PathValue("file"), ".webp")
		// Not the request's context: the next visitor needs the picture too.
		path, err := m.MapPicture(context.WithoutCancel(r.Context()), name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=604800")
		w.Header().Set("Content-Type", "image/webp")
		http.ServeFile(w, r, path)
	}
}

// MapHandler is the player map on its own: read only, and nothing else from the manager.
func MapHandler(m *manager.Manager, ui fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFileFS(w, r, ui, "map.html")
	})
	files := http.FileServerFS(ui)
	mux.HandleFunc("GET /assets/{file}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("file") == "" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		files.ServeHTTP(w, r)
	})
	mux.Handle("GET /icon.svg", files)
	mux.Handle("GET /theme.js", files)
	mux.HandleFunc("GET /maps/{file}", picture(m))
	mux.HandleFunc("GET /api/map", func(w http.ResponseWriter, _ *http.Request) { reply(w, http.StatusOK, m.PlayerMaps()) })
	mux.HandleFunc("POST /api/mod", func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 5<<20))
		if err != nil {
			fail(w, http.StatusRequestEntityTooLarge, errors.New("too large"))
			return
		}
		answer, err := m.MapReport(r.URL.Query().Get("server"), string(b))
		if err != nil {
			fail(w, http.StatusUnauthorized, err)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		io.WriteString(w, answer)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !m.Store.Settings().MapPublic && !private(clientIP(r)) && !sameMachine(r) {
			fail(w, http.StatusForbidden, errors.New("This map can only be opened from the server's own network"))
			return
		}
		secure(w.Header())
		mux.ServeHTTP(w, r)
	})
}

// sameMachine covers a rented server without a private address: the game on it calls from
// the very address it is calling.
func sameMachine(r *http.Request) bool {
	at, ok := r.Context().Value(http.LocalAddrContextKey).(*net.TCPAddr)
	return ok && at.IP.Equal(net.ParseIP(clientIP(r)))
}

var sharedNet = netip.MustParsePrefix("100.64.0.0/10") // Tailscale and similar

func private(ip string) bool {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return false
	}
	a = a.Unmap()
	return a.IsLoopback() || a.IsPrivate() || a.IsLinkLocalUnicast() || sharedNet.Contains(a)
}

// ServeMap keeps the player map's own port open while at least one server uses it.
func ServeMap(ctx context.Context, m *manager.Manager, ui fs.FS) {
	h := MapHandler(m, ui)
	var srv *http.Server
	port, failed := 0, 0
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	for {
		want := 0
		for _, s := range m.Store.Servers() {
			if s.PlayerMap {
				want = m.Store.Settings().MapPort
			}
		}
		if want != port {
			if srv != nil {
				srv.Close()
				srv = nil
			}
			port = 0
			if want != 0 {
				ln, err := net.Listen("tcp", ":"+strconv.Itoa(want))
				if err == nil {
					srv = &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: time.Minute, IdleTimeout: 2 * time.Minute}
					go srv.Serve(ln)
					port, failed = want, 0
					log.Printf("Player map is at %s", m.MapURL())
				} else if failed != want {
					failed = want
					log.Printf("The player map could not open port %d: %v", want, err)
				}
				m.SetMapError(err)
			}
		}
		select {
		case <-ctx.Done():
			if srv != nil {
				srv.Close()
			}
			return
		case <-tick.C:
		}
	}
}
