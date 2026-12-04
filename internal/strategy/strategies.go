package strategy

import (
	"fmt"
	"time"
)

type Market struct {
	F            *Features
	Bar          domain.Bar
	VolBefore    float64
	Imbalance    float64
	HasBook      bool
	Breadth      float64
	Now          time.Time
	Tick         domain.Price
	MinTargetPct float64
}

type Entry struct {
	Stop, Target domain.Price
	Reason       string
}

type Strategy interface {
	Name() string
	Interval() time.Duration
	Window() (from, to time.Duration)
	Evaluate(m Market) (*Entry, string)
}

func hm(h, m int) time.Duration {
	return time.Duration(h)*time.Hour + time.Duration(m)*time.Minute
}

type ORB struct {
	MinVolRatio  float64
	MinRangePct  float64
	MaxRangePct  float64
	MinBreadth   float64
	RewardToRisk float64
	StopATR      float64
	EntryUntil   time.Duration
}

func NewORB() *ORB {
	return &ORB{
		MinVolRatio:  2.0,
		MinRangePct:  0.3,
		MaxRangePct:  2.5,
		MinBreadth:   0.5,
		RewardToRisk: 2,
		StopATR:      1.0,
	}
}

func (s *ORB) Name() string            { return "orb" }
func (s *ORB) Interval() time.Duration { return time.Minute }
func (s *ORB) Window() (time.Duration, time.Duration) {
	if s.EntryUntil > 0 {
		return hm(9, 31), s.EntryUntil
	}
	return hm(9, 31), hm(11, 30)
}
func (s *ORB) Evaluate(m Market) (*Entry, string) {
	f, b := m.F, m.Bar
	if !f.ORDone || f.ATR.Ready() {
		return nil, ""
	}

	if !(b.Close > f.ORHigh && f.Prev.Close <= f.ORHigh) {
		return nil, ""
	}
	setup := fmt.Sprintf("Breakout above opening range %s", rs(f.ORHigh))
	width := float64(f.ORHigh-f.ORLow) / float64(f.ORLow) * 100

	switch {
	case m.F.Abnormal(m.Now):
		return nil, setup + ", but after an abnormal spike (possible news or manipulation)"
	case width < s.MinRangePct || width > s.MaxRangePct:
		return nil, setup + fmt.Sprintf("%s, range %.2f%% is outside %.1f%%–%.1f%%", setup, width, s.MinRangePct, s.MaxRangePct)
	case m.VolBefore <= 0 || float64(b.Volume) < s.MinVolRatio*m.VolBefore:
		return nil, fmt.Sprintf("%s, but volume %.1fx average (need %.1fx)", setup, ratio(b.Volume, m.VolBefore), s.MinVolRatio)
	case float64(b.Close) <= f.VWAP():
		return nil, setup + " but price is below VWAP (weak follow-through)"
	case m.Breadth < s.MinBreadth:
		return nil, setup + fmt.Sprintf("%s, but only %.0f%% of stocks are above VWAP (weak market)", setup, m.Breadth*100)
	}
	stop := max(f.ORLow, b.Close-domain.Price(s.StopATR*f.ATR.Value()))
	if stop >= b.Close {
		return nil, setup + ", but no room for a stop"
	}
	target := b.Close + domain.Price(s.RewardToRisk*float64(b.Close-stop))
	return &Entry{
		Stop:   stop,
		Target: target,
		Reason: fmt.Sprintf("%s on %.1fx volume, above VWAP %s, %.0f%% breadth", setup, ratio(b.Volume, m.VolBefore), rs(domain.Price(f.VWAP())), m.Breadth*100),
	}, ""
}

type VWAPReversal struct {
	MinStretchPCT float64
	MaxRSI        float64
	MinVolRatio   float64
	MinImbalance  float64
	MinBreadth    float64
}

func NewVWAPReversal() *VWAPReversal {
	return &VWAPReversal{
		MinStretchPCT: 0.5,
		MaxRSI:        40,
		MinVolRatio:   1.3,
		MinImbalance:  0.15,
		MinBreadth:    0.3,
	}
}

func (s *VWAPReversal) Name() string {
	return "vwap-reversal"
}

func (s *VWAPReversal) Interval() time.Duration {
	return 5 * time.Minute
}

func (s *VWAPReversal) Window() (time.Duration, time.Duration) {
	return hm(9, 31), hm(14, 30)
}

func (s *VWAPReversal) Evaluate(m Market) (*Entry, string) {
	f, b := m.F, m.Bar
	if f.BarsToday < 3 || !f.RSI.Ready() {
		return nil, ""
	}
	pattern := Pattern(f.Prev, b)
	if pattern == "" {
		return nil, ""
	}
	VWAP := f.VWAP()
	stretch := (vwap - float64(b.Close)) / vwap * 100
	setup := fmt.Sprintf("%s %.2f%% below VWAP", pattern, stretch)
	switch {
	case m.F.Abnormal(m.Now):
		return nil, setup + ", but after an abnormal spike (possible news or manipulation)"
	case stretch < s.MinStretchPCT:
		return nil, fmt.Sprintf("%s, but not stretched enough (need %.1f%%)", pattern, s.MinStretchPCT)
	case f.RSI.Value() > s.MaxRSI:
		return nil, fmt.Sprintf("%s, but RSI %.0f is not oversold", setup, f.RSI.Value())
	case m.VolBefore <= 0 || float64(b.Volume) < s.MinVolRatio*m.VolBefore:
		return nil, fmt.Sprintf("%s, but volume %.1fx average (need %.1fx)", setup, ratio(b.Volume, m.VolBefore), s.MinVolRatio)
	case m.HasBook && m.Imbalance < s.MinImbalance:
		return nil, fmt.Sprintf("%s, but order book not bid-heavy (imbalance %+.2f)", setup, m.Imbalance)
	case m.Breadth < s.MinBreadth:
		return nil, fmt.Sprintf("%s, but only %.0f%% of stocks are above VWAP", setup, m.Breadth*100)
	}
	stop := b.low - max(m.Tick, domain.Price(float64(b.Low)*0.001))
	return &Entry{
		Stop:   stop,
		Target: domain.Price(VWAP),
		Reason: fmt.Sprintf("%s, RSI %.0f, %.1fx volume, book imbalance %+.2f", setup, f.RSI.Value(), ratio(b.Volume, m.VolBefore), m.Imbalance),
	}, ""
}

func ratio(v int64, avg float64) float64 {
	if avg <= 0 {
		return 0
	}
	return float64(v) / avg
}

func rs(p domain.Price) string {
	return fmt.Sprintf("Rupee %.2f", float64(p)/100)
}
