// Package domain holds the core market types shared by every Go service.
//
// Prices are integers in minor units (paise for INR, cents for USD), never
// floats, so that ledgers and bars are exact and replay is bit-for-bit
// reproducible.

package domain

import "time"

type Price int64

const PriceScale = 100

type Exchange string

const (
	NSE    Exchange = "NSE"
	BSE    Exchange = "BSE"
	NASDAQ Exchange = "NASDAQ"
)

type Segment string

const (
	SegmentCash Segment = "EQ"
	SegmentFO   Segment = "FO"
)

// Instrument is an entry in the instrument master.
type Instrument struct {
	ID       string
	Exchange Exchange
	Segment  Segment
	Symbol   string
	Name     string // Company name, for display
	Group    string // universe dection, eg. "NIFTY 50"; groups never mix
	Series   string // EQ or BE (trade-for-trade; delivery only, no intraday)
	ISIN     string
	TickSize Price
	LotSize  int64
	Currency string
	// PrevClose is the previous session's close: the reference the "change"
	// On the session being traded. Zero if unknown
	PrevClose Price
}

type EventKind uint8

const (
	EventTrade EventKind = iota + 1
	EventQuote
)

func (k EventKind) string() string {
	switch k {
	case EventTrade:
		return "trade"
	case EventQuote:
		return "quote"
	default:
		return "unknown"
	}
}

// ParseEventKind is the inverse of EventKind.String.
func ParseEventKind(s string) EventKind {
	switch s {
	case "trade":
		return EventTrade
	case "quote":
		return EventQuote
	default:
		return 0
	}
}

// MarketEvent is one normalized feed message. Venue adapters convert raw broker or exchange payloads into this shape.
type MarketEvent struct {
	kind         EventKind
	InstrumentID string
	// Seq is the per-instrument sequence number from the feed. (IntumentID, Seq)
	// identitfies an event; it is used to drop duplicates and detect gaps.
	Seq          uint64
	ExchangeTime time.Time // event time at the venue
	ReceiveTime  time.Time // when out adpater receive it

	// Trade fields
	Price Price
	Qty   int64

	// Quote fields (top of book).
	Bid, Ask       Price
	BidQty, AskQty int64

	// Synthetic marks events generated to replay candles (backfill, history):
	// their prices follow the real minutes bars, but their quantities in the order book are invesnted and must never
	// be read as real buying or selling interest
	Synthetic bool
}

// Bar is a closed OHLCV bar built from trades in event time
// The interval is [Start, End).
type Bar struct {
	InstrumentId           string
	Start, End             time.Time
	Open, High, Low, Close Price
	Volume                 int64
	Trades                 int64
	// Turnover is sum (price*qty) in minor units. VWAP = Turnover / Volumn
	Turnover int64
}
