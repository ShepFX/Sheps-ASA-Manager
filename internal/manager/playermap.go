package manager

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ShepFX/sheps-asa-manager/internal/download"
	"github.com/ShepFX/sheps-asa-manager/internal/rcon"
	"github.com/ShepFX/sheps-asa-manager/internal/store"
)

// The game can't report where players are by itself. The CurseForge mod "ASA Companion
// Tracker" posts it every few seconds to the address in its INI section, so the manager
// loads that mod and answers in place of the mod's own website.
const (
	mapMod     = 1878739
	mapSection = "CompanionTracker"
	mapFresh   = 90 * time.Second
)

type bounds struct{ minX, minY, maxX, maxY float64 }

func square(half float64) bounds { return bounds{-half, -half, half, half} }

// layer is one picture. Genesis keeps its ocean high above the rest at the same coordinates.
type layer struct {
	name    string
	picture string
	area    bounds
	above   float64
}

var mapLayers = map[string][]layer{
	"TheIsland_WP":     {{picture: "TheIsland", area: square(342900)}},
	"TheCenter_WP":     {{picture: "TheCenter", area: bounds{-524364, -337215, 513040, 700189}}},
	"ScorchedEarth_WP": {{picture: "ScorchedEarth", area: bounds{-393650, -393650, 393750, 393750}}},
	"Ragnarok_WP":      {{picture: "Ragnarok", area: square(655000)}},
	"Aberration_WP":    {{picture: "Aberration", area: square(400000)}},
	"Extinction_WP":    {{picture: "Extinction", area: square(342900)}},
	"Valguero_WP":      {{picture: "Valguero", area: square(408000)}},
	"Astraeos_WP":      {{picture: "Astraeos", area: square(800000)}},
	"LostColony_WP":    {{picture: "LostColony", area: square(408000)}},
	"Dragontopia_WP":   {{picture: "Dragontopia", area: square(1900000)}},
	"Genesis_WP": {
		{name: "Main map", picture: "Genesis", area: square(410000), above: math.Inf(-1)},
		{name: "Ocean", picture: "GenesisOcean", area: square(1107500), above: 115000},
	},
}

type position struct {
	id      string
	x, y, z float64
}

type positions struct {
	at      time.Time
	area    *bounds // measured by the game, for maps that aren't in the table
	players []position
}

// MapURL is where people on the local network open the player map.
func (m *Manager) MapURL() string {
	host := lanAddress()
	if host == "" {
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, strconv.Itoa(m.Store.Settings().MapPort))
}

var axisRE = regexp.MustCompile(`(?:^|\s)([XYZ])=(-?\d+(?:\.\d+)?)`)

func axes(s string) map[string]float64 {
	out := map[string]float64{}
	for _, a := range axisRE.FindAllStringSubmatch(s, 3) {
		out[a[1]], _ = strconv.ParseFloat(a[2], 64)
	}
	return out
}

// measure works out the edges of a map from the mod's calibration record: the in-game
// latitude (X) and longitude (Y), in tenths, of 64 known points along the diagonal.
func measure(record string) *bounds {
	points := strings.Split(strings.TrimSuffix(record, ";"), ";")
	if len(points) != 64 {
		return nil
	}
	edges := func(axis string) (lo, hi float64, ok bool) {
		type sample struct{ world, gps float64 }
		var use []sample
		for i, p := range points {
			// The game cuts values off at 0 and 9999, so those say nothing.
			if v, found := axes(p)[axis]; found && v > 0 && v < 9999 {
				n := float64(i - 32)
				use = append(use, sample{n * math.Abs(n) * 4000, v / 10})
			}
		}
		if len(use) < 2 {
			return
		}
		a, b := use[0], use[len(use)-1]
		slope := (b.gps - a.gps) / (b.world - a.world)
		if slope <= 0 {
			return
		}
		lo = a.world - a.gps/slope
		return lo, lo + 100/slope, true
	}
	minY, maxY, ok1 := edges("X")
	minX, maxX, ok2 := edges("Y")
	if !ok1 || !ok2 {
		return nil
	}
	return &bounds{minX, minY, maxX, maxY}
}

// parseReport reads one message from the mod: records end with ~ and fields with |.
func parseReport(text string) (positions, bool) {
	out := positions{at: time.Now()}
	known := false
	for _, rec := range strings.Split(text, "~") {
		f := strings.Split(rec, "|")
		switch {
		case f[0] == "V" && len(f) >= 3:
			known = f[1] == "1"
		case f[0] == "RS" || f[0] == "I":
			return out, false // scan results and pictures come without players
		case f[0] == "C" && len(f) >= 2:
			out.area = measure(f[1])
		case f[0] == "P" && len(f) == 4 && len(out.players) < 1000:
			a := axes(f[3])
			if len(a) == 3 && (a["X"] != 0 || a["Y"] != 0 || a["Z"] != 0) {
				out.players = append(out.players, position{strings.ToLower(f[1]), a["X"], a["Y"], a["Z"]})
			}
		}
	}
	return out, known
}

var errReport = errors.New("not accepted")

// MapReport takes a message from the mod and returns the answer it expects.
func (m *Manager) MapReport(id, text string) (string, error) {
	s := m.Store.Server(id)
	first, _, _ := strings.Cut(text, "~")
	secret, ok := strings.CutPrefix(first, "K|")
	if s == nil || !s.PlayerMap || s.MapSecret == "" || !ok ||
		subtle.ConstantTimeCompare([]byte(secret), []byte(s.MapSecret)) != 1 {
		return "", errReport
	}
	if strings.TrimSuffix(strings.TrimPrefix(text, first+"~"), "~") == "Q|1" {
		// The mod asks what to do. No waypoints, and no need to scan the map for resources.
		return "G|0~N|" + s.Map + "~", nil
	}
	if p, ok := parseReport(text); ok {
		m.positionMu.Lock()
		m.positions[id] = p
		m.positionMu.Unlock()
	}
	return `{"accepted":true}`, nil
}

type MapPlayer struct {
	Name  string  `json:"name"`
	Layer int     `json:"layer"`
	X     float64 `json:"x"` // 0 to 1 across the picture
	Y     float64 `json:"y"`
	Lat   float64 `json:"lat"`
	Lon   float64 `json:"lon"`
}

type MapLayer struct {
	Name    string `json:"name"`
	Picture string `json:"picture"`
}

type MapView struct {
	ID      string      `json:"id"`
	Name    string      `json:"name"`
	Map     string      `json:"map"`
	Running bool        `json:"running"`
	Age     int         `json:"age"` // seconds since the game last reported, or -1
	Layers  []MapLayer  `json:"layers"`
	Players []MapPlayer `json:"players"`
}

// PlayerMaps is everything the player map shows. It leaves out player IDs, since anyone
// on the network can open it.
func (m *Manager) PlayerMaps() []MapView {
	out := []MapView{}
	for _, s := range m.Store.Servers() {
		i, _, err := m.get(s.ID)
		if !s.PlayerMap || err != nil {
			continue
		}
		i.mu.Lock()
		running, online := i.status == Running, i.players
		i.mu.Unlock()
		m.positionMu.Lock()
		p := m.positions[s.ID]
		m.positionMu.Unlock()
		out = append(out, mapView(s, running, online, p, time.Now()))
	}
	return out
}

func mapView(s *store.Server, running bool, online []rcon.Player, p positions, now time.Time) MapView {
	layers, known := mapLayers[s.Map]
	if !known {
		layers = []layer{{}}
	}
	v := MapView{ID: s.ID, Name: s.Name, Map: s.Map, Running: running, Age: -1, Layers: []MapLayer{}, Players: []MapPlayer{}}
	for _, l := range layers {
		v.Layers = append(v.Layers, MapLayer{l.name, l.picture})
	}
	if !running || p.at.IsZero() || p.at.Before(s.StartedAt) {
		return v
	}
	v.Age = int(now.Sub(p.at).Seconds())
	if now.Sub(p.at) > mapFresh || !known && p.area == nil {
		return v
	}
	names := map[string]string{}
	for _, o := range online {
		names[strings.ToLower(o.ID)] = o.Name
	}
	for _, at := range p.players {
		// The mod reports every 20 seconds or so, so it can still hold someone who just left.
		name, here := names[at.id]
		if !here {
			continue
		}
		n := 0
		for k, l := range layers {
			if at.z >= l.above {
				n = k
			}
		}
		area := layers[n].area
		if !known {
			area = *p.area
		}
		x := (at.x - area.minX) / (area.maxX - area.minX)
		y := (at.y - area.minY) / (area.maxY - area.minY)
		tenth := func(f float64) float64 { return math.Round(f*1000) / 10 }
		v.Players = append(v.Players, MapPlayer{name, n, x, y, tenth(y), tenth(x)})
	}
	return v
}

// The pictures are Studio Wildcard's artwork, so they aren't shipped with the manager.
// Each machine fetches the ones it shows, once, from the mod's public repository.
const pictureURL = "https://raw.githubusercontent.com/Shinygati/ASA-Companion-Tracker/dcb39230f3fe6be6ab070ca024359e423f56473a/website/art/maps/"

var pictureSums = map[string]string{
	"Aberration":    "c2b5b29141d09fd3e15c6a06f9dc7b35b653cfbd31ecadb9dda5b0487a4d742c",
	"Astraeos":      "73c027976d69379c4a99ca09a25bb4563651ee23b030b78488346e124917884a",
	"Dragontopia":   "68de5dcfcf99e03d03895cb065f2c43d20a3e4462d3ff20d33d1a1d875d05065",
	"Extinction":    "ba1173c2723c19a0777f5a256f168a6c2911ac97fd32cc9288d6e19c09597c66",
	"Genesis":       "ffa89833c698dd88d0c4646ff704539157ba3c4bbeb7ddadcdfc735673390cd8",
	"GenesisOcean":  "8b8dbe7a532649bce28a509d815542c41b919424fcd997b94d7ebab5621f2d9d",
	"LostColony":    "edb0031f87c75ca9970642af88e5e68c687558d1b96e56100dfcdb31b638507a",
	"Ragnarok":      "e967023994a6abdefcc5336adeeac249bf1b4065b618eca81fc3062038def3b6",
	"ScorchedEarth": "c10ae4d849d1a2e6c914546b40e544b7f7b18ffb785514051cc001b9919543b0",
	"TheCenter":     "2728ca3dcab78c635e42b0a445e15821a122fc21b1e1ccb45a0b0d98bc8bf270",
	"TheIsland":     "9d4b5ed4142beb4fd9d0fab252a2a8db7c60b71dde4f57bb63f2d51df62aee9f",
	"Valguero":      "2f930eeae842f844cd9419617951094498ce40d2b2058c9a31f7c87b91c963ef",
}

// MapPicture returns the path of a map's picture, downloading it the first time.
func (m *Manager) MapPicture(ctx context.Context, name string) (string, error) {
	sum, ok := pictureSums[name]
	if !ok {
		return "", errors.New("no such picture")
	}
	path := filepath.Join(m.Store.Dir, "maps", name+".webp")
	m.pictureMu.Lock()
	defer m.pictureMu.Unlock()
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}
	if time.Since(m.pictureBad[name]) < 5*time.Minute {
		return "", errors.New("the picture could not be downloaded")
	}
	err := func() error {
		ctx, stop := context.WithTimeout(ctx, time.Minute)
		defer stop()
		tmp := path + ".new"
		defer os.Remove(tmp)
		if err := download.File(ctx, pictureURL+name+".webp", tmp, nil); err != nil {
			return err
		}
		b, err := os.ReadFile(tmp)
		if err != nil {
			return err
		}
		if got := sha256.Sum256(b); hex.EncodeToString(got[:]) != sum {
			return fmt.Errorf("%s is not the expected picture", name)
		}
		return os.Rename(tmp, path)
	}()
	if err != nil {
		m.pictureBad[name] = time.Now()
		return "", err
	}
	return path, nil
}
