package strategy

import (
	"log/slog"
	"os"
	"sync"
	"time"
)

type Config struct {
	Strategies     []Strategy
	Trader         Trader
	Calendar       *calendar.Calendar
	Clock          clock.Clock
	Instruments    []domain.Instrument
	RiskPerTrade   int64
	MaxOrderValue  int64
	MaxTradePerDay int
	SquareOff      time.Duration
	MinTargetPct   float64
	DecisionLog    string
	Groups         map[string]bool
	Bot            *BotConfig
	BotStart       bool
	LiveOnly       bool
	RestoreToday   bool
	OnBotChange    func(BotStatus)
	Log            *slog.Logger
}

type Runner struct {
	cfg       Config
	mu        sync.Mutex
	ins       map[string]domain.Instrument
	ivs       []time.Duration
	bld       map[time.Duration]*bars.Builder
	feat      map[time.Duration]map[string]*Features
	bk        map[string]*book
	open      map[string]*Trade
	done      []Trade
	dec       []Decision
	day       string
	n         int
	used      map[string]bool
	radar     map[string]Candidate
	breadthAt time.Time
	logf      *os.File

	bot                bot
	dayRealized        int64
	dayClosed, dayWins int
}
