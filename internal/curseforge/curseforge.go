// Package curseforge looks up ARK: Survival Ascended mods.
package curseforge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const (
	gameID  = 83374
	baseURL = "https://api.curseforge.com"
)

var ErrNoKey = errors.New("mod search needs a CurseForge API key")

type Client struct {
	Key  string
	Base string // for tests
}

type Mod struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	Summary     string   `json:"summary"`
	Author      string   `json:"author"`
	Logo        string   `json:"logo"`
	URL         string   `json:"url"`
	Downloads   float64  `json:"downloads"`
	Updated     string   `json:"updated"`
	Categories  []string `json:"categories"`
	MainFileID  int      `json:"mainFileId"`
	Size        int64    `json:"size"`
	Screenshots []string `json:"screenshots"`
}

type raw struct {
	ID            int
	Name, Summary string
	Links         struct{ WebsiteURL string }
	DownloadCount float64
	DateReleased  string
	MainFileID    int
	Authors       []struct{ Name string }
	Categories    []struct{ Name string }
	Logo          *struct{ ThumbnailURL, URL string }
	Screenshots   []struct{ URL string }
	LatestFiles   []struct {
		ID         int
		FileLength int64
	}
}

func (r raw) mod() Mod {
	m := Mod{ID: r.ID, Name: r.Name, Summary: r.Summary, URL: r.Links.WebsiteURL, Downloads: r.DownloadCount,
		Updated: r.DateReleased, MainFileID: r.MainFileID, Categories: []string{}, Screenshots: []string{}}
	if len(r.Authors) > 0 {
		m.Author = r.Authors[0].Name
	}
	if r.Logo != nil {
		if m.Logo = r.Logo.ThumbnailURL; m.Logo == "" {
			m.Logo = r.Logo.URL
		}
	}
	for _, c := range r.Categories {
		m.Categories = append(m.Categories, c.Name)
	}
	for _, s := range r.Screenshots {
		m.Screenshots = append(m.Screenshots, s.URL)
	}
	for _, f := range r.LatestFiles {
		if f.ID == r.MainFileID {
			m.Size = f.FileLength
		}
	}
	return m
}

func (c Client) call(ctx context.Context, method, path string, body, out any) error {
	if c.Key == "" {
		return ErrNoKey
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	base := c.Base
	if base == "" {
		base = baseURL
	}
	var b bytes.Buffer
	if body != nil {
		json.NewEncoder(&b).Encode(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, base+path, &b)
	if err != nil {
		return err
	}
	req.Header.Set("x-api-key", c.Key)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("could not reach CurseForge: %w", err)
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized, http.StatusForbidden:
		return errors.New("CurseForge rejected the API key")
	default:
		return errors.New("CurseForge replied " + res.Status)
	}
	return json.NewDecoder(res.Body).Decode(out)
}

type Page struct {
	Mods  []Mod `json:"mods"`
	Total int   `json:"total"`
}

func mods(rs []raw) []Mod {
	out := make([]Mod, len(rs))
	for i, r := range rs {
		out[i] = r.mod()
	}
	return out
}

// Sort names map to CurseForge's ModsSearchSortField numbers.
var sorts = map[string]int{"popular": 2, "updated": 3, "name": 4, "downloads": 6, "new": 11}

func (c Client) Search(ctx context.Context, text, sort string, category, index int) (Page, error) {
	q := url.Values{"gameId": {strconv.Itoa(gameID)}, "pageSize": {"24"}, "index": {strconv.Itoa(index)}}
	if text != "" {
		q.Set("searchFilter", text)
	}
	if category > 0 {
		q.Set("categoryId", strconv.Itoa(category))
	}
	f, ok := sorts[sort]
	if !ok {
		f = sorts["popular"]
	}
	q.Set("sortField", strconv.Itoa(f))
	q.Set("sortOrder", "desc")
	if sort == "name" {
		q.Set("sortOrder", "asc")
	}
	var r struct {
		Data       []raw
		Pagination struct{ TotalCount int }
	}
	err := c.call(ctx, "GET", "/v1/mods/search?"+q.Encode(), nil, &r)
	return Page{mods(r.Data), r.Pagination.TotalCount}, err
}

func (c Client) Lookup(ctx context.Context, ids []int) ([]Mod, error) {
	if len(ids) == 0 {
		return []Mod{}, nil
	}
	var r struct{ Data []raw }
	err := c.call(ctx, "POST", "/v1/mods", map[string]any{"modIds": ids}, &r)
	return mods(r.Data), err
}

func (c Client) Description(ctx context.Context, id int) (string, error) {
	var r struct{ Data string }
	err := c.call(ctx, "GET", fmt.Sprintf("/v1/mods/%d/description?stripped=true", id), nil, &r)
	return r.Data, err
}

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func (c Client) Categories(ctx context.Context) ([]Category, error) {
	var r struct{ Data []Category }
	err := c.call(ctx, "GET", "/v1/categories?gameId="+strconv.Itoa(gameID), nil, &r)
	if r.Data == nil {
		r.Data = []Category{}
	}
	return r.Data, err
}
