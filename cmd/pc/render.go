package main

// Вид окна: заголовок со статусом, схема геймпада, строка внизу.
// Размеры заданы в «логических» точках и умножаются на масштаб Windows.

import (
	"fmt"
	"image"
	"image/color"
	"time"

	"brickpad/proto"
)

var (
	cBg     = color.RGBA{11, 12, 15, 255}
	cPanel  = color.RGBA{22, 24, 29, 255}
	cKey    = color.RGBA{40, 43, 51, 255}
	cKeyTxt = color.RGBA{120, 126, 139, 255}
	cText   = color.RGBA{238, 240, 244, 255}
	cText2  = color.RGBA{150, 156, 168, 255}
	cText3  = color.RGBA{96, 102, 115, 255}
	cOn     = color.RGBA{197, 242, 92, 255}
	cWarn   = color.RGBA{255, 179, 71, 255}
	cErr    = color.RGBA{255, 107, 107, 255}
)

const baseW, baseH = 440, 316

var (
	S        = 1.0
	scaleKey = "100"
)

func setScale(dpi int) {
	s := float64(dpi) / 96
	best := 1.0
	for _, v := range []float64{1, 1.25, 1.5, 1.75, 2} {
		if abs(v-s) < abs(best-s) {
			best = v
		}
	}
	S, scaleKey = best, fmt.Sprint(int(best*100))
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func u(v float64) int { return int(v*S + 0.5) }

func winSize() (int, int) { return u(baseW), u(baseH) }

func renderUI(c *Core) *image.RGBA {
	_, errText, console, st, _, since := c.snapshot()
	w, h := winSize()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	fill(img, img.Rect, cBg)

	title, small, tiny := F("title"), F("small"), F("tiny")
	title.draw(img, "BrickPad", u(20), u(16), cText)

	// статус справа
	label, dot := "Ожидание", cWarn
	if console != "" {
		label, dot = "Подключено", cOn
	}
	if errText != "" {
		label, dot = "Ошибка", cErr
	}
	pw := small.width(label) + u(34)
	pill := image.Rect(w-u(20)-pw, u(16), w-u(20), u(16)+u(26))
	roundRect(img, pill, pill.Dy()/2, cPanel)
	circle(img, pill.Min.X+u(14), pill.Min.Y+pill.Dy()/2, u(4), dot)
	small.draw(img, label, pill.Min.X+u(24), pill.Min.Y+(pill.Dy()-small.lh)/2, cText)

	sub := "Откройте «Геймпад для ПК» на приставке"
	switch {
	case errText != "":
		sub = "Виртуальный геймпад недоступен"
	case console != "":
		sub = "TrimUI Brick Pro · " + console
	}
	small.draw(img, sub, u(20), u(48), cText2)

	panel := image.Rect(u(20), u(78), w-u(20), u(270))
	roundRect(img, panel, u(16), cPanel)
	if errText != "" {
		lines := wrap(small, errText, panel.Dx()-u(48))
		y := panel.Min.Y + (panel.Dy()-len(lines)*(small.lh+u(4)))/2
		for _, l := range lines {
			small.center(img, l, panel.Min.X+panel.Dx()/2, y, cText)
			y += small.lh + u(4)
		}
	} else {
		drawPad(img, st, panel, console != "")
	}

	foot := "Виртуальный геймпад Xbox 360"
	if console == "" {
		foot = "Приставка и компьютер — в одной сети Wi-Fi"
	}
	tiny.draw(img, foot, u(20), u(286), cText3)
	if console != "" {
		d := time.Since(since).Round(time.Second)
		t := fmt.Sprintf("на связи %02d:%02d", int(d.Minutes()), int(d.Seconds())%60)
		tiny.draw(img, t, w-u(20)-tiny.width(t), u(286), cText3)
	}
	return img
}

func wrap(f *font, s string, maxW int) []string {
	var out []string
	line := ""
	for _, word := range splitWords(s) {
		try := word
		if line != "" {
			try = line + " " + word
		}
		if f.width(try) > maxW && line != "" {
			out = append(out, line)
			line = word
		} else {
			line = try
		}
	}
	if line != "" {
		out = append(out, line)
	}
	return out
}

func splitWords(s string) []string {
	var out []string
	cur := ""
	for _, r := range s {
		if r == ' ' {
			if cur != "" {
				out = append(out, cur)
			}
			cur = ""
			continue
		}
		cur += string(r)
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

// схема геймпада; нажатое подсвечено
func drawPad(img *image.RGBA, st proto.State, box image.Rectangle, live bool) {
	on := func(bit uint16) color.RGBA {
		if live && st.Buttons&bit != 0 {
			return cOn
		}
		return cKey
	}
	txt := func(bit uint16) color.RGBA {
		if live && st.Buttons&bit != 0 {
			return cBg
		}
		return cKeyTxt
	}
	tiny := F("tiny")
	x0, y0 := box.Min.X, box.Min.Y
	X := func(v float64) int { return x0 + u(v) }
	Y := func(v float64) int { return y0 + u(v) }
	bw := float64(box.Dx()) / S // ширина панели в логических точках

	// плечи и курки
	shoulder := func(x float64, label string, bit uint16, trig uint8) {
		r := image.Rect(X(x), Y(30), X(x+92), Y(48))
		roundRect(img, r, r.Dy()/2, on(bit))
		tiny.center(img, label, (r.Min.X+r.Max.X)/2, r.Min.Y+(r.Dy()-tiny.lh)/2, txt(bit))
		tr := image.Rect(X(x), Y(18), X(x+92), Y(23))
		roundRect(img, tr, tr.Dy()/2, cKey)
		if live && trig > 0 {
			fw := int(float64(tr.Dx()) * float64(trig) / 255)
			if fw > tr.Dy() {
				roundRect(img, image.Rect(tr.Min.X, tr.Min.Y, tr.Min.X+fw, tr.Max.Y), tr.Dy()/2, cOn)
			}
		}
	}
	shoulder(22, "LB", proto.LShoulder, st.LT)
	shoulder(bw-114, "RB", proto.RShoulder, st.RT)

	// крестовина
	dx, dy := 72.0, 104.0
	for _, d := range []struct {
		x, y float64
		bit  uint16
	}{{0, -24, proto.DpadUp}, {0, 24, proto.DpadDown}, {-24, 0, proto.DpadLeft}, {24, 0, proto.DpadRight}} {
		roundRect(img, image.Rect(X(dx+d.x-11), Y(dy+d.y-11), X(dx+d.x+11), Y(dy+d.y+11)), u(4), on(d.bit))
	}
	roundRect(img, image.Rect(X(dx-11), Y(dy-11), X(dx+11), Y(dy+11)), u(2), cKey)

	// ABXY
	bx, by := bw-72, 104.0
	for _, k := range []struct {
		x, y float64
		bit  uint16
		t    string
	}{{0, 25, proto.A, "A"}, {25, 0, proto.B, "B"}, {-25, 0, proto.X, "X"}, {0, -25, proto.Y, "Y"}} {
		circle(img, X(bx+k.x), Y(by+k.y), u(12), on(k.bit))
		tiny.center(img, k.t, X(bx+k.x), Y(by+k.y)-tiny.lh/2, txt(k.bit))
	}

	// SELECT / START
	cx := bw / 2
	for i, k := range []struct {
		bit uint16
		t   string
	}{{proto.Back, "SELECT"}, {proto.Start, "START"}} {
		x := cx - 34 + float64(i)*68
		r := image.Rect(X(x-28), Y(66), X(x+28), Y(82))
		roundRect(img, r, r.Dy()/2, on(k.bit))
		tiny.center(img, k.t, (r.Min.X+r.Max.X)/2, r.Min.Y+(r.Dy()-tiny.lh)/2, txt(k.bit))
	}

	// стики: кольцо и «шляпка» в текущем положении
	stick := func(x, y float64, sx, sy int16, bit uint16) {
		circle(img, X(x), Y(y), u(25), cKey)
		circle(img, X(x), Y(y), u(23), cPanel)
		px, py := x, y
		if live {
			px += float64(sx) / 32768 * 13
			py -= float64(sy) / 32768 * 13
		}
		c := on(bit)
		if live && st.Buttons&bit == 0 && (abs(float64(sx)) > 3000 || abs(float64(sy)) > 3000) {
			c = cOn
		}
		circle(img, X(px), Y(py), u(10), c)
	}
	stick(cx-52, 136, st.LX, st.LY, proto.LThumb)
	stick(cx+52, 136, st.RX, st.RY, proto.RThumb)
}
