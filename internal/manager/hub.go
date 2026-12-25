package manager

import (
	"sync"
	"time"
)

// Event is pushed to every open browser.
type Event struct {
	Type   string `json:"type"` // server, removed, log, host
	Server string `json:"server,omitempty"`
	Data   any    `json:"data"`
}

type Line struct {
	N      int64     `json:"n"`
	Time   time.Time `json:"time"`
	Source string    `json:"source"` // manager, steam, game, rcon
	Text   string    `json:"text"`
}

type hub struct {
	mu   sync.Mutex
	subs map[chan Event]bool
}

func (h *hub) subscribe() (chan Event, func()) {
	c := make(chan Event, 512)
	h.mu.Lock()
	h.subs[c] = true
	h.mu.Unlock()
	return c, func() {
		h.mu.Lock()
		if h.subs[c] {
			delete(h.subs, c)
			close(c)
		}
		h.mu.Unlock()
	}
}

func (h *hub) send(e Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.subs {
		select {
		case c <- e:
		default:
			// Too slow to keep up. Closing makes the browser reconnect and reload state.
			delete(h.subs, c)
			close(c)
		}
	}
}

const maxLines = 2000

type ring struct {
	mu    sync.Mutex
	n     int64
	lines []Line
}

func (r *ring) add(source, text string) Line {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.n++
	l := Line{r.n, time.Now(), source, text}
	r.lines = append(r.lines, l)
	if len(r.lines) > maxLines+500 {
		r.lines = append([]Line(nil), r.lines[len(r.lines)-maxLines:]...)
	}
	return l
}

func (r *ring) all() []Line {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Line{}, r.lines...)
}
