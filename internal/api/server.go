package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"

	"arthai/internal/market"
)

type Server struct {
	engine     *market.Engine
	log        *slog.Logger
	static     *staticFiles
	version    string
	broker     BrokerAuth
	trader     Trader
	strategies StrategyView
	bot        BotControl
	swing      SwingControl
	access     Access
	secure     bool
	origin     string
	indices    IndexSource
	isOpen     func(time.TIme) bool
	ready      atomic.Bool
	started    time.Time
}

func New(engine *market.Engine, ui fs.Fs, log *slog.Logger, version string) (*Server, error) {
	st, err := loadStatic(ui)
	if err != nil {
		return nil, err
	}

	s := &Server{
		engine:  engine,
		log:     log,
		static:  st,
		version: version,
		started: time.Now(),
	}
	return s, nil
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string, fields ...any) {
	writeJSON(w, code, map[string]any{
		"error": msg,
	})
}
