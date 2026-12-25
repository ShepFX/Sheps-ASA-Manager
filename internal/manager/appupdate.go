package manager

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	appReleases = "https://github.com/ShepFX/sheps-asa-manager/releases/latest"
	appEvery    = 12 * time.Hour
)

// A variable, so that a test can answer in place of GitHub.
var appLatest = "https://api.github.com/repos/ShepFX/sheps-asa-manager/releases/latest"

var versionRE = regexp.MustCompile(`^v?\d{1,6}(\.\d{1,6}){1,2}$`)

// SetVersion says which version of the manager this is.
func (m *Manager) SetVersion(v string) {
	m.hostMu.Lock()
	defer m.hostMu.Unlock()
	m.version = v
}

// newer reports whether latest comes after have. Development builds have no number to compare.
func newer(have, latest string) bool {
	if !versionRE.MatchString(have) || !versionRE.MatchString(latest) {
		return false
	}
	split := func(v string) (n [3]int) {
		for i, p := range strings.Split(strings.TrimPrefix(v, "v"), ".") {
			n[i], _ = strconv.Atoi(p)
		}
		return n
	}
	a, b := split(have), split(latest)
	for i := range a {
		if a[i] != b[i] {
			return b[i] > a[i]
		}
	}
	return false
}

// checkApp asks GitHub for the newest release of the manager itself.
func (m *Manager) checkApp(ctx context.Context) error {
	m.hostMu.Lock()
	have := m.version
	off := m.Store.Settings().AppCheckOff
	if off {
		m.appUpdate = ""
	}
	m.hostMu.Unlock()
	if off || !versionRE.MatchString(have) {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, appLatest, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "sheps-asa-manager")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return errors.New("Could not reach GitHub to look for a new version of the manager")
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return nil // nothing has been released, or the project is private
	}
	if res.StatusCode != http.StatusOK {
		return errors.New("GitHub could not say which version of the manager is newest: " + res.Status)
	}
	var latest struct {
		Tag string `json:"tag_name"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&latest); err != nil {
		return err
	}
	m.hostMu.Lock()
	m.appUpdate = ""
	if newer(have, latest.Tag) {
		m.appUpdate = strings.TrimPrefix(latest.Tag, "v")
	}
	m.hostMu.Unlock()
	return nil
}
