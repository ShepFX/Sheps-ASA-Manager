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

// grant signs a browser in, as a helper when one is given and otherwise as the owner.
func (a *auth) grant(w http.ResponseWriter, r *http.Request, h *store.Helper) {
	exp := strconv.FormatInt(time.Now().Add(sessionLife).Unix(), 10)
	value := exp + "." + a.sign(exp)
	if h != nil {
		value = exp + "." + a.sign(helperKey(h, exp)) + "." + h.ID
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: value, Path: "/", HttpOnly: true,
		Secure: r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https", SameSite: http.SameSiteStrictMode, MaxAge: int(sessionLife.Seconds())})
}

// session is the user a browser signed in as, or nil.
func (a *auth) session(r *http.Request) *user {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return nil
	}
	exp, rest, _ := strings.Cut(c.Value, ".")
	sig, id, isHelper := strings.Cut(rest, ".")
	if n, err := strconv.ParseInt(exp, 10, 64); err != nil || time.Now().Unix() >= n {
		return nil
	}
	if !isHelper {
		if hmac.Equal([]byte(sig), []byte(a.sign(exp))) {
			return &user{Owner: true}
		}
		return nil
	}
	for _, h := range a.st.Settings().Helpers {
		if h.ID == id && hmac.Equal([]byte(sig), []byte(a.sign(helperKey(&h, exp)))) {
			return &user{Name: h.Name, Can: h.Can, servers: h.Servers}
		}
	}
	return nil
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

// who is the user behind a request, or nil when they have to sign in.
func (a *auth) who(r *http.Request) *user {
	if a.st.Settings().PasswordHash != "" {
		return a.session(r)
	}
	if local(r) {
		return &user{Owner: true}
	}
	return nil
}

// state is "ok", "login" or "setup".
func (a *auth) state(r *http.Request) string {
	if a.who(r) != nil {
		return "ok"
	}
	if a.st.Settings().PasswordHash != "" {
		return "login"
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

func hashPassword(p string) (string, error) {
	if len(p) < 8 || len(p) > 72 {
		return "", errors.New("Use a password of 8 to 72 characters")
	}
	h, err := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
	return string(h), err
}

// setPassword also signs out every other browser.
func (a *auth) setPassword(p string) error {
	h, err := hashPassword(p)
	if err != nil {
		return err
	}
	return a.st.UpdateSettings(func(s *store.Settings) {
		s.PasswordHash = h
		s.SessionSecret = store.NewID() + store.NewID() + store.NewID() + store.NewID()
	})
}
