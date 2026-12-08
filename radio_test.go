package main

import (
	"encoding/json"
	"testing"
	"time"
)

func TestRadioParseAndRender(t *testing.T) {
	var n radioNow
	raw := `{"onAir":true,"now":{"type":"song","title":"Vakaro daina","artist":"Testo grupė","started":1765214000000,"duration":214},"listeners":3,"live":false,"nextNews":{"at":1765216800000,"hour":20},"upNext":{"title":"Kita daina","artist":"Kitas atlikėjas"}}`
	if err := json.Unmarshal([]byte(raw), &n); err != nil {
		t.Fatal(err)
	}
	ri := parseRadio(n, "http://127.0.0.1:8800")
	if !ri.Has || ri.Title != "Vakaro daina" || ri.UpNext != "Kitas atlikėjas – Kita daina" || ri.NextNews.IsZero() {
		t.Fatalf("bad parse: %+v", ri)
	}
	if ri.StreamURL() != "http://127.0.0.1:8800/stream" || ri.PageURL() != radioPublic+"/" {
		t.Fatalf("bad urls: %s %s", ri.StreamURL(), ri.PageURL())
	}
	r := NewRenderer(1.5)
	now := ri.Started.Add(80 * time.Second)
	v := View{Now: now, T: 1, HooksOn: true, Hover: true, Tab: tabMusic, Radio: ri}
	snapshot(t, r, "20-radio", v)
	v.Radio.Playing = true
	v.HoverBtn = "radio:open"
	snapshot(t, r, "21-radio-playing", v)
	v.Radio = RadioInfo{}
	v.Radio.Playing = true
	snapshot(t, r, "22-radio-offline", v)
}
