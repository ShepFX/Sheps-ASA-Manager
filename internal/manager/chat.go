package manager

import (
	"strings"

	"github.com/ShepFX/sheps-asa-manager/internal/store"
)

// chatLines picks what players typed out of a GetChat reply. Server messages are
// left out, or two relaying servers would echo each other forever.
func chatLines(out string) []string {
	var lines []string
	for _, l := range strings.Split(out, "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(strings.ToUpper(l), "SERVER:") || strings.HasPrefix(l, "AdminCmd:") {
			continue
		}
		who, text, ok := strings.Cut(l, ": ")
		if !ok || strings.TrimSpace(text) == "" || strings.HasPrefix(text, "/") {
			continue
		}
		// "Account (Character)": players know each other by the character.
		if i := strings.LastIndex(who, " ("); i >= 0 && strings.HasSuffix(who, ")") {
			who = who[i+2 : len(who)-1]
		}
		lines = append(lines, who+": "+text)
	}
	return lines
}

// relayChat passes new chat on to the other running servers of the cluster.
func (i *instance) relayChat(s *store.Server) {
	out, err := i.exec(s, "GetChat")
	if err != nil {
		return
	}
	for _, l := range chatLines(out) {
		i.say("game", "Chat: "+l)
		for _, o := range i.m.Store.Servers() {
			if o.ID == s.ID || o.ClusterID != s.ClusterID || !o.ChatRelay {
				continue
			}
			if other, _, err := i.m.get(o.ID); err == nil && other.getStatus() == Running {
				other.exec(o, "ServerChat ["+s.Name+"] "+l)
			}
		}
	}
}
