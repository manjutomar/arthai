package strategy

import "math"

// EMA is an exponential moving average indicator
type EMA struct {
	n     int
	k, v  float64
	count int
}

// NewEMA creates a new EMA indicator
func NewEMA(n int) *EMA {
	return &EMA{
		n: n,
		k: 2.0 / float64(n+1),
	}
}

func (e *EMA) Add(x float64) float64 {
	if e.count == 0 {
		e.v = x
	} else {
		e.v += e.k * (x - e.v)
	}
	e.count++
	return e.v
}

func (e *EMA) Ready() bool {
	return e.count >= e.n
}

func (e *EMA) Value() float64 {
	return e.v
}

// RSI is wilder's relative strength index (0-100).
type RSI struct {
	n                int
	prev             float64
	avgGain, avgLoss float64
	count            int
}

func NewRSI(n int) *RSI {
	return &RSI{
		n: n,
	}
}

func (r *RSI) Add(x float64) {
	if r.count > 0 {
		ch := x - r.prev
		g, l := math.Max(ch, 0), math.Max(-ch, 0)
		if r.count <= r.n {
			r.avgGain += g / float64(r.n)
			r.avgLoss += l / float64(r.n)
		} else {
			r.avgGain += (r.avgGain*float64(r.n-1) + g) / float64(r.n)
			r.avgLoss += (r.avgLoss*float64(r.n-1) + l) / float64(r.n)
		}
	}
	r.prev = x
	r.count++
}

func (r *RSI) Value() float64 {
	if r.avgLoss == 0 {
		if r.avgGain == 0 {
			return 50.0
		}
		return 100.0
	}
	return 100 - 100/(1+r.avgGain/r.avgLoss)
}

func (r *RSI) Ready() bool {
	return r.count >= r.n
}

// ATR is wider's average true range, in price units
type ATR struct {
	n         int
	prevClose float64
	v         float64
	count     int
}

func NewATR(n int) *ATR {
	return &ATR{
		n: n,
	}
}

func (a *ATR) Add(high, low, close float64) {
	tr := high - low
	if a.count > 0 {
		tr = math.Max(tr, math.Max(math.Abs(high-a.prevClose), math.Abs(low-a.prevClose)))
	}
	if a.count < a.n {
		a.v += tr / float64(a.n)
	} else {
		a.v += (a.v*float64(a.n-1) + tr) / float64(a.n)
	}
	a.count++
	a.prevClose = close
}

func (a *ATR) Value() float64 {
	return a.v
}

func (a *ATR) Ready() bool {
	return a.count >= a.n
}

// Mean is a rolling mean over the last n values
type Mean struct {
	buf  []float64
	i    int
	full bool
	sum  float64
}

func NewMean(n int) *Mean {
	return &Mean{
		buf: make([]float64, n),
	}
}

func (m *Mean) Add(x float64) {
	m.sum += x - m.buf[m.i]
	m.buf[m.i] = x
	m.i = (m.i + 1) % len(m.buf)
	if m.i == 0 {
		m.full = true
	}
}

func (m *Mean) Value() float64 {
	n := m.i
	if m.full {
		n = len(m.buf)
	}
	if n == 0 {
		return 0
	}
	return m.sum / float64(n)
}

func (m *Mean) Ready() bool {
	return m.full
}

// Count is how many values the mean currently covers.
func (m *Mean) Count() int {
	if m.full {
		return len(m.buf)
	}
	return m.i
}
