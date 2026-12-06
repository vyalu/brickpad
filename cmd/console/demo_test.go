//go:build demo

package main

// Кадры экрана приставки для анимации в README.

import (
	"fmt"
	"math"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"brickpad/proto"
)

// сценарий демо: что «нажато» в момент t (секунды)
func demoState(t float64) proto.State {
	var s proto.State
	in := func(a, b float64) bool { return t >= a && t < b }
	btns := []struct {
		a, b float64
		bit  uint16
	}{
		{0.6, 0.9, proto.A}, {0.9, 1.2, proto.B}, {1.2, 1.5, proto.X}, {1.5, 1.8, proto.Y},
		{2.0, 2.25, proto.DpadUp}, {2.25, 2.5, proto.DpadRight}, {2.5, 2.75, proto.DpadDown}, {2.75, 3.0, proto.DpadLeft},
		{5.6, 5.9, proto.LShoulder}, {5.9, 6.2, proto.RShoulder}, {6.4, 6.7, proto.Start}, {6.7, 7.0, proto.Back},
		{7.2, 7.35, proto.A}, {7.45, 7.6, proto.A}, {7.6, 7.9, proto.A | proto.DpadRight},
	}
	for _, b := range btns {
		if in(b.a, b.b) {
			s.Buttons |= b.bit
		}
	}
	if in(3.2, 4.4) { // левый стик — круг
		a := (t - 3.2) / 1.2 * 2 * math.Pi
		s.LX, s.LY = int16(30000*math.Cos(a)), int16(30000*math.Sin(a))
	}
	if in(4.4, 5.5) { // правый стик — восьмёрка
		a := (t - 4.4) / 1.1 * 2 * math.Pi
		s.RX, s.RY = int16(28000*math.Sin(a)), int16(22000*math.Sin(2*a))
	}
	tri := func(a, b float64) uint8 { // курок: плавно вниз и обратно
		if !in(a, b) {
			return 0
		}
		x := (t - a) / (b - a)
		return uint8(255 * math.Sin(x*math.Pi))
	}
	s.LT, s.RT = tri(4.6, 5.4), tri(4.9, 5.7)
	if in(7.0, 7.12) {
		s.Extra |= proto.ExFn1
	}
	if in(7.12, 7.24) {
		s.Extra |= proto.ExFn2
	}
	return s
}

func TestDemo(t *testing.T) {
	out := os.Getenv("DEMO_OUT")
	os.Setenv("FAKEIP", "192.168.1.57")
	loadFonts()
	l := &Link{pc: &net.UDPAddr{IP: net.ParseIP("192.168.1.42")}, pcName: "DESKTOP", lastSeen: time.Now().Add(time.Hour), lastAck: time.Now().Add(time.Hour)}
	for i := 0; i < 8*25; i++ {
		p := newPad()
		p.st = demoState(float64(i) / 25)
		saveShot(render(p, l), filepath.Join(out, fmt.Sprintf("%04d.png", i)))
	}
}
