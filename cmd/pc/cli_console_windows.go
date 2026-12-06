//go:build windows && console

package main

// Запасной вариант без окна: статус в консоли.

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"brickpad/proto"
)

func buttonsText(b uint16) string {
	names := []struct {
		bit uint16
		n   string
	}{{proto.A, "A"}, {proto.B, "B"}, {proto.X, "X"}, {proto.Y, "Y"}, {proto.LShoulder, "LB"}, {proto.RShoulder, "RB"},
		{proto.Back, "Select"}, {proto.Start, "Start"}, {proto.LThumb, "LS"}, {proto.RThumb, "RS"},
		{proto.DpadUp, "Up"}, {proto.DpadDown, "Down"}, {proto.DpadLeft, "Left"}, {proto.DpadRight, "Right"}}
	var out []string
	for _, n := range names {
		if b&n.bit != 0 {
			out = append(out, n.n)
		}
	}
	if len(out) == 0 {
		return "-"
	}
	return strings.Join(out, " ")
}

func main() {
	defer crashLog()
	setupConsole()
	fmt.Println("BrickPad — TrimUI Brick Pro как геймпад для компьютера")
	c := &Core{}
	go c.run()
	lastConsole, lastErr := "?", ""
	for {
		time.Sleep(100 * time.Millisecond)
		_, e, console, st, _, _ := c.snapshot()
		if e != lastErr && e != "" {
			fmt.Println("\nОшибка:", e)
			fmt.Println("Нажмите Enter, чтобы закрыть окно.")
			bufio.NewReader(os.Stdin).ReadString('\n')
			return
		}
		lastErr = e
		if console != lastConsole {
			if console == "" {
				fmt.Println("\nЖду приставку… Откройте на ней Tools → «Геймпад для ПК».")
			} else {
				fmt.Printf("\nПодключена приставка %s — в Windows появился геймпад Xbox 360.\n", console)
			}
			lastConsole = console
		}
		if console != "" {
			fmt.Printf("\r  Кнопки: %-30s L(%6d,%6d) R(%6d,%6d) Курки %3d %3d ", buttonsText(st.Buttons), st.LX, st.LY, st.RX, st.RY, st.LT, st.RT)
		}
	}
}
