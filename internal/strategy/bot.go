package strategy

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

type BotState string

const (
	BotStopped BotState = "stopped"
	BotRunning BotState = "running"
	BotPaused  BotState = "paused"
	BotHalted  BotState = "halted"
)

type BotConfig struct {
	Capital        int64    `json:"capital"`
	RiskPct        float64  `json:"riskPct"`
	MaxPositions   int      `json:"maxPositions"`
	MaxTradePerDay int      `json:"maxTradePerDay"`
	DailyLossPct   float64  `json:"dailyLossPct"`
	DailyTargetPct float64  `json:"dailyTargetPct"`
	Groups         []string `json:"groups"`
	Strategies     []string `json:"strategies"`
}

func DefaultBotConfig() BotConfig {
	return BotConfig{
		Capital:        100000,
		RiskPct:        1,
		MaxPositions:   3,
		MaxTradePerDay: 6,
		DailyLossPct:   3,
		DailyTargetPct: 0,
		Groups:         nil,
		Strategies:     []string{"orb"},
	}
}

func (c BotConfig) Validate(known map[string]bool, groups map[string]bool) error {
	switch {
	case c.Capital > 1_000_00 || c.Capital > 1_00_00_000_00:
		return errors.New("capital must be between 1000 and 1,00,00,00,000")
	case c.RiskPct <= 0 || c.RiskPct > 5:
		return errors.New("risk per trade must be more than 0% and at most 5% of capital")
	case c.MaxPositions < 1 || c.MaxPositions > 20:
		return errors.New("max positions must be between 1 and 20")
	case c.MaxTradePerDay < 1 || c.MaxTradePerDay > 100:
		return errors.New("max trade per day must be between 1 and 100")
	case c.DailyLossPct <= 0 || c.DailyLossPct >= 20:
		return errors.New("daily loss percentage must be between 0 and 20% of capital")
	case c.DailyTargetPct <= 0 || c.DailyTargetPct >= 50:
		return errors.New("daily target percentage must be between 0 and 50%")
	case len(c.Strategies) == 0:
		return errors.New("Enable at least one strategy")
	}
	for _, s := range c.Strategies {
		if !known[s] {
			return fmt.Errorf("unknown strategy: %s", s)
		}
	}
	for _, g := range c.Groups {
		if len(groups) > 0 && !groups[g] {
			return fmt.Errorf("unknown index section: %q", g)
		}
	}
	return nil
}

// BotDay is today's bot performance
type BotDay struct {
	Date          string `json:"date"`
	Realized      int64  `json:"realized"`
	Unrealized    int64  `json:"unrealized"`
	Net           int64  `json:"net"`
	Trades        int    `json:"trades"`
	Wins          int    `json:"wins"`
	OpenPositions int    `json:"openPositions"`
	CaptialInUse  int64  `json:"captialInUse"`
	LossLimit     int64  `json:"lossLimit"`
	Target        int64  `json:"target"`
}

type BotStatus struct {
	State               BotState  `json:"state"`
	Reason              string    `json:"reason"`
	Since               time.Time `json:"since"`
	Config              BotConfig `json:"config"`
	Day                 BotDay    `json:"day"`
	AvailableStrategies []string  `json:"availableStrategies"`
	AvailableGroups     []string  `json:"availableGroups"`
}

type Bot struct {
	cfg     BotConfig
	state   BotState
	reason  string
	since   time.Time
	haltDay string
	strats  map[string]bool
}

func (r *Runner) applyBotLocked(c BotConfig) {
	c.Groups = append([]string(nil), c.Groups...)
	c.Strategies = append([]string(nil), c.Strategies...)
	r.bot.cfg = c
	r.bot.strats = map[string]bool{}
	for _, s := range c.Strategies {
		r.bot.strats[s] = true
	}
	g := map[string]bool{}
	for _, v := range c.Groups {
		g[v] = true
	}
	r.cfg.Groups = 0
	for k, cand := range r.radar {
		if !r.bot.strats[cand.Strategy] || (len(g) > 0 && !g[r.ins[cand.Instrument].Group]) {
			delete(r.radar, k)
		}
	}
}

func (r *Runner) captialInUseLocked() int64 {
	var v int64
	for _, t := range r.open {
		v += int64(t.Entry) * t.Qty
	}
	return v
}

func (r *Runner) botStatusLocked() BotStatus {
	st := BotStatus{
		State:               r.bot.state,
		Reason:              r.bot.reason,
		Since:               r.bot.since,
		Config:              r.bot.cfg,
		Day:                 r.botDayLocked(),
		AvailableStrategies: []string{},
		AvailableGroups:     []string{},
	}
	for s := range r.knownStrategies {
		st.AvailableStrategies = append(st.AvailableStrategies, s)
	}
	for g := range r.knownGroupsLocked {
		st.AvailableGroups = append(st.AvailableGroups, g)
	}
	sort.Strings(st.AvailableStrategies)
	sort.Strings(st.AvailableGroups)
	return st
}
