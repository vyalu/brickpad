//go:build !windows

package main

// Проверка на Linux: та же логика, вместо окна — картинки в папку SHOTDIR.

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

func main() {
	loadFonts()
	if v := os.Getenv("DPI"); v != "" {
		d, _ := strconv.Atoi(v)
		setScale(d)
	}
	c := &Core{}
	go c.run()
	out := os.Getenv("SHOTDIR")
	last := -1
	for {
		time.Sleep(100 * time.Millisecond)
		ver, _, _, _, _, _ := c.snapshot()
		if ver != last && out != "" {
			saveShot(renderUI(c), filepath.Join(out, fmt.Sprintf("%d.png", time.Now().UnixNano())))
			last = ver
		}
	}
}
