package main

// Журнал ошибок рядом с программой: brickpad-log.txt

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"time"
)

func logf(format string, a ...interface{}) {
	exe, _ := os.Executable()
	f, err := os.OpenFile(filepath.Join(filepath.Dir(exe), "brickpad-log.txt"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil { // установлен в Program Files — туда писать нельзя, пишем в %APPDATA%\BrickPad
		dir, e := os.UserConfigDir()
		if e != nil {
			return
		}
		os.MkdirAll(filepath.Join(dir, "BrickPad"), 0755)
		if f, err = os.OpenFile(filepath.Join(dir, "BrickPad", "brickpad-log.txt"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644); err != nil {
			return
		}
	}
	defer f.Close()
	fmt.Fprintf(f, "%s  %s\n", time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, a...))
}

// упала программа — записать причину
func crashLog() {
	if r := recover(); r != nil {
		logf("СБОЙ: %v\n%s", r, debug.Stack())
		panic(r)
	}
}
