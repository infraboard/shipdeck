package deploystats

import (
	"strings"
	"time"
)

const defaultTimezone = "Asia/Shanghai"

func LoadLocation(name string) *time.Location {
	name = strings.TrimSpace(name)
	if name == "" {
		name = defaultTimezone
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		loc, _ = time.LoadLocation(defaultTimezone)
	}
	if loc == nil {
		return time.FixedZone("CST", 8*3600)
	}
	return loc
}

type DayRange struct {
	Timezone   string
	Window     WINDOW
	Now        time.Time
	Today      string
	Yesterday  string
	FromDate   string
	ToDate     string
	From       time.Time
	To         time.Time
	TodayStart time.Time
}

func WindowRange(loc *time.Location, now time.Time, win WINDOW) DayRange {
	if loc == nil {
		loc = LoadLocation("")
	}
	now = now.In(loc)
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	days := win.Days()
	if days < 1 {
		days = 1
	}
	fromStart := todayStart.AddDate(0, 0, -(days - 1))
	yesterday := todayStart.AddDate(0, 0, -1)
	return DayRange{
		Timezone:   loc.String(),
		Window:     win,
		Now:        now,
		Today:      todayStart.Format("2006-01-02"),
		Yesterday:  yesterday.Format("2006-01-02"),
		FromDate:   fromStart.Format("2006-01-02"),
		ToDate:     todayStart.Format("2006-01-02"),
		From:       fromStart,
		To:         now,
		TodayStart: todayStart,
	}
}

func DayBounds(loc *time.Location, ymd string) (start, end time.Time, ok bool) {
	t, err := parseDateIn(ymd, loc)
	if err != nil {
		return time.Time{}, time.Time{}, false
	}
	return t, t.AddDate(0, 0, 1), true
}

func parseDate(ymd string) (time.Time, error) {
	return parseDateIn(ymd, LoadLocation(""))
}

func parseDateIn(ymd string, loc *time.Location) (time.Time, error) {
	if loc == nil {
		loc = LoadLocation("")
	}
	return time.ParseInLocation("2006-01-02", strings.TrimSpace(ymd), loc)
}

func ClosedDays(r DayRange) (from, to string, ok bool) {
	if r.FromDate == "" || r.Yesterday == "" {
		return "", "", false
	}
	if r.FromDate > r.Yesterday {
		return "", "", false
	}
	to = r.Yesterday
	if r.ToDate < to {
		to = r.ToDate
	}
	return r.FromDate, to, true
}
