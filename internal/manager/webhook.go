package manager

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ShepFX/sheps-asa-manager/internal/store"
)

// webhookEvents holds the sentence and colour of each event. %s is the player.
var webhookEvents = map[string]struct {
	text  string
	color int
}{
	"start":         {"Server is online", 0x4CAF7D},
	"stop":          {"Server stopped", 0x8A9099},
	"crash":         {"Server crashed", 0xD9534F},
	"update":        {"Server updated", 0x5B9BD5},
	"backup":        {"Backup created", 0x5B9BD5},
	"backup-failed": {"Backup failed", 0xD9534F},
	"join":          {"%s joined", 0x4CAF7D},
	"leave":         {"%s left", 0x8A9099},
	"chat":          {"%s", 0x8A9099},
	"admin":         {"Admin action", 0xE0A84C},
	"test":          {"Test message", 0x5B9BD5},
}

type event struct {
	Event   string       `json:"event"`
	Title   string       `json:"title"`
	Text    string       `json:"text"`
	Player  string       `json:"player,omitempty"`
	Players int          `json:"playersOnline"`
	Server  *eventServer `json:"server"`
	Time    string       `json:"time"`
}

type eventServer struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Map  string `json:"map"`
}

type delivery struct {
	hook store.Webhook
	what event
	from *instance
}

// CheckWebhook tidies a webhook and reports what is wrong with it.
func CheckWebhook(w *store.Webhook) error {
	w.Name, w.URL = strings.TrimSpace(w.Name), strings.TrimSpace(w.URL)
	if w.ID == "" {
		w.ID = store.NewID()
	}
	u, err := url.Parse(w.URL)
	if err != nil || u.Host == "" || u.Scheme != "https" && u.Scheme != "http" {
		return errors.New("A webhook address starts with https:// or http://")
	}
	for _, e := range w.Events {
		if _, ok := webhookEvents[e]; !ok || e == "test" {
			return fmt.Errorf("Unknown webhook event %q", e)
		}
	}
	return nil
}

func isDiscord(address string) bool {
	u, err := url.Parse(address)
	return err == nil && (u.Hostname() == "discord.com" || u.Hostname() == "discordapp.com" || strings.HasSuffix(u.Hostname(), ".discord.com")) &&
		strings.HasPrefix(u.Path, "/api/")
}

func (m *Manager) wantsEvent(server, name string) []store.Webhook {
	var out []store.Webhook
	for _, w := range m.Store.Settings().Webhooks {
		if w.Enabled && slices.Contains(w.Events, name) && (len(w.Servers) == 0 || slices.Contains(w.Servers, server)) {
			out = append(out, w)
		}
	}
	return out
}

// emit tells every webhook that wants this event. It never waits for the network.
func (i *instance) emit(name, player, text string) {
	hooks := i.m.wantsEvent(i.id, name)
	s := i.m.Store.Server(i.id)
	if s == nil || len(hooks) == 0 {
		return
	}
	i.mu.Lock()
	online := len(i.players)
	i.mu.Unlock()
	title := webhookEvents[name].text
	if strings.Contains(title, "%s") {
		title = fmt.Sprintf(title, player)
	}
	e := event{Event: name, Title: title, Text: text, Player: player, Players: online,
		Server: &eventServer{s.ID, s.Name, s.Map}, Time: time.Now().UTC().Format(time.RFC3339)}
	for _, w := range hooks {
		select {
		case i.m.hooks <- delivery{w, e, i}:
		default:
			i.say("manager", "Too many webhook messages are waiting, so one was dropped")
		}
	}
}

// hookLoop sends one message at a time, so they arrive in order.
func (m *Manager) hookLoop() {
	for {
		select {
		case <-m.ctx.Done():
			return
		case d := <-m.hooks:
			if err := sendWebhook(m.ctx, d.hook, d.what); err != nil && m.ctx.Err() == nil {
				d.from.say("manager", "Webhook "+d.hook.Name+" failed: "+err.Error())
			}
		}
	}
}

func (m *Manager) TestWebhook(ctx context.Context, w store.Webhook) error {
	return sendWebhook(ctx, w, event{Event: "test", Title: webhookEvents["test"].text, Text: "Shep's ASA Manager can post here.",
		Time: time.Now().UTC().Format(time.RFC3339)})
}

func webhookBody(w store.Webhook, e event) []byte {
	var v any = e
	if isDiscord(w.URL) {
		cut := func(s string, n int) string {
			if r := []rune(s); len(r) > n {
				return string(r[:n-1]) + "…"
			}
			return s
		}
		embed := map[string]any{"title": cut(e.Title, 250), "description": cut(e.Text, 2000), "color": webhookEvents[e.Event].color, "timestamp": e.Time}
		if e.Server != nil {
			embed["footer"] = map[string]any{"text": cut(e.Server.Name, 250)}
		}
		// Names and chat come from players and must not ping anyone.
		v = map[string]any{"allowed_mentions": map[string]any{"parse": []string{}}, "embeds": []any{embed}}
	}
	b, _ := json.Marshal(v)
	return b
}

var webhookClient = http.Client{Timeout: 10 * time.Second}

// sendWebhook posts a message and tries once more after a short problem. Errors never
// include the address, because knowing it is enough to post there.
func sendWebhook(ctx context.Context, w store.Webhook, e event) error {
	b := webhookBody(w, e)
	for try := 0; ; try++ {
		wait := 3 * time.Second
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.URL, bytes.NewReader(b))
		if err != nil {
			return errors.New("the address is not valid")
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "sheps-asa-manager")
		res, err := webhookClient.Do(req)
		if err != nil {
			err = errors.New("could not reach the address")
		} else {
			res.Body.Close()
			if res.StatusCode < 300 {
				return nil
			}
			err = errors.New("it replied " + res.Status)
			if res.StatusCode < 500 && res.StatusCode != http.StatusTooManyRequests {
				return err
			}
			if s, perr := strconv.ParseFloat(res.Header.Get("Retry-After"), 64); perr == nil && s >= 0 {
				wait = time.Duration(min(s, 15) * float64(time.Second))
			}
		}
		if try == 1 {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
}

func (i *instance) nameOf(id string) string {
	i.mu.Lock()
	defer i.mu.Unlock()
	for _, p := range i.players {
		if strings.EqualFold(p.ID, id) {
			return p.Name
		}
	}
	if n := i.played.name(id); n != "" {
		return n
	}
	return id
}

// adminEvent notes bans, and reports commands that affect players or the world.
func (i *instance) adminEvent(cmd string) {
	verb, rest, _ := strings.Cut(strings.TrimSpace(cmd), " ")
	player := strings.Trim(strings.TrimSpace(rest), `"`)
	who := i.nameOf(player)
	if v := strings.ToLower(verb); (v == "banplayer" || v == "unbanplayer") && playerIDRE.MatchString(player) {
		if err := i.played.setBan(player, v == "banplayer", false); err != nil {
			i.say("manager", "Could not save the player history: "+err.Error())
		}
	}
	text := map[string]string{
		"kickplayer":       who + " was kicked",
		"banplayer":        who + " was banned",
		"unbanplayer":      who + " was unbanned",
		"destroywilddinos": "All wild creatures were replaced",
		"settimeofday":     "The time was set to " + rest,
	}[strings.ToLower(verb)]
	if text != "" {
		i.emit("admin", "", text)
	}
}
