package main

import (
	"brickpad/proto"
	"image"
	"image/draw"
	"image/png"
	"os"
	"testing"
	"time"
)

func TestShots(t *testing.T) {
	if os.Getenv("OUT") == "" {
		t.Skip("OUT не задан")
	}
	loadFonts()
	var imgs []*image.RGBA
	for _, dpi := range []int{96, 144} {
		setScale(dpi)
		c := &Core{}
		imgs = append(imgs, renderUI(c))
		c = &Core{console: "192.168.1.146", connected: time.Now().Add(-75 * time.Second), state: proto.State{Buttons: proto.A | proto.DpadLeft | proto.Start, LX: 20000, LY: 15000, RT: 180}}
		imgs = append(imgs, renderUI(c))
		c = &Core{err: "Не найден драйвер ViGEmBus — установите ViGEmBusSetup_x64.msi из папки с программой и перезагрузите компьютер."}
		imgs = append(imgs, renderUI(c))
	}
	W, H := 0, 0
	for _, im := range imgs[:3] {
		W += im.Rect.Dx() + 20
		if im.Rect.Dy() > H {
			H = im.Rect.Dy()
		}
	}
	H2 := imgs[3].Rect.Dy()
	out := image.NewRGBA(image.Rect(0, 0, imgs[3].Rect.Dx()*3+40, H+H2+20))
	draw.Draw(out, out.Rect, &image.Uniform{cText3}, image.Point{}, draw.Src)
	x := 0
	for _, im := range imgs[:3] {
		draw.Draw(out, im.Rect.Add(image.Pt(x, 0)), im, image.Point{}, draw.Src)
		x += im.Rect.Dx() + 20
	}
	x = 0
	for _, im := range imgs[3:] {
		draw.Draw(out, im.Rect.Add(image.Pt(x, H+20)), im, image.Point{}, draw.Src)
		x += im.Rect.Dx() + 20
	}
	f, _ := os.Create(os.Getenv("OUT"))
	png.Encode(f, out)
	f.Close()
}
