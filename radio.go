package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// 10 FM: the user's own internet radio. Islet reads what is on air from the
// station's /api/now page: first on this computer, then on the public link.
// A different address can be written in radijas.txt next to the settings.
const radioPublic = "https://desktop-vo10fn0.tailca3915.ts.net"

var radioLocal = []string{"http://127.0.0.1:8800", "http://localhost:8800"}

type RadioInfo struct {
	Has       bool
	OnAir     bool
	Kind      string // song, news, dj, id, live, idle
	Title     string
	Artist    string
	Started   time.Time
	Duration  float64 // seconds, 0 = unknown
	Listeners int
	NextNews  time.Time
	UpNext    string
	Base      string // address that answered
	Playing   bool   // Islet's own player is on
	Updated   time.Time
}

type RadioStore struct {
	mu      sync.Mutex
	cur     RadioInfo
	client  *http.Client
	OnReady func()
	poke    chan struct{}
}

func NewRadioStore() *RadioStore {
	return &RadioStore{client: &http.Client{Timeout: 6 * time.Second}, poke: make(chan struct{}, 1)}
}

func (s *RadioStore) Current() RadioInfo {
	if s == nil { // the window can draw before the radio part has started
		return RadioInfo{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cur
}

func (s *RadioStore) SetPlaying(on bool) {
	s.mu.Lock()
	s.cur.Playing = on
	s.mu.Unlock()
}

// Refresh asks for an update soon (e.g. when the music tab opens).
func (s *RadioStore) Refresh() {
	select {
	case s.poke <- struct{}{}:
	default:
	}
}

func radioBases() []string {
	p := filepath.Join(filepath.Dir(configPath()), "radijas.txt")
	if b, err := os.ReadFile(p); err == nil {
		line := strings.TrimSpace(strings.TrimPrefix(string(b), "\uFEFF"))
		if i := strings.IndexAny(line, "\r\n"); i >= 0 {
			line = strings.TrimSpace(line[:i])
		}
		if strings.HasPrefix(line, "http") {
			return []string{strings.TrimRight(line, "/")}
		}
	}
	return append(append([]string{}, radioLocal...), radioPublic)
}

// Start checks every 15 seconds (every 2 minutes while the station is unreachable).
func (s *RadioStore) Start() {
	go func() {
		for {
			info := s.fetch()
			s.mu.Lock()
			info.Playing = s.cur.Playing
			changed := info.Title != s.cur.Title || info.OnAir != s.cur.OnAir || info.Has != s.cur.Has ||
				info.Listeners != s.cur.Listeners || info.Kind != s.cur.Kind
			s.cur = info
			s.mu.Unlock()
			if changed && s.OnReady != nil {
				s.OnReady()
			}
			wait := 15 * time.Second
			if !info.Has {
				wait = 2 * time.Minute
			}
			select {
			case <-time.After(wait):
			case <-s.poke:
			}
		}
	}()
}

type radioNow struct {
	OnAir bool `json:"onAir"`
	Now   struct {
		Type     string  `json:"type"`
		Title    string  `json:"title"`
		Artist   string  `json:"artist"`
		Started  float64 `json:"started"`
		Duration float64 `json:"duration"`
	} `json:"now"`
	Listeners int  `json:"listeners"`
	Live      bool `json:"live"`
	NextNews  *struct {
		At float64 `json:"at"`
	} `json:"nextNews"`
	UpNext *struct {
		Title  string `json:"title"`
		Artist string `json:"artist"`
	} `json:"upNext"`
}

func (s *RadioStore) fetch() RadioInfo {
	for _, base := range radioBases() {
		resp, err := s.client.Get(base + "/api/now")
		if err != nil {
			continue
		}
		var n radioNow
		err = json.NewDecoder(resp.Body).Decode(&n)
		resp.Body.Close()
		if err != nil || resp.StatusCode != 200 {
			continue
		}
		return parseRadio(n, base)
	}
	return RadioInfo{Updated: time.Now()}
}

func parseRadio(n radioNow, base string) RadioInfo {
	ms := func(v float64) time.Time {
		if v <= 0 {
			return time.Time{}
		}
		return time.UnixMilli(int64(v))
	}
	r := RadioInfo{Has: true, OnAir: n.OnAir, Kind: n.Now.Type, Title: n.Now.Title, Artist: n.Now.Artist,
		Started: ms(n.Now.Started), Duration: n.Now.Duration, Listeners: n.Listeners, Base: base, Updated: time.Now()}
	if n.Live {
		r.Kind = "live"
	}
	if n.NextNews != nil {
		r.NextNews = ms(n.NextNews.At)
	}
	if n.UpNext != nil && n.UpNext.Title != "" {
		r.UpNext = n.UpNext.Title
		if n.UpNext.Artist != "" {
			r.UpNext = n.UpNext.Artist + " – " + n.UpNext.Title
		}
	}
	return r
}

// StreamURL is the address the player listens to. The public link works
// from anywhere; the local one is used when Islet runs on the radio computer.
func (r RadioInfo) StreamURL() string {
	if r.Base != "" {
		return r.Base + "/stream"
	}
	return radioPublic + "/stream"
}

func (r RadioInfo) PageURL() string {
	if r.Base != "" && !strings.Contains(r.Base, "127.0.0.1") && !strings.Contains(r.Base, "localhost") {
		return r.Base + "/"
	}
	return radioPublic + "/"
}

// Headline is the "what is on air" line.
func (r RadioInfo) Headline() string {
	switch r.Kind {
	case "news":
		return L("Žinios")
	case "live":
		return L("Tiesioginis eteris")
	case "dj":
		return L("Kalba vedėjas")
	case "id":
		return "Jūs klausotės 10 FM"
	case "idle", "silence", "":
		if r.Title == "" {
			return L("Tyla")
		}
	}
	return r.Title
}
