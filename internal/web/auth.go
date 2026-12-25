package web

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/ShepFX/sheps-asa-manager/internal/store"
)

const (
	cookieName  = "asa_session"
	sessionLife = 30 * 24 * time.Hour
)

type auth struct {
	st        *store.Store
	setupCode string

	mu    sync.Mutex
	fails map[string][]time.Time
}

func (a *auth) sign(expiry string) string {
	h := hmac.New(sha256.New, []byte(a.st.Settings().SessionSecret))
	h.Write([]byte(expiry))
	return hex.EncodeToString(h.Sum(nil))
}

func (a *auth) grant(w http.ResponseWriter, r *http.Request) {
	exp := strconv.FormatInt(time.Now().Add(sessionLife).Unix(), 10)
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: exp + "." + a.sign(exp), Path: "/", HttpOnly: true,
		Secure: r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https", SameSite: http.SameSiteStrictMode, MaxAge: int(sessionLife.Seconds())})
}

func (a *auth) session(r *http.Request) bool {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return false
	}
	exp, sig, _ := strings.Cut(c.Value, ".")
	n, err := strconv.ParseInt(exp, 10, 64)
	return err == nil && time.Now().Unix() < n && hmac.Equal([]byte(sig), []byte(a.sign(exp)))
}

func clientIP(r *http.Request) string {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return h
}

// local is true for a browser on this machine using a loopback address. The Host check
// stops a web page from reaching the manager through a domain that points at 127.0.0.1.
func local(r *http.Request) bool {
	ip := net.ParseIP(clientIP(r))
	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	h := net.ParseIP(host)
	return ip != nil && ip.IsLoopback() && (host == "localhost" || h != nil && h.IsLoopback())
}

// state is "ok", "login" or "setup".
func (a *auth) state(r *http.Request) string {
	if a.st.Settings().PasswordHash != "" {
		if a.session(r) {
			return "ok"
		}
		return "login"
	}
	if local(r) {
		return "ok"
	}
	return "setup"
}

var errTooMany = errors.New("Too many wrong attempts. Wait a minute and try again.")

func (a *auth) attempt(r *http.Request, ok func() bool) error {
	ip := clientIP(r)
	a.mu.Lock()
	recent := []time.Time{}
	for _, t := range a.fails[ip] {
		if time.Since(t) < time.Minute {
			recent = append(recent, t)
		}
	}
	if len(recent) >= 5 {
		a.mu.Unlock()
		return errTooMany
	}
	// Counted before checking, so parallel guesses can't slip past the limit.
	a.fails[ip] = append(recent, time.Now())
	a.mu.Unlock()
	if !ok() {
		return errors.New("That's not right")
	}
	a.mu.Lock()
	delete(a.fails, ip)
	a.mu.Unlock()
	return nil
}

func (a *auth) checkPassword(p string) bool {
	return bcrypt.CompareHashAndPassword([]byte(a.st.Settings().PasswordHash), []byte(p)) == nil
}

func (a *auth) checkCode(c string) bool {
	return a.setupCode != "" && subtle.ConstantTimeCompare([]byte(strings.TrimSpace(c)), []byte(a.setupCode)) == 1
}

// setPassword also signs out every other browser.
func (a *auth) setPassword(p string) error {
	if len(p) < 8 || len(p) > 72 {
		return errors.New("Use a password of 8 to 72 characters")
	}
	h, err := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return a.st.UpdateSettings(func(s *store.Settings) {
		s.PasswordHash = string(h)
		s.SessionSecret = store.NewID() + store.NewID() + store.NewID() + store.NewID()
	})
}
