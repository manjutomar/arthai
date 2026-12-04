package recorder

import (
	"arthai/internal/domain"
)

type Config struct {
	Root        string
	Broker      string // "zerodha" or "upstox"
	Exchange    domain.Exchange
	Instruments []domain.Instrument
}
