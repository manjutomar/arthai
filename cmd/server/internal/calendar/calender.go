// Package calendar answers "is the market open?" for a venue

package calendar

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

var IST = time.FixedZone("IST", 5*3600+30*60)

const dateLayout = "2006-01-02"

// Calendar represents the market calendar for a venue
type Calendar struct {
	loc      *time.Location
	preOpen  time.Duration
	open     time.Duration
	close    time.Duration
	holidays map[string]struct{} // YYYY-MM-DD
}

// NewNSE returns a new NSE calendar with the given holidays
func NewNSE(holidays map[string]struct{}) *Calendar {
	if holidays == nil {
		holidays = make(map[string]struct{})
	}
	return &Calendar{
		loc:      IST,
		preOpen:  9 * time.Hour,
		open:     9*time.Hour + 15*time.Minute,
		close:    15*time.Hour + 30*time.Minute,
		holidays: holidays,
	}
}

// Location returns the venue's timezone location
func (c *Calendar) Location() *time.Location {
	return c.loc
}

func (c *Calendar) midnight(t time.Time) time.Time {
	l := t.In(c.loc)
	return time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, c.loc)
}

// IsTradingDay returns true if the given time is a trading day
func (c *Calendar) IsTradingDay(t time.Time) bool {
	l := t.In(c.loc)
	if wd := l.Weekday(); wd == time.Saturday || wd == time.Sunday {
		return false
	}
	_, holiday := c.holidays[l.Format(dateLayout)]
	return !holiday
}

// Session returns the open and close time of the session for the given time, and a boolean indicating if it is a trading day
func (c *Calendar) Session(t time.Time) (open, close time.Time, ok bool) {
	if !c.IsTradingDay(t) {
		return time.Time{}, time.Time{}, false
	}
	midnight := c.midnight(t)
	return midnight.Add(c.open), midnight.Add(c.close), true
}

// LatestSession returns the most recent sesssion that has started by t:
// today's if it is a trading day and t is after the open, or the most recent previous trading day otherwise
func (c *Calendar) LatestSession(t time.Time) (open, close time.Time, ok bool) {
	d := c.midnight(t)
	for i := 0; i < 14; i++ {
		if o, cl, ok := c.Session(d); ok && !t.Before(o) {
			return o, cl, true
		}
		d = d.AddDate(0, 0, -1)
	}
	return time.Time{}, time.Time{}, false
}

// PreOpen returns the pre-open time for the given time, and a boolean indicating if it is a trading day
func (c *Calendar) PreOpen(t time.Time) (time.Time, bool) {
	if !c.IsTradingDay(t) {
		return time.Time{}, false
	}
	return c.midnight(t).Add(c.preOpen), true
}

// IsOpen returns true if the given time is within the open and close time of the session
func (c *Calendar) IsOpen(t time.Time) bool {
	open, close, ok := c.Session(t)
	return ok && !t.Before(open) && t.Before(close)
}

func (c *Calendar) ParseDate(date string) (time.Time, error) {
	return time.ParseInLocation(dateLayout, date, c.loc)
}

func LoadHolidays(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.Comment = '#'
	r.FieldsPerRecord = -1
	out := map[string]string{}
	for line := 1; ; line++ {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		date := strings.TrimSpace(rec[0])
		if date == "date" { // header
			continue
		}
		if _, err := time.Parse(dateLayout, date); err != nil {
			return nil, fmt.Errorf("%s:%d: invalid date %q: %w", path, line, date, err)
		}
		desc := ""
		if len(rec) > 1 {
			desc = strings.TrimSpace(rec[1])
		}
		out[date] = desc
	}
}
