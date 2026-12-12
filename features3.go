package main

// Islet 1.x: countdowns, VPN status, break reminders and a stopwatch.
// The logic lives here (no Windows calls) so it can be tested on any system.

import (
	"fmt"
	"net"
	"regexp"
	"sort"
	"strings"
	"time"
)

// ---------- countdowns ("iki 2026-12-24 Kūčios") ----------

type Countdown struct {
	Name string `json:"name"`
	Date string `json:"date"` // 2006-01-02
}

var reCount = regexp.MustCompile(`(?i)^(?:iki|countdown|до)\s+(\d{4}-\d{1,2}-\d{1,2}|\d{1,2}-\d{1,2})\s+(.+)$`)

// parseCountdownDate understands "2026-12-24" and "12-24" (the next 24 December).
func parseCountdownDate(s string, now time.Time) (time.Time, bool) {
	loc := now.Location()
	if t, err := time.ParseInLocation("2006-1-2", s, loc); err == nil {
		return t, true
	}
	if t, err := time.ParseInLocation("1-2", s, loc); err == nil {
		d := time.Date(now.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
		if d.Before(today) {
			d = d.AddDate(1, 0, 0)
		}
		return d, true
	}
	return time.Time{}, false
}

func daysUntil(d, now time.Time) int {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	day := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, now.Location())
	return int(day.Sub(today).Hours()/24 + 0.5)
}

func countdownLabel(days int) string {
	switch {
	case days == 0:
		return L("šiandien!")
	case days == 1:
		return L("rytoj")
	default:
		return fmt.Sprintf(L("už %d d."), days)
	}
}

type countRow struct {
	t   time.Time
	row PlanRow
}

// countdownRows turns the saved countdowns into Plan rows (past ones are left out).
func countdownRows(list []Countdown, now time.Time) []countRow {
	var out []countRow
	for i, c := range list {
		d, ok := parseCountdownDate(c.Date, now)
		if !ok {
			continue
		}
		n := daysUntil(d, now)
		if n < 0 || n > 400 {
			continue
		}
		out = append(out, countRow{d, PlanRow{Kind: "count", ID: i, Text: c.Name, Extra: countdownLabel(n)}})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].t.Before(out[j].t) })
	return out
}

// pruneCountdowns removes countdowns whose day has passed.
func pruneCountdowns(list []Countdown, now time.Time) []Countdown {
	out := list[:0]
	for _, c := range list {
		if d, ok := parseCountdownDate(c.Date, now); ok && daysUntil(d, now) >= 0 {
			out = append(out, c)
		}
	}
	return out
}

// ---------- VPN status ----------

// vpnName returns the name of a VPN adapter that is up (Veil first), or "".
func vpnName(ifaces []net.Interface) string {
	best := ""
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 {
			continue
		}
		n := strings.ToLower(ifc.Name)
		switch {
		case n == "veil" || strings.HasPrefix(n, "veil"):
			return "Veil"
		case strings.Contains(n, "wireguard") || strings.Contains(n, "wintun") || strings.Contains(n, "vpn") ||
			strings.Contains(n, "tap-windows") || strings.Contains(n, "openvpn") || strings.Contains(n, "nordlynx") ||
			strings.HasPrefix(n, "wg") || strings.HasPrefix(n, "utun") || strings.HasPrefix(n, "tun"):
			if best == "" {
				best = ifc.Name
			}
		}
	}
	return best
}

// ---------- break reminders ----------

// breakTracker counts how long you have been using the computer without a pause.
type breakTracker struct {
	activeSince time.Time
	every       time.Duration // remind after this much use
	pause       time.Duration // this much idle time counts as a break
}

func newBreakTracker() *breakTracker { return &breakTracker{every: time.Hour, pause: 5 * time.Minute} }

// Update gets the time since the last keyboard/mouse input and says if it is time to remind.
func (b *breakTracker) Update(now time.Time, idle time.Duration) bool {
	if b.activeSince.IsZero() || idle >= b.pause {
		b.activeSince = now
		return false
	}
	if now.Sub(b.activeSince) >= b.every {
		b.activeSince = now
		return true
	}
	return false
}

// ---------- stopwatch ----------

type Stopwatch struct {
	Running bool
	Started time.Time
	Acc     time.Duration
	Laps    []time.Duration // newest last
}

func (s *Stopwatch) Elapsed(now time.Time) time.Duration {
	if s.Running {
		return s.Acc + now.Sub(s.Started)
	}
	return s.Acc
}

func (s *Stopwatch) Toggle(now time.Time) {
	if s.Running {
		s.Acc += now.Sub(s.Started)
		s.Running = false
	} else {
		s.Started = now
		s.Running = true
	}
}

func (s *Stopwatch) Lap(now time.Time) {
	if e := s.Elapsed(now); e > 0 {
		s.Laps = append(s.Laps, e)
		if len(s.Laps) > 99 {
			s.Laps = s.Laps[1:]
		}
	}
}

func (s *Stopwatch) Reset() { *s = Stopwatch{} }

// fmtStopwatch shows 1:02.3 or 1:02:03.4 for long times.
func fmtStopwatch(d time.Duration) string {
	t := int(d / (100 * time.Millisecond))
	tenth, sec, min, h := t%10, (t/10)%60, (t/600)%60, t/36000
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d.%d", h, min, sec, tenth)
	}
	return fmt.Sprintf("%d:%02d.%d", min, sec, tenth)
}

type StopwatchView struct {
	Mode    bool // true = the Timer tab shows the stopwatch
	Running bool
	Text    string
	Laps    []string // newest first: "3  0:41.2  (+0:12.0)"
}

func (s *Stopwatch) View(now time.Time, mode bool) StopwatchView {
	v := StopwatchView{Mode: mode, Running: s.Running, Text: fmtStopwatch(s.Elapsed(now))}
	for i := len(s.Laps) - 1; i >= 0 && len(v.Laps) < 3; i-- {
		split := s.Laps[i]
		if i > 0 {
			split -= s.Laps[i-1]
		}
		v.Laps = append(v.Laps, fmt.Sprintf("%d   %s   (+%s)", i+1, fmtStopwatch(s.Laps[i]), fmtStopwatch(split)))
	}
	return v
}
