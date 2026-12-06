package main

// Раскладка TrimUI Brick Pro — общая для окна на компьютере и экрана приставки.
//
//	[L1][L2]                [R2][R1]
//	              FN1 FN2
//	   ✚                      Y
//	                        X   B
//	                          A
//	   (L)                    (R)
//	        MENU SELECT START

import (
	"image"
	"image/color"

	"brickpad/proto"
)

func drawLayout(img *image.RGBA, st proto.State, live bool, bw float64,
	X, Y func(float64) int, u func(float64) int, f *font, cKey, cKeyTxt, cPanel color.RGBA) {
	pressed := func(bit uint16) bool { return live && st.Buttons&bit != 0 }
	ex := func(bit uint8) bool { return live && st.Extra&bit != 0 }
	col := func(p bool) (color.RGBA, color.RGBA) {
		if p {
			return cOn, cBg
		}
		return cKey, cKeyTxt
	}
	pill := func(cx, cy, w, h float64, label string, p bool) {
		bg, fg := col(p)
		r := image.Rect(X(cx-w/2), Y(cy-h/2), X(cx+w/2), Y(cy+h/2))
		roundRect(img, r, r.Dy()/2, bg)
		f.center(img, label, (r.Min.X+r.Max.X)/2, r.Min.Y+(r.Dy()-f.lh)/2, fg)
	}
	// курок L2/R2: заполняется по мере нажатия
	trigger := func(cx, cy, w, h float64, label string, v uint8) {
		r := image.Rect(X(cx-w/2), Y(cy-h/2), X(cx+w/2), Y(cy+h/2))
		roundRect(img, r, r.Dy()/2, cKey)
		fg := cKeyTxt
		if live && v > 0 {
			fw := int(float64(r.Dx()) * float64(v) / 255)
			if fw < r.Dy() {
				fw = r.Dy()
			}
			roundRect(img, image.Rect(r.Min.X, r.Min.Y, r.Min.X+fw, r.Max.Y), r.Dy()/2, cOn)
			if v > 140 {
				fg = cBg
			}
		}
		f.center(img, label, (r.Min.X+r.Max.X)/2, r.Min.Y+(r.Dy()-f.lh)/2, fg)
	}
	cx := bw / 2
	lx, rx := 86.0, bw-86

	// плечи: L1 L2 … R2 R1
	pill(lx-33, 22, 58, 18, "L1", pressed(proto.LShoulder))
	trigger(lx+31, 22, 58, 18, "L2", st.LT)
	trigger(rx-31, 22, 58, 18, "R2", st.RT)
	pill(rx+33, 22, 58, 18, "R1", pressed(proto.RShoulder))

	// FN по центру сверху
	pill(cx-24, 58, 40, 15, "FN1", ex(proto.ExFn1))
	pill(cx+24, 58, 40, 15, "FN2", ex(proto.ExFn2))

	// крестовина
	dy := 86.0
	for _, d := range []struct {
		x, y float64
		bit  uint16
	}{{0, -23, proto.DpadUp}, {0, 23, proto.DpadDown}, {-23, 0, proto.DpadLeft}, {23, 0, proto.DpadRight}} {
		bg, _ := col(pressed(d.bit))
		roundRect(img, image.Rect(X(lx+d.x-11), Y(dy+d.y-11), X(lx+d.x+11), Y(dy+d.y+11)), u(4), bg)
	}
	roundRect(img, image.Rect(X(lx-11), Y(dy-11), X(lx+11), Y(dy+11)), u(2), cKey)

	// ABXY
	for _, k := range []struct {
		x, y float64
		bit  uint16
		t    string
	}{{0, 24, proto.A, "A"}, {24, 0, proto.B, "B"}, {-24, 0, proto.X, "X"}, {0, -24, proto.Y, "Y"}} {
		bg, fg := col(pressed(k.bit))
		circle(img, X(rx+k.x), Y(dy+k.y), u(11.5), bg)
		f.center(img, k.t, X(rx+k.x), Y(dy+k.y)-f.lh/2, fg)
	}

	// стики под крестовиной и кнопками
	stick := func(x, y float64, sx, sy int16, bit uint16) {
		circle(img, X(x), Y(y), u(25), cKey)
		circle(img, X(x), Y(y), u(23), cPanel)
		px, py := x, y
		if live {
			px += float64(sx) / 32768 * 13
			py -= float64(sy) / 32768 * 13
		}
		moved := live && (abs(float64(sx)) > 3000 || abs(float64(sy)) > 3000)
		bg, _ := col(pressed(bit) || moved)
		circle(img, X(px), Y(py), u(10), bg)
	}
	sy := 162.0
	stick(lx, sy, st.LX, st.LY, proto.LThumb)
	stick(rx, sy, st.RX, st.RY, proto.RThumb)

	// снизу: MENU SELECT START
	by := 210.0
	pill(cx-62, by, 54, 16, "MENU", ex(proto.ExMenu))
	pill(cx, by, 54, 16, "SELECT", pressed(proto.Back))
	pill(cx+62, by, 54, 16, "START", pressed(proto.Start))
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
