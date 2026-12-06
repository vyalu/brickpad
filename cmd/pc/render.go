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

const baseW, baseH = 440, 360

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

	panel := image.Rect(u(20), u(78), w-u(20), u(314))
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
	tiny.draw(img, foot, u(20), u(330), cText3)
	if console != "" {
		d := time.Since(since).Round(time.Second)
		t := fmt.Sprintf("на связи %02d:%02d", int(d.Minutes()), int(d.Seconds())%60)
		tiny.draw(img, t, w-u(20)-tiny.width(t), u(330), cText3)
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

// схема геймпада Brick Pro (как на корпусе); нажатое подсвечено
func drawPad(img *image.RGBA, st proto.State, box image.Rectangle, live bool) {
	tiny := F("tiny")
	x0, y0 := box.Min.X, box.Min.Y
	bw := float64(box.Dx()) / S
	drawLayout(img, st, live, bw, func(v float64) int { return x0 + u(v) }, func(v float64) int { return y0 + u(v) }, u, tiny, cKey, cKeyTxt, cPanel)
}
