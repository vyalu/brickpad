package main

// Чтение кнопок и стиков из /dev/input/event* (без SDL).
// Встроенный геймпад Brick Pro представляется системе как «Xbox 360 Controller»,
// поэтому коды кнопок и осей — как у xpad в Linux.

import (
	"encoding/binary"
	"log"
	"math"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"unsafe"

	"brickpad/proto"
)

const (
	evKey = 1
	evAbs = 3
)

// кнопки Linux → кнопки Xbox (по расположению: нижняя — A, правая — B, левая — X, верхняя — Y)
var btnMap = map[uint16]uint16{
	304: proto.A, 305: proto.B, 307: proto.X, 308: proto.Y, // BTN_SOUTH/EAST/NORTH/WEST
	310: proto.LShoulder, 311: proto.RShoulder,
	314: proto.Back, 315: proto.Start, // 316 — MENU (меню Brick), см. exMap
	317: proto.LThumb, 318: proto.RThumb,
	544: proto.DpadUp, 545: proto.DpadDown, 546: proto.DpadLeft, 547: proto.DpadRight,
}

// кнопки Brick Pro без пары на геймпаде Xbox — только подсветка в окне на компьютере.
// Коды уточняются по log.txt («кнопка: код N»).
var exMap = map[uint16]uint8{
	316: proto.ExMenu, // как в keymon NextUI для Brick Pro: 314 SELECT, 315 START, 316 MENU
	59:  proto.ExFn1,  // KEY_F1 — найдено по log.txt
	60:  proto.ExFn2,  // KEY_F2
}

const (
	btnTL2 = 312 // курки, если они кнопки, а не оси
	btnTR2 = 313
)

type axisInfo struct{ min, max, center int32 }

type Pad struct {
	sync.Mutex
	st      proto.State
	axes    map[uint16]axisInfo
	changed chan struct{}
	seen    map[uint16]bool
	devices []string
	raw     [5]int16 // стики до мёртвой зоны
	logged  int
}

func newPad() *Pad {
	return &Pad{axes: map[uint16]axisInfo{}, changed: make(chan struct{}, 1), seen: map[uint16]bool{}}
}

func (p *Pad) notify() {
	select {
	case p.changed <- struct{}{}:
	default:
	}
}

// EVIOCGABS(abs) = _IOR('E', 0x40 + abs, struct input_absinfo)
func absInfo(f *os.File, code uint16) (axisInfo, bool) {
	var buf [6]int32 // value, minimum, maximum, fuzz, flat, resolution
	req := uintptr(0x80184540 + uint32(code))
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), req, uintptr(unsafe.Pointer(&buf[0]))); e != 0 {
		return axisInfo{}, false
	}
	if buf[2] <= buf[1] {
		return axisInfo{}, false
	}
	// центр стика берём по текущему положению при запуске (стик у Brick Pro отдыхает не ровно посередине)
	c := buf[0]
	mid := (buf[1] + buf[2]) / 2
	if span := buf[2] - buf[1]; c <= buf[1]+span/4 || c >= buf[2]-span/4 {
		c = mid // при запуске стик явно отклонён — берём середину
	}
	return axisInfo{buf[1], buf[2], c}, true
}

// перевести значение оси в −32768…32767
func scaleAxis(v int32, ai axisInfo) int16 {
	c := ai.center
	if c <= ai.min || c >= ai.max {
		c = (ai.min + ai.max) / 2
	}
	var r float64
	if v >= c { // половины считаем отдельно — центр не обязан быть посередине
		r = float64(v-c) / float64(ai.max-c) * 32767
	} else {
		r = float64(v-c) / float64(c-ai.min) * 32768
	}
	if r > 32767 {
		r = 32767
	}
	if r < -32768 {
		r = -32768
	}
	return int16(r)
}

func scaleTrigger(v int32, ai axisInfo) uint8 {
	r := float64(v-ai.min) / float64(ai.max-ai.min) * 255
	if r < 0 {
		r = 0
	}
	if r > 255 {
		r = 255
	}
	return uint8(r)
}

func (p *Pad) start() {
	pattern := "/dev/input/event*"
	if g := os.Getenv("INPUTGLOB"); g != "" {
		pattern = g
	}
	devs, _ := filepath.Glob(pattern)
	if os.Getenv("FAKEAXES") != "" { // проверка на компьютере: у FIFO нет осей
		for _, c := range []uint16{0, 1, 3, 4} {
			p.axes[c] = axisInfo{-32768, 32767, 0}
		}
		p.axes[2], p.axes[5] = axisInfo{0, 255, 0}, axisInfo{0, 255, 0}
	}
	for _, d := range devs {
		f, err := os.Open(d)
		if err != nil {
			continue
		}
		log.Printf("%s: «%s»", d, devName(f))
		p.Lock()
		for _, code := range []uint16{0, 1, 2, 3, 4, 5, 9, 10} {
			if ai, ok := absInfo(f, code); ok {
				p.axes[code] = ai
				log.Printf("%s: ось %d %d…%d, центр %d", d, code, ai.min, ai.max, ai.center)
			}
		}
		p.devices = append(p.devices, d)
		p.Unlock()
		go p.read(f, d)
	}
}

func (p *Pad) read(f *os.File, name string) {
	buf := make([]byte, 24) // input_event на 64-битном Linux
	for {
		n := 0
		for n < len(buf) {
			m, err := f.Read(buf[n:])
			if err != nil {
				log.Printf("%s: %v", name, err)
				return
			}
			n += m
		}
		typ := binary.LittleEndian.Uint16(buf[16:])
		code := binary.LittleEndian.Uint16(buf[18:])
		val := int32(binary.LittleEndian.Uint32(buf[20:]))
		p.handle(typ, code, val, name)
	}
}

func (p *Pad) handle(typ, code uint16, val int32, dev ...string) {
	p.Lock()
	defer p.Unlock()
	if len(dev) == 0 {
		dev = []string{"?"}
	}
	s := &p.st
	before := *s
	if typ == 5 && p.logged < 300 { // EV_SW — переключатели (вдруг FN — это они)
		p.logged++
		log.Printf("переключатель: код %d = %d (%s)", code, val, dev[0])
	}
	switch typ {
	case evKey:
		if val == 1 && p.logged < 300 { // в лог — каждое нажатие: код и устройство (для отладки раскладки)
			p.logged++
			log.Printf("кнопка: код %d (%s)", code, dev[0])
		}
		if bit, ok := exMap[code]; ok {
			if val != 0 {
				s.Extra |= bit
			} else {
				s.Extra &^= bit
			}
		}
		if bit, ok := btnMap[code]; ok {
			if val != 0 {
				s.Buttons |= bit
			} else {
				s.Buttons &^= bit
			}
		}
		switch code {
		case btnTL2:
			s.LT = map[bool]uint8{true: 255, false: 0}[val != 0]
		case btnTR2:
			s.RT = map[bool]uint8{true: 255, false: 0}[val != 0]
		}
	case evAbs:
		ai, ok := p.axes[code]
		switch code {
		case 0: // левый стик X
			if ok {
				p.raw[0] = scaleAxis(val, ai)
			}
		case 1: // левый стик Y (в Linux вниз — плюс, в XInput вверх — плюс)
			if ok {
				p.raw[1] = invert(scaleAxis(val, ai))
			}
		case 3:
			if ok {
				p.raw[3] = scaleAxis(val, ai)
			}
		case 4:
			if ok {
				p.raw[4] = invert(scaleAxis(val, ai))
			}
		case 2: // левый курок
			if ok {
				s.LT = scaleTrigger(val, ai)
			}
		case 5:
			if ok {
				s.RT = scaleTrigger(val, ai)
			}
		case 10: // ABS_BRAKE — левый курок у некоторых геймпадов
			if ok {
				s.LT = scaleTrigger(val, ai)
			}
		case 9: // ABS_GAS — правый курок
			if ok {
				s.RT = scaleTrigger(val, ai)
			}
		case 16: // крестовина X
			s.Buttons &^= proto.DpadLeft | proto.DpadRight
			if val < 0 {
				s.Buttons |= proto.DpadLeft
			} else if val > 0 {
				s.Buttons |= proto.DpadRight
			}
		case 17:
			s.Buttons &^= proto.DpadUp | proto.DpadDown
			if val < 0 {
				s.Buttons |= proto.DpadUp
			} else if val > 0 {
				s.Buttons |= proto.DpadDown
			}
		}
	}
	if typ == evAbs && code <= 4 {
		s.LX, s.LY = p.dead(p.raw[0], p.raw[1])
		s.RX, s.RY = p.dead(p.raw[3], p.raw[4])
	}
	if *s != before {
		p.notify()
	}
}

func (p *Pad) snapshot() proto.State {
	p.Lock()
	defer p.Unlock()
	return p.st
}

// круглая мёртвая зона ~9%: дрожание стика в покое не доходит до компьютера,
// а дальше ход растянут, чтобы до края по-прежнему доставало 100 %
const deadZone = 0.09

func (p *Pad) dead(x, y int16) (int16, int16) {
	fx, fy := float64(x)/32767, float64(y)/32767
	m := math.Hypot(fx, fy)
	if m < deadZone {
		return 0, 0
	}
	k := (m - deadZone) / (1 - deadZone) / m
	clamp := func(v float64) int16 {
		v *= 32767
		if v > 32767 {
			return 32767
		}
		if v < -32768 {
			return -32768
		}
		return int16(v)
	}
	return clamp(fx * k), clamp(fy * k)
}

func invert(v int16) int16 {
	if v == -32768 {
		return 32767
	}
	return -v
}

// EVIOCGNAME(255)
func devName(f *os.File) string {
	var b [255]byte
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), 0x80ff4506, uintptr(unsafe.Pointer(&b[0]))); e != 0 {
		return "?"
	}
	n := 0
	for n < len(b) && b[n] != 0 {
		n++
	}
	return string(b[:n])
}
