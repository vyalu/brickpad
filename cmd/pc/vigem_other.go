//go:build !windows

package main

// Заглушка для проверки на Linux: вместо геймпада — запись в лог.

import (
	"log"

	"brickpad/proto"
)

type Gamepad struct{ added bool }

func setupConsole()                 {}
func newGamepad() (*Gamepad, error) { return &Gamepad{}, nil }
func (g *Gamepad) plug() error {
	g.added = true
	log.Printf("[тест] геймпад подключён")
	return nil
}
func (g *Gamepad) unplug() { g.added = false; log.Printf("[тест] геймпад отключён") }
func (g *Gamepad) update(s proto.State) {
	if g.added {
		log.Printf("[тест] кнопки=%#04x LT=%d RT=%d L=(%d,%d) R=(%d,%d)", s.Buttons, s.LT, s.RT, s.LX, s.LY, s.RX, s.RY)
	}
}
