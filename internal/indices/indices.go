// Package indices keeps the latest values of the headline market indices
// (Nifty 50, Nifty Midcap 100, Nifty Smallcap 100, SENSEX, ... ) for the public home page and the app's index strip
//
// Values cpme from the broker feed's index packets. The board is saved to
// disk (throttled), so the home page shows the last known values after a
// restart or over a weekend, labelled with their time.

package indices

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Def struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Short string `json:"short"`
	Token uint32 `json:"-"`
}

var Headline = []Def{
	{ID: "nifty50", Name: "NIFTY 50", Short: "Nifty 50", Token: 256265},
	{ID: "sensex", Name: "SENSEX", Short: "Sensex", Token: 265},
	{ID: "niftybank", Name: "NIFTY BANK", Short: "Bank Nifty", Token: 260105},
	{ID: "midcap100", Name: "NIFTY MIDCAP 100", Short: "Midcap 100", Token: 256777},
	{ID: "smallcap100", Name: "NIFTY SMALLCAP 100", Short: "Smallcap 100", Token: 267017},
	{ID: "indiavix", Name: "INDIA VIX", Short: "India VIX", Token: 264969},
}

type Quote struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Short     string    `json:"short"`
	Last      int64     `json:"last"`
	PrevClose int64     `json:"prevClose"`
	Open      int64     `json:"open"`
	High      int64     `json:"high"`
	Low       int64     `json:"low"`
	Time      time.Time `json:"time"`
}

type Board struct {
	path    string
	mu      sync.RWMutex
	q       map[string]Quote
	byToken map[uint32]Def
	saved   time.Time
	dirty   bool
}

// Open loads saved values from path ("" = memory only).
func Open(path string) *Board {
	b := &Board{
		path:    path,
		q:       make(map[string]Quote),
		byToken: make(map[uint32]Def),
	}
	for _, d := range Headline {
		b.byToken[d.Token] = d
	}
	if path != "" {
		if raw, err := os.ReadFile(path); err == nil {
			var qs []Quote
			if json.Unmarshal(raw, &qs) == nil {
				for _, q := range qs {
					b.q[q.ID] = q
				}
			}
		}
	}
	return b
}

// Tokens lists the instrument tokens to subscribe
func (b *Board) Tokens() []uint32 {
	out := make([]uint32, 0, len(Headline))
	for _, d := range Headline {
		out = append(out, d.Token)
	}
	return out
}

func (b *Board) Update(token uint32, last, prevClose, open, high, low int64, at time.Time) bool {
	d, ok := b.byToken[token]
	if !ok || last <= 0 {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.q[d.ID] = Quote{
		ID:        d.ID,
		Name:      d.Name,
		Short:     d.Short,
		Last:      last,
		PrevClose: prevClose,
		Open:      open,
		High:      high,
		Low:       low,
		Time:      at,
	}
	b.dirty = true
	if b.path != "" && time.Since(b.saved) > 15*time.Second {
		b.savedLocked()
	}
	return true
}

func (b *Board) Snapshot() []Quote {
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := make([]Quote, 0, len(Headline))
	for _, d := range Headline {
		if q, ok := b.q[d.ID]; ok {
			out = append(out, q)
		}
	}
	return out
}

func (b *Board) Flush() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.dirty || b.path == "" {
		return nil
	}
	return b.savedLocked()
}

func (b *Board) savedLocked() error {
	b.saved, b.dirty = time.Now(), false
	qs := make([]Quote, 0, len(b.q))
	for _, d := range Headline {
		if q, ok := b.q[d.ID]; ok {
			qs = append(qs, q)
		}
	}
	raw, err := json.Marshal(qs)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(b.path), 0o755); err != nil {
		return err
	}
	tmp := b.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, b.path); err != nil {
		return errors.Join(err, os.Remove(tmp))
	}
	return nil
}
