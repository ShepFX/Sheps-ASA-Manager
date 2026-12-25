package curseforge

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSearchAndLookup(t *testing.T) {
	const mod = `{"id":929420,"name":"Super Spyglass","summary":"s","links":{"websiteUrl":"https://www.curseforge.com/x"},"downloadCount":12.0,
		"dateReleased":"2026-01-02T03:04:05.67Z","mainFileId":7,"authors":[{"name":"A"}],"categories":[{"name":"QoL"}],
		"logo":{"thumbnailUrl":"","url":"https://l/x.png"},"screenshots":[],"latestFiles":[{"id":7,"fileLength":99}]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != "k" {
			w.WriteHeader(403)
			return
		}
		switch r.URL.Path {
		case "/v1/mods/search":
			q := r.URL.Query()
			if q.Get("gameId") != "83374" || q.Get("searchFilter") != "spy glass" || q.Get("sortField") != "6" || q.Get("index") != "24" {
				t.Errorf("query %v", q)
			}
			io.WriteString(w, `{"data":[`+mod+`],"pagination":{"totalCount":40}}`)
		case "/v1/mods":
			if b, _ := io.ReadAll(r.Body); string(b) != `{"modIds":[929420]}`+"\n" {
				t.Errorf("body %s", b)
			}
			io.WriteString(w, `{"data":[`+mod+`]}`)
		}
	}))
	defer srv.Close()
	c := Client{Key: "k", Base: srv.URL}
	p, err := c.Search(context.Background(), "spy glass", "downloads", 0, 24)
	if err != nil || p.Total != 40 || len(p.Mods) != 1 {
		t.Fatal(p, err)
	}
	if m := p.Mods[0]; m.Logo != "https://l/x.png" || m.Author != "A" || m.Size != 99 || m.Categories[0] != "QoL" {
		t.Errorf("%+v", m)
	}
	if got, err := c.Lookup(context.Background(), []int{929420}); err != nil || got[0].Name != "Super Spyglass" {
		t.Error(got, err)
	}
	if _, err := (Client{Key: "bad", Base: srv.URL}).Search(context.Background(), "", "", 0, 0); err == nil {
		t.Error("expected a rejected key")
	}
	if _, err := (Client{}).Lookup(context.Background(), []int{1}); !errors.Is(err, ErrNoKey) {
		t.Error(err)
	}
}
