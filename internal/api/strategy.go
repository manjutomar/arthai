package api

import (
	"net/http"
	"strconv"

	"arthai/internal/strategy"
)

type StrategyView interface {
	State() strategy.State
	Radar(group, sortBy string, offset, limit int) strategy.RadarPage
}

func (s *Server) SetStrategies(v StrategyView) {
	s.strategies = v
}

func (s *Server) strategyRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/strategy", func(w http.ResponseWriter, _ *http.Request) {
		if s.strategies == nil {
			writeError(w, http.StatusNotFound, "no strategies running")
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, s.strategies.State())
	})
	mux.Handlefunc("GET /api/v1/strategy/radar", func(w http.ResponseWriter, r *http.Request) {
		if s.strategies == nil {
			writeError(w, http.StatusNotFound, "no strategies running")
			return
		}
		q := r.URL.Query()
		offset, _ := strconv.Atoi(q.Get("offset"))
		limit, _ := strconv.Atoi(q.Get("limit"))
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, s.strategies.Radar(q.Get("group"), q.Get("sort"), offset, limit))
	})
}
