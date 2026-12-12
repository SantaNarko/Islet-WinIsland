package main

import (
	"net"
	"testing"
	"time"
)

func TestCountdowns(t *testing.T) {
	now := time.Date(2026, 12, 12, 15, 0, 0, 0, time.Local)
	d, ok := parseCountdownDate("12-24", now)
	if !ok || d.Year() != 2026 || daysUntil(d, now) != 12 {
		t.Fatalf("12-24: %v %v %d", d, ok, daysUntil(d, now))
	}
	if d, _ := parseCountdownDate("1-5", now); d.Year() != 2027 {
		t.Fatalf("1-5 should be next year, got %v", d)
	}
	list := []Countdown{{"Kūčios", "2026-12-24"}, {"Praėjo", "2026-12-01"}, {"Rytoj", "2026-12-13"}, {"Šiandien", "2026-12-12"}}
	rows := countdownRows(list, now)
	if len(rows) != 3 || rows[0].row.Text != "Šiandien" || rows[1].row.Extra != L("rytoj") || rows[2].row.Extra != "už 12 d." {
		t.Fatalf("rows: %+v", rows)
	}
	if got := pruneCountdowns(append([]Countdown(nil), list...), now); len(got) != 3 {
		t.Fatalf("prune: %v", got)
	}
	m := reCount.FindStringSubmatch("iki 2026-12-24 Kūčios su šeima")
	if m == nil || m[1] != "2026-12-24" || m[2] != "Kūčios su šeima" {
		t.Fatalf("command: %v", m)
	}
	res := EvalCommand("countdown 12-31 Naujieji", nil)
	found := false
	for _, r := range res {
		if r.Icon == "count" && r.Action == "count:2026-12-31:Naujieji" || r.Icon == "count" && r.Action == "count:"+time.Now().Format("2006")+"-12-31:Naujieji" {
			found = true
		}
	}
	if !found {
		t.Fatalf("command bar: %+v", res)
	}
}

func TestVPNName(t *testing.T) {
	up, down := net.FlagUp, net.Flags(0)
	cases := []struct {
		ifs  []net.Interface
		want string
	}{
		{[]net.Interface{{Name: "Ethernet", Flags: up}, {Name: "Wi-Fi", Flags: up}}, ""},
		{[]net.Interface{{Name: "Wi-Fi", Flags: up}, {Name: "Veil", Flags: up}}, "Veil"},
		{[]net.Interface{{Name: "Veil", Flags: down}}, ""},
		{[]net.Interface{{Name: "NordLynx", Flags: up}}, "NordLynx"},
		{[]net.Interface{{Name: "wg0", Flags: up}, {Name: "Veil", Flags: up}}, "Veil"},
	}
	for i, c := range cases {
		if got := vpnName(c.ifs); got != c.want {
			t.Errorf("%d: got %q want %q", i, got, c.want)
		}
	}
}

func TestBreakTracker(t *testing.T) {
	b := newBreakTracker()
	t0 := time.Date(2026, 12, 12, 9, 0, 0, 0, time.Local)
	if b.Update(t0, 0) {
		t.Fatal("no reminder at the start")
	}
	if b.Update(t0.Add(59*time.Minute), time.Second) {
		t.Fatal("too early")
	}
	if !b.Update(t0.Add(61*time.Minute), time.Second) {
		t.Fatal("should remind after an hour")
	}
	// a 6-minute pause starts the hour again
	b.Update(t0.Add(90*time.Minute), 6*time.Minute)
	if b.Update(t0.Add(140*time.Minute), time.Second) {
		t.Fatal("the pause should have reset the hour")
	}
}

func TestStopwatch(t *testing.T) {
	var s Stopwatch
	t0 := time.Date(2026, 12, 12, 9, 0, 0, 0, time.Local)
	s.Toggle(t0)
	s.Lap(t0.Add(12300 * time.Millisecond))
	s.Toggle(t0.Add(20 * time.Second)) // pause
	if e := s.Elapsed(t0.Add(time.Hour)); e != 20*time.Second {
		t.Fatalf("paused elapsed %v", e)
	}
	s.Toggle(t0.Add(time.Hour))
	s.Lap(t0.Add(time.Hour + 41500*time.Millisecond))
	v := s.View(t0.Add(time.Hour+41500*time.Millisecond), true)
	if v.Text != "1:01.5" || len(v.Laps) != 2 || v.Laps[0] != "2   1:01.5   (+0:49.2)" {
		t.Fatalf("view %+v", v)
	}
	if fmtStopwatch(3723*time.Second+400*time.Millisecond) != "1:02:03.4" {
		t.Fatal(fmtStopwatch(3723*time.Second + 400*time.Millisecond))
	}
	s.Reset()
	if s.Elapsed(t0) != 0 || len(s.Laps) != 0 {
		t.Fatal("reset")
	}
}

func TestNewFeatureShots(t *testing.T) {
	r := NewRenderer(1.5)
	now := time.Date(2026, 12, 12, 15, 24, 0, 0, time.Local)
	v := View{Now: now, T: 1.0, HooksOn: true, Hover: true, Timer: TimerView{Text: "25:00", Preset: "25/5"}}
	v.Sys = SysInfo{Has: true, Battery: 100, Charging: true, CPU: 0.12, RAM: 0.5, RAMUsed: 8, RAMTotal: 16, VPN: "Veil"}
	v.Tab = tabRemind
	rows := countdownRows([]Countdown{{"Kūčios", "2026-12-24"}, {"Naujieji metai", "2027-01-01"}}, now)
	v.X.Plan = []PlanRow{rows[0].row, {Kind: "todo", ID: 1, Text: "Nupirkti dovanas"}, rows[1].row}
	snapshot(t, r, "30-plan-countdowns", v)
	v.Tab = tabSystem
	v.X.SysScroll = 2
	snapshot(t, r, "31-system-vpn", v)
	v.Tab = tabTimer
	var s Stopwatch
	s.Toggle(now.Add(-83 * time.Second))
	s.Lap(now.Add(-41 * time.Second))
	s.Lap(now.Add(-12 * time.Second))
	v.Timer.SW = s.View(now, true)
	snapshot(t, r, "32-stopwatch", v)
}
