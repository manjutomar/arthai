package strategy

import (
	"arthai/internal/calendar"
	"arthai/internal/domain"
	"time"
)

type Features struct {
	ID        string
	Interval  time.Duration
	Day       string
	Prev      domain.Bar
	Last      domain.Bar
	BarsToday int

	EMAFast *EMA
	EMASlow *EMA
	RSI     *RSI
	ATR     *ATR
	VolMean *Mean

	todVol map[int]*Mean

	cumPV, cumV     float64 // session VWAP
	DayHigh, DayLow domain.Price
	DayOpen         domain.Price

	ORHigh, ORLow domain.Price
	ORVolumn      int64
	ORDone        bool

	AbnormalUntil time.Time
	closes        []domain.Price
}

const orMinutes = 15

func NewFeatures(id string, iv time.Duration) *Features {
	return &Features{
		ID:       id,
		Interval: iv,
		EMAFast:  NewEMA(9),
		EMASlow:  NewEMA(21),
		RSI:      NewRSI(14),
		ATR:      NewATR(14),
		VolMean:  NewMean(20),
		todVol:   map[int]*Mean{},
	}
}

func (f *Features) Update(b domain.Bar) (volBefore float64) {
	day := b.Start.In(calendar.IST).Format("2006-01-02")
	if day != f.Day {
		f.Day, f.BarsToday = day, 0
		f.cumPV, f.cumV = 0, 0
		f.DayHigh, f.DayLow, f.DayOpen = b.High, b.Low, b.Open
		f.ORHigh, f.ORLow, f.ORVolumn = 0, 0, 0
		f.ORDone = false
		f.closes = f.closes[:0]
	}
	l := b.Start.In(calendar.IST)
	slot := l.Hour()*60 + l.Minute()
	tv := f.todVol[slot]
	if tv == nil {
		tv = NewMean(10)
		f.todVol[slot] = tv
	}
	if tv.Count() >= 3 {
		volBefore = tv.Value()
	} else {
		volBefore = f.VolMean.Value()
	}
	tv.Add(float64(b.Volume))

	f.Prev, f.Last = f.Last, b
	f.BarsToday++
	c := float64(b.Close)
	f.EMAFast.Add(c)
	f.EMASlow.Add(c)
	f.RSI.Add(c)
	f.ATR.Add(float64(b.High), float64(b.Low), c)
	f.VolMean.Add(float64(b.Volume))

	typical := float64(b.High+b.Low+b.Close) / 3
	f.cumPV += typical * float64(b.Volume)
	f.cumV += float64(b.Volume)
	f.DayHigh, f.DayLow = max(f.DayHigh, b.High), min(f.DayLow, b.Low)

	sessionMin := b.Start.In(calendar.IST).Hour()*60 + b.Start.In(calendar.IST).Minute() - (9*60 + 15)
	if sessionMin < orMinutes {
		if f.ORHigh == 0 {
			f.ORHigh, f.ORLow = b.High, b.Low
		}
		f.ORHigh, f.ORLow = max(f.ORHigh, b.High), min(f.ORLow, b.Low)
		f.ORVolumn += b.Volume
	}
	if f.ORHigh > 0 && sessionMin+int(f.Interval/time.Minute) >= orMinutes {
		f.ORDone = true
	}

	f.closes = append(f.closes, b.Close)
	if len(f.closes) > 6 {
		f.closes = f.closes[1:]
	}
	if len(f.closes) == 6 && volBefore > 0 {
		from := float64(f.closes[0])
		move := (c - from) / from
		if (move > 0.03 || move < -0.03) && float64(b.volume) > 5*volBefore {
			f.AbnormalUntil = b.End.Add(30 * time.Minute)
		}
	}
	return volBefore
}

func (f *Features) VWAP() float64 {
	if f.cumV == 0 {
		return 0
	}
	return f.cumPV / f.cumV
}

func (f *Features) SessionMins() int {
	return f.BarsToday * int(f.Interval/time.Minute)
}

func (f *Features) IsAbnormal(now time.Time) bool {
	return now.Before(f.AbnormalUntil)
}
