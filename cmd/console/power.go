package main

// Экономия: гасим экран во время игры и снижаем частоту процессора.

import (
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

const fbioBlank = 0x4611

// FB_BLANK_UNBLANK = 0, FB_BLANK_POWERDOWN = 4
func (d *fbDev) blank(off bool) bool {
	mode := 0
	if off {
		mode = 4
	}
	// аргумент FBIOBLANK — число, а не указатель
	backlight(off) // главное — подсветка: без неё «чёрный» экран светится серым
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, d.f.Fd(), fbioBlank, uintptr(mode)); e != 0 {
		log.Printf("экран: FBIOBLANK %v: %v", off, e)
		return false
	}
	return true
}

// Подсветка через драйвер дисплея Allwinner (/dev/disp), как в самом NextUI:
// DISP_LCD_SET_BRIGHTNESS = 0x102, DISP_LCD_GET_BRIGHTNESS = 0x103, аргумент — unsigned long[4].
const (
	dispSetBright = 0x102
	dispGetBright = 0x103
)

var savedBright = -1

func dispIoctl(req uintptr, val uintptr) (uintptr, error) {
	f, err := os.OpenFile("/dev/disp", os.O_RDWR, 0)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	param := [4]uint64{0, uint64(val), 0, 0}
	r, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), req, uintptr(unsafe.Pointer(&param[0])))
	if e != 0 {
		return 0, e
	}
	return r, nil
}

// Запасной путь: sysfs-подсветка (есть не на всех прошивках)
const sysBright = "/sys/class/backlight/backlight0/brightness"

var savedSys = -1

func sysBacklight(off bool) {
	if _, err := os.Stat(sysBright); err != nil {
		return
	}
	if off {
		if v, err := strconv.Atoi(readStr(sysBright)); err == nil && v > 0 && savedSys < 0 {
			savedSys = v
		}
		os.WriteFile(sysBright, []byte("0"), 0644)
		return
	}
	if savedSys > 0 {
		os.WriteFile(sysBright, []byte(strconv.Itoa(savedSys)), 0644)
	}
	savedSys = -1
}

func backlight(off bool) {
	if !off {
		defer sysBacklight(false)
	} else {
		defer sysBacklight(true)
	}
	if off {
		if savedBright < 0 {
			if r, err := dispIoctl(dispGetBright, 0); err == nil && r > 0 && r <= 255 {
				savedBright = int(r)
			}
		}
		if _, err := dispIoctl(dispSetBright, 0); err != nil {
			log.Printf("подсветка: выключить: %v", err)
		} else {
			log.Printf("подсветка выключена (была %d)", savedBright)
		}
		return
	}
	v := savedBright
	if v <= 0 {
		v = 100 // не узнали прежнюю яркость — средняя
	}
	dispIoctl(dispSetBright, 8) // NextUI на Brick тоже сначала «будит» подсветку малым значением
	if _, err := dispIoctl(dispSetBright, uintptr(v)); err != nil {
		log.Printf("подсветка: включить: %v", err)
	}
	savedBright = -1
}

type cpuState struct {
	dir, gov, max, speed string
}

var savedCPU []cpuState

func readStr(p string) string {
	b, _ := os.ReadFile(p)
	return strings.TrimSpace(string(b))
}

// lowCPU — ограничить частоту ядер (~1 ГГц хватает с запасом)
func lowCPU() {
	dirs, _ := filepath.Glob("/sys/devices/system/cpu/cpu[0-9]*/cpufreq")
	for _, d := range dirs {
		st := cpuState{dir: d, gov: readStr(d + "/scaling_governor"), max: readStr(d + "/scaling_max_freq"), speed: readStr(d + "/scaling_setspeed")}
		var freqs []int
		for _, f := range strings.Fields(readStr(d + "/scaling_available_frequencies")) {
			if v, err := strconv.Atoi(f); err == nil {
				freqs = append(freqs, v)
			}
		}
		sort.Ints(freqs)
		target := 0
		for _, f := range freqs {
			if f >= 1000000 {
				target = f
				break
			}
		}
		if target == 0 && len(freqs) > 0 {
			target = freqs[len(freqs)-1]
		}
		if target == 0 {
			continue
		}
		var err error
		if st.gov == "userspace" {
			err = os.WriteFile(d+"/scaling_setspeed", []byte(strconv.Itoa(target)), 0644)
		} else {
			err = os.WriteFile(d+"/scaling_max_freq", []byte(strconv.Itoa(target)), 0644)
		}
		log.Printf("процессор %s: %s, max %s → %d (%v)", filepath.Base(filepath.Dir(d)), st.gov, st.max, target, err)
		if err == nil {
			savedCPU = append(savedCPU, st)
		}
	}
}

func restoreCPU() {
	for _, st := range savedCPU {
		if st.gov == "userspace" && st.speed != "" && !strings.Contains(st.speed, "unsupported") {
			os.WriteFile(st.dir+"/scaling_setspeed", []byte(st.speed), 0644)
		} else if st.max != "" {
			os.WriteFile(st.dir+"/scaling_max_freq", []byte(st.max), 0644)
		}
	}
}
