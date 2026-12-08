package main

import (
	"fmt"
	"image/color"
	"math"
	"time"
)

var cRadio = rgb(0xff, 0x9f, 0x0a)

// tabRadio is the 10 FM card in the music tab: shown when nothing else is
// playing, or while Islet itself is playing the station.
func (f *frame) tabRadio() {
	v := f.v
	r := v.Radio
	px, py, pw := f.px, f.py, f.pw
	ax, ay := px+16, py+44
	f.gradientRect(ax, ay, 52, 52, 12, cRadio, rgb(0x9a, 0x2c, 0x12), false)
	if r.Playing {
		for i := 0; i < 4; i++ {
			hgt := 4 + 18*v.X.Peaks[i]
			f.rr(ax+12+float64(i)*8, ay+40-hgt, 4.5, hgt, 2, withA(cWhite, 0.85*f.a))
		}
	} else {
		f.text("10", fBold, 20, ax+26, ay+24, 0.5, withA(cWhite, f.a))
		f.text("FM", fSemibold, 10, ax+26, ay+41, 0.5, withA(cWhite, 0.8*f.a))
	}
	tx := ax + 64
	right := px + pw - 16
	maxW := right - 70 - tx
	if !r.Has {
		f.text(L("10 FM nepasiekiamas"), fBold, 15, tx, py+58, 0, cText)
		f.text(f.r.fit(fRegular, 12.5, L("Radijo kompiuteris išjungtas arba nėra interneto"), maxW), fRegular, 12.5, tx, py+80, 0, cGray)
	} else {
		f.text(f.r.fit(fBold, 15, r.Headline(), maxW), fBold, 15, tx, py+58, 0, cText)
		sub := "10 FM"
		if r.Kind == "song" && r.Artist != "" {
			sub = r.Artist + " · 10 FM"
		}
		f.text(f.r.fit(fRegular, 12.5, sub, maxW), fRegular, 12.5, tx, py+80, 0, cGray)
	}
	plx, cy := right-20, py+70
	f.iconButton("radio:play", plx, cy, 19, true, func(c color.NRGBA) {
		f.playIcon(plx, cy, r.Playing, c)
	})

	// on-air badge + progress of the current song
	by := py + 116
	badge := L("● ETERYJE")
	bc := cWork
	if !r.Has || !r.OnAir {
		badge, bc = L("○ NETRANSLIUOJA"), cDim
	}
	bw := f.r.measure(fSemibold, 10.5, badge) + 16
	f.rr(px+16, by-10, bw, 20, 10, withA(bc, 0.18*f.a))
	f.text(badge, fSemibold, 10.5, px+16+bw/2, by, 0.5, bc)
	if r.Has && r.Kind == "song" && r.Duration > 0 && !r.Started.IsZero() {
		pos := v.Now.Sub(r.Started).Seconds()
		prog := clamp01(pos / r.Duration)
		bx0, bx1 := px+16+bw+12, right-44
		f.rr(bx0, by-2, bx1-bx0, 4, 2, withA(cBtn, f.a))
		f.rr(bx0, by-2, math.Max(4, (bx1-bx0)*prog), 4, 2, withA(cRadio, f.a))
		f.text(fmtDur(time.Duration(math.Max(0, r.Duration-pos)*float64(time.Second))), fRegular, 11, right, by, 1, cDim)
	} else if r.Has && r.Listeners > 0 {
		f.text(fmt.Sprintf(L("%d klausytojai"), r.Listeners), fRegular, 11.5, px+16+bw+12, by, 0, cGray)
	}

	// next song and next news
	if r.Has {
		y := py + 150
		if r.UpNext != "" {
			w := f.text(L("Toliau:"), fSemibold, 12, px+20, y, 0, cGray)
			f.text(f.r.fit(fRegular, 12, r.UpNext, pw-60-w), fRegular, 12, px+28+w, y, 0, cText)
			y += 24
		}
		if !r.NextNews.IsZero() {
			left := r.NextNews.Sub(v.Now)
			when := r.NextNews.Format("15:04")
			if left > 0 && left < time.Hour {
				when += fmt.Sprintf(L(" (po %d min)"), int(left.Minutes())+1)
			}
			w := f.text(L("Žinios:"), fSemibold, 12, px+20, y, 0, cGray)
			f.text(when, fRegular, 12, px+28+w, y, 0, cText)
		}
	}

	// open the listener page
	label := L("Atidaryti 10 FM puslapį")
	lw := f.r.measure(fSemibold, 12, label) + 28
	lx, ly := px+pw/2-lw/2, py+212
	bg := cBox
	if v.HoverBtn == "radio:open" {
		bg = cBtnHi
	}
	f.rr(lx, ly-14, lw, 28, 14, withA(bg, f.a))
	f.text(label, fSemibold, 12, px+pw/2, ly, 0.5, cText)
	f.hit("radio:open", lx, ly-14, lx+lw, ly+14)
}
