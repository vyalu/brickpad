package main

// «Геймпад для ПК» — кнопки и стики приставки уходят по Wi-Fi на компьютер,
// где BrickPad.exe создаёт виртуальный геймпад Xbox 360.

import (
	"embed"
	"fmt"
	"image"
	"image/color"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"brickpad/proto"
)

//go:embed assets/*
var assets embed.FS

var (
	cBg     = color.RGBA{11, 12, 15, 255}
	cPanel  = color.RGBA{24, 26, 32, 255}
	cLine   = color.RGBA{44, 47, 56, 255}
	cText   = color.RGBA{238, 240, 244, 255}
	cText2  = color.RGBA{161, 167, 179, 255}
	cText3  = color.RGBA{105, 111, 124, 255}
	cAccent = color.RGBA{197, 242, 92, 255}
	cWarn   = color.RGBA{255, 179, 71, 255}
	cOn     = color.RGBA{197, 242, 92, 255}
)

// ---------- связь ----------

type Link struct {
	sync.Mutex
	pc       *net.UDPAddr
	pcName   string
	lastSeen time.Time // последний сигнал от компьютера
	lastAck  time.Time
	sent     uint64
}

func (l *Link) status() (connected, found bool, name string, ip string) {
	l.Lock()
	defer l.Unlock()
	found = l.pc != nil && time.Since(l.lastSeen) < 4*time.Second
	connected = found && time.Since(l.lastAck) < 3*time.Second
	if l.pc != nil {
		ip = l.pc.IP.String()
	}
	return connected, found, l.pcName, ip
}

func (l *Link) listen() {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{Port: proto.BeaconPort})
	if err != nil {
		log.Printf("listen %d: %v", proto.BeaconPort, err)
		return
	}
	buf := make([]byte, 512)
	for {
		n, from, err := conn.ReadFromUDP(buf)
		if err != nil {
			continue
		}
		msg := string(buf[:n])
		l.Lock()
		switch {
		case strings.HasPrefix(msg, proto.Beacon):
			name := strings.TrimSpace(strings.TrimPrefix(msg, proto.Beacon))
			if l.pc == nil || time.Since(l.lastSeen) > 4*time.Second || l.pc.IP.Equal(from.IP) {
				if l.pc == nil || !l.pc.IP.Equal(from.IP) {
					log.Printf("компьютер: %s (%s)", name, from.IP)
				}
				l.pc = &net.UDPAddr{IP: from.IP, Port: proto.StatePort}
				l.pcName = name
				l.lastSeen = time.Now()
			}
		case strings.HasPrefix(msg, proto.Ack):
			if l.pc != nil && l.pc.IP.Equal(from.IP) {
				l.lastAck, l.lastSeen = time.Now(), time.Now()
			}
		}
		l.Unlock()
	}
}

// IP адрес можно задать вручную: файл pc.txt рядом с приложением
func (l *Link) manual() {
	b, err := os.ReadFile(filepath.Join(appDir, "pc.txt"))
	if err != nil {
		return
	}
	ip := net.ParseIP(strings.TrimSpace(string(b)))
	if ip == nil {
		return
	}
	l.Lock()
	l.pc = &net.UDPAddr{IP: ip, Port: proto.StatePort}
	l.pcName = ip.String()
	l.lastSeen = time.Now().Add(time.Hour) // считаем найденным всегда
	l.Unlock()
	log.Printf("компьютер задан вручную: %s", ip)
}

func (l *Link) sender(p *Pad, stop <-chan struct{}) {
	conn, err := net.ListenUDP("udp4", nil)
	if err != nil {
		log.Printf("udp: %v", err)
		return
	}
	defer conn.Close()
	var seq uint32
	tick := time.NewTicker(100 * time.Millisecond) // и без нажатий шлём состояние — связь видна
	defer tick.Stop()
	send := func(bye bool) {
		l.Lock()
		to := l.pc
		l.Unlock()
		if to == nil {
			return
		}
		s := p.snapshot()
		seq++
		s.Seq, s.Bye = seq, bye
		conn.WriteToUDP(s.Marshal(), to)
		l.Lock()
		l.sent++
		l.Unlock()
	}
	for {
		select {
		case <-p.changed:
			send(false)
		case <-tick.C:
			send(false)
		case <-stop:
			for i := 0; i < 3; i++ { // «отпусти всё» — на случай потери пакета
				send(true)
				time.Sleep(20 * time.Millisecond)
			}
			return
		}
	}
}

// ---------- экран ----------

var W, H = 1024, 768

func myIP() string {
	if v := os.Getenv("FAKEIP"); v != "" { // для скриншотов
		return v
	}
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && !n.IP.IsLoopback() && n.IP.To4() != nil {
			return n.IP.String()
		}
	}
	return ""
}

func render(p *Pad, l *Link) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	fill(img, img.Rect, cBg)
	t, b, s := fonts["title"], fonts["body"], fonts["small"]
	pad := 48

	t.draw(img, "Геймпад для ПК", pad, 36, cText)
	ip := myIP()
	if ip == "" {
		ip = "нет Wi-Fi"
	}
	s.draw(img, "Приставка: "+ip, W-pad-s.width("Приставка: "+ip), 50, cText2)

	// статус
	connected, found, name, pcip := l.status()
	card := image.Rect(pad, 112, W-pad, 112+120)
	roundRect(img, card, 20, cPanel)
	dotC, head, sub := cWarn, "Ищу компьютер…", "Запустите BrickPad.exe на компьютере в той же сети Wi-Fi."
	switch {
	case connected:
		dotC, head, sub = cOn, "Подключено: "+name, "Кнопки уходят на "+pcip+". Компьютер видит геймпад Xbox 360."
	case found:
		dotC, head, sub = cWarn, "Компьютер найден: "+name, "Соединяемся… Если долго — разрешите BrickPad в брандмауэре Windows."
	case ip == "нет Wi-Fi":
		dotC, head, sub = color.RGBA{255, 107, 107, 255}, "Нет подключения к Wi-Fi", "Включите Wi-Fi в настройках NextUI."
	}
	circle(img, card.Min.X+40, card.Min.Y+44, 10, dotC)
	b.draw(img, fit(b, head, card.Dx()-100), card.Min.X+66, card.Min.Y+26, cText)
	s.draw(img, fit(s, sub, card.Dx()-100), card.Min.X+66, card.Min.Y+72, cText2)

	drawPad(img, p.snapshot(), image.Rect(pad, 262, W-pad, H-90))

	hint := "Экран гаснет через 15 с · SELECT + START — включить, держать 2 с — выход"
	if !connected {
		hint = "B — выход  ·  или удерживайте SELECT + START"
	}
	s.center(img, hint, W/2, H-62, cText3)
	return img
}

func fit(f *font, s string, w int) string {
	for f.width(s) > w && len([]rune(s)) > 1 {
		r := []rune(s)
		s = string(r[:len(r)-2]) + "…"
	}
	return s
}

// схема геймпада: подсвечено то, что нажато сейчас
func drawPad(img *image.RGBA, st proto.State, box image.Rectangle) {
	roundRect(img, box, 24, cPanel)
	on := func(bit uint16) color.RGBA {
		if st.Buttons&bit != 0 {
			return cOn
		}
		return cLine
	}
	s := fonts["small"]
	cx, cy := box.Min.X+box.Dx()/2, box.Min.Y+box.Dy()/2
	// плечи и курки
	bar := func(x, y int, label string, bit uint16, trig uint8) {
		roundRect(img, image.Rect(x, y, x+150, y+26), 13, on(bit))
		s.center(img, label, x+75, y+1, cBg)
		roundRect(img, image.Rect(x, y-22, x+150, y-12), 5, cLine)
		if w := int(trig) * 150 / 255; w > 10 {
			roundRect(img, image.Rect(x, y-22, x+w, y-12), 5, cOn)
		}
	}
	bar(box.Min.X+50, box.Min.Y+46, "LB", proto.LShoulder, st.LT)
	bar(box.Max.X-200, box.Min.Y+46, "RB", proto.RShoulder, st.RT)
	// крестовина
	dx, dy := box.Min.X+150, cy+10
	for _, d := range []struct {
		x, y int
		bit  uint16
	}{{0, -44, proto.DpadUp}, {0, 44, proto.DpadDown}, {-44, 0, proto.DpadLeft}, {44, 0, proto.DpadRight}} {
		roundRect(img, image.Rect(dx+d.x-20, dy+d.y-20, dx+d.x+20, dy+d.y+20), 6, on(d.bit))
	}
	// кнопки
	bx, by := box.Max.X-150, cy+10
	for _, k := range []struct {
		x, y int
		bit  uint16
		t    string
	}{{0, 46, proto.A, "A"}, {46, 0, proto.B, "B"}, {-46, 0, proto.X, "X"}, {0, -46, proto.Y, "Y"}} {
		circle(img, bx+k.x, by+k.y, 24, on(k.bit))
		s.center(img, k.t, bx+k.x, by+k.y-12, cBg)
	}
	// стики
	stick := func(x, y int, sx, sy int16, bit uint16) {
		circle(img, x, y, 46, cLine)
		circle(img, x, y, 42, cPanel)
		px := x + int(sx)*30/32768
		py := y - int(sy)*30/32768
		circle(img, px, py, 16, on(bit))
		if st.Buttons&bit == 0 && (sx > 4000 || sx < -4000 || sy > 4000 || sy < -4000) {
			circle(img, px, py, 16, cAccent)
		}
	}
	stick(cx-110, cy+70, st.LX, st.LY, proto.LThumb)
	stick(cx+110, cy+70, st.RX, st.RY, proto.RThumb)
	// SELECT / START / MENU
	for i, k := range []struct {
		bit uint16
		t   string
	}{{proto.Back, "SELECT"}, {proto.Start, "START"}} {
		x := cx - 65 + i*130
		roundRect(img, image.Rect(x-50, cy-50, x+50, cy-22), 14, on(k.bit))
		s.center(img, k.t, x, cy-49, cBg)
	}
}

// ---------- запуск ----------

var appDir string

func main() {
	exe, _ := os.Executable()
	appDir = os.Getenv("APPDIR")
	if appDir == "" {
		appDir = filepath.Dir(exe)
	}
	if lf, err := os.OpenFile(filepath.Join(appDir, "log.txt"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644); err == nil {
		log.SetOutput(io.MultiWriter(os.Stderr, lf))
	}
	loadFonts()
	fb := openFB()
	if fb != nil {
		W, H = fb.w, fb.h
	} else if v := os.Getenv("FBSIZE"); v != "" {
		fmt.Sscanf(v, "%dx%d", &W, &H)
	}
	log.Printf("старт, экран %dx%d", W, H)

	p := newPad()
	p.start()
	l := &Link{}
	l.manual()
	go l.listen()
	stop := make(chan struct{})
	senderDone := make(chan struct{})
	go func() { l.sender(p, stop); close(senderDone) }()

	show := func() {
		img := render(p, l)
		if fb != nil {
			fb.show(img)
		} else if out := os.Getenv("SHOTDIR"); out != "" {
			saveShot(img, filepath.Join(out, strconv.FormatInt(time.Now().UnixNano(), 10)+".png"))
		}
	}
	lowCPU()
	defer restoreCPU()
	show()
	last := time.Now()
	lastState := p.snapshot()
	lastStatus := ""
	ip, ipAt := myIP(), time.Now()
	var comboSince, connectedSince time.Time
	screenOff := false
	setScreen := func(off bool) {
		if off == screenOff {
			return
		}
		screenOff = off
		if off {
			// сначала чёрный кадр — на случай, если подсветку выключить нельзя
			img := image.NewRGBA(image.Rect(0, 0, W, H))
			fill(img, img.Rect, color.RGBA{0, 0, 0, 255})
			if fb != nil {
				fb.show(img)
				fb.blank(true)
			}
			log.Printf("экран выключен")
		} else {
			if fb != nil {
				fb.blank(false)
			}
			show()
			last = time.Now()
			log.Printf("экран включён")
		}
	}
	defer func() {
		if screenOff && fb != nil {
			fb.blank(false)
		}
	}()
	for {
		time.Sleep(50 * time.Millisecond)
		st := p.snapshot()
		if time.Since(ipAt) > 3*time.Second {
			ip, ipAt = myIP(), time.Now()
		}
		connected, found, name, _ := l.status()
		status := fmt.Sprint(connected, found, name, ip)
		// выход: SELECT + START вместе дольше 2 секунд
		if st.Buttons&(proto.Back|proto.Start) == proto.Back|proto.Start {
			if comboSince.IsZero() {
				comboSince = time.Now()
				if screenOff { // экран погашен — нажатие SELECT + START включает его ещё на 15 с
					setScreen(false)
					connectedSince = time.Now()
				}
			} else if time.Since(comboSince) > 2*time.Second {
				break
			}
		} else {
			comboSince = time.Time{}
		}
		if !connected && st.Buttons&proto.B != 0 && lastState.Buttons&proto.B == 0 {
			break
		}
		// во время игры экран не нужен: гасим через 15 с после подключения
		if connected {
			if connectedSince.IsZero() {
				connectedSince = time.Now()
			}
			if time.Since(connectedSince) > 15*time.Second {
				setScreen(true)
			}
		} else {
			connectedSince = time.Time{}
			setScreen(false)
		}
		if screenOff {
			lastState, lastStatus = st, status
			continue
		}
		// перерисовка не чаще 4 раз в секунду
		if (st != lastState || status != lastStatus || time.Since(last) > 2*time.Second) && time.Since(last) > 250*time.Millisecond {
			show()
			last, lastState, lastStatus = time.Now(), st, status
		}
	}
	close(stop)
	<-senderDone
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	fill(img, img.Rect, cBg)
	fonts["title"].center(img, "Выходим…", W/2, H/2-24, cText)
	if fb != nil {
		fb.show(img)
	}
	l.Lock()
	log.Printf("выход, отправлено пакетов: %d", l.sent)
	l.Unlock()
}
