package main

// Простая графика: заливка, скруглённые прямоугольники, текст из готового атласа.

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
)

type font struct {
	lh     int
	atlas  *image.Gray
	glyphs map[rune][2]int
}

var fonts = map[string]*font{}

func loadFonts() {
	b, _ := assets.ReadFile("assets/fonts.json")
	var meta map[string]struct {
		LH     int               `json:"lh"`
		Glyphs map[string][2]int `json:"glyphs"`
	}
	json.Unmarshal(b, &meta)
	for name, m := range meta {
		pb, _ := assets.ReadFile("assets/font_" + name + ".png")
		img, err := png.Decode(bytes.NewReader(pb))
		if err != nil {
			continue
		}
		g := image.NewGray(img.Bounds())
		draw.Draw(g, g.Rect, img, image.Point{}, draw.Src)
		f := &font{lh: m.LH, atlas: g, glyphs: map[rune][2]int{}}
		for k, v := range m.Glyphs {
			f.glyphs[[]rune(k)[0]] = v
		}
		fonts[name] = f
	}
}

func (f *font) width(s string) int {
	w := 0
	for _, r := range s {
		w += f.glyphs[r][1]
	}
	return w
}

func (f *font) draw(img *image.RGBA, s string, x, y int, c color.RGBA) int {
	for _, r := range s {
		g, ok := f.glyphs[r]
		if !ok {
			g = f.glyphs['?']
		}
		for yy := 0; yy < f.lh; yy++ {
			for xx := 0; xx < g[1]; xx++ {
				a := f.atlas.Pix[yy*f.atlas.Stride+g[0]+xx]
				if a == 0 {
					continue
				}
				px, py := x+xx, y+yy
				if !image.Pt(px, py).In(img.Rect) {
					continue
				}
				i := img.PixOffset(px, py)
				af := float64(a) / 255
				img.Pix[i] = uint8(float64(c.R)*af + float64(img.Pix[i])*(1-af))
				img.Pix[i+1] = uint8(float64(c.G)*af + float64(img.Pix[i+1])*(1-af))
				img.Pix[i+2] = uint8(float64(c.B)*af + float64(img.Pix[i+2])*(1-af))
				img.Pix[i+3] = 255
			}
		}
		x += g[1]
	}
	return x
}

func (f *font) center(img *image.RGBA, s string, cx, y int, c color.RGBA) {
	f.draw(img, s, cx-f.width(s)/2, y, c)
}

func fill(img *image.RGBA, r image.Rectangle, c color.RGBA) {
	draw.Draw(img, r, &image.Uniform{c}, image.Point{}, draw.Src)
}

func roundRect(img *image.RGBA, r image.Rectangle, rad int, c color.RGBA) {
	fill(img, image.Rect(r.Min.X, r.Min.Y+rad, r.Max.X, r.Max.Y-rad), c)
	for y := r.Min.Y; y < r.Min.Y+rad; y++ {
		for _, row := range []int{y, r.Max.Y - 1 - (y - r.Min.Y)} {
			dy := float64(r.Min.Y+rad) - float64(y) - 0.5
			for x := r.Min.X; x < r.Max.X; x++ {
				dx := 0.0
				if x < r.Min.X+rad {
					dx = float64(r.Min.X+rad) - float64(x) - 0.5
				} else if x >= r.Max.X-rad {
					dx = float64(x) - float64(r.Max.X-rad) + 0.5
				}
				cov := math.Max(0, math.Min(1, float64(rad)-math.Hypot(dx, dy)+0.5))
				if cov <= 0 || !image.Pt(x, row).In(img.Rect) {
					continue
				}
				i := img.PixOffset(x, row)
				img.Pix[i] = uint8(float64(c.R)*cov + float64(img.Pix[i])*(1-cov))
				img.Pix[i+1] = uint8(float64(c.G)*cov + float64(img.Pix[i+1])*(1-cov))
				img.Pix[i+2] = uint8(float64(c.B)*cov + float64(img.Pix[i+2])*(1-cov))
				img.Pix[i+3] = 255
			}
		}
	}
}

func circle(img *image.RGBA, cx, cy, r int, c color.RGBA) {
	for y := cy - r - 1; y <= cy+r+1; y++ {
		for x := cx - r - 1; x <= cx+r+1; x++ {
			cov := math.Max(0, math.Min(1, float64(r)-math.Hypot(float64(x-cx), float64(y-cy))+0.5))
			if cov <= 0 || !image.Pt(x, y).In(img.Rect) {
				continue
			}
			i := img.PixOffset(x, y)
			img.Pix[i] = uint8(float64(c.R)*cov + float64(img.Pix[i])*(1-cov))
			img.Pix[i+1] = uint8(float64(c.G)*cov + float64(img.Pix[i+1])*(1-cov))
			img.Pix[i+2] = uint8(float64(c.B)*cov + float64(img.Pix[i+2])*(1-cov))
			img.Pix[i+3] = 255
		}
	}
}

// шрифт нужного размера для текущего масштаба окна
func F(name string) *font {
	if f := fonts[name+"@"+scaleKey]; f != nil {
		return f
	}
	return fonts[name+"@100"]
}

func saveShot(img *image.RGBA, path string) {
	var buf bytes.Buffer
	png.Encode(&buf, img)
	os.WriteFile(path, buf.Bytes(), 0644)
}
