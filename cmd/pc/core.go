package main

// Сеть и виртуальный геймпад — общая часть для окна (Windows) и проверки на Linux.

import (
	"net"
	"os"
	"sync"
	"time"

	"brickpad/proto"
)

type Core struct {
	sync.Mutex
	version   int // растёт при любом изменении — окно знает, что пора перерисовать
	err       string
	console   string // IP приставки, если подключена
	state     proto.State
	rate      int // пакетов в секунду
	pad       *Gamepad
	connected time.Time
}

func (c *Core) bump() { c.version++ }

func (c *Core) snapshot() (ver int, err, console string, st proto.State, rate int, since time.Time) {
	c.Lock()
	defer c.Unlock()
	return c.version, c.err, c.console, c.state, c.rate, c.connected
}

func (c *Core) setErr(e string) {
	c.Lock()
	c.err = e
	c.bump()
	c.Unlock()
}

// адреса для широковещательного поиска: общий и по каждой сети компьютера
func broadcastAddrs() []*net.UDPAddr {
	out := []*net.UDPAddr{{IP: net.IPv4bcast, Port: proto.BeaconPort}}
	ifs, _ := net.Interfaces()
	for _, ifc := range ifs {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			n, ok := a.(*net.IPNet)
			if !ok || n.IP.To4() == nil {
				continue
			}
			ip := n.IP.To4()
			bc := make(net.IP, 4)
			for i := range bc {
				bc[i] = ip[i] | ^n.Mask[len(n.Mask)-4+i]
			}
			out = append(out, &net.UDPAddr{IP: bc, Port: proto.BeaconPort})
		}
	}
	return out
}

func (c *Core) run() {
	pad, err := newGamepad()
	if err != nil {
		c.setErr(err.Error())
		return
	}
	c.pad = pad
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{Port: proto.StatePort})
	if err != nil {
		c.setErr("Порт UDP 47999 занят — BrickPad уже запущен?")
		return
	}
	host, _ := os.Hostname()
	go func() { // «я здесь» — раз в секунду
		bc, err := net.ListenUDP("udp4", nil)
		if err != nil {
			return
		}
		msg := []byte(proto.Beacon + " " + host)
		for {
			for _, a := range broadcastAddrs() {
				bc.WriteToUDP(msg, a)
			}
			time.Sleep(time.Second)
		}
	}()

	buf := make([]byte, 64)
	var console *net.UDPAddr
	var lastAck, lastPacket, rateAt time.Time
	var lastSeq uint32
	count := 0
	disconnect := func() {
		pad.update(proto.State{})
		pad.unplug()
		console = nil
		c.Lock()
		c.console, c.state, c.rate = "", proto.State{}, 0
		c.bump()
		c.Unlock()
	}
	for {
		conn.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
		n, from, err := conn.ReadFromUDP(buf)
		if err != nil {
			if console != nil && time.Since(lastPacket) > 2*time.Second {
				disconnect()
			}
			continue
		}
		s, err := proto.Unmarshal(buf[:n])
		if err != nil {
			continue
		}
		if s.Bye && (console == nil || !console.IP.Equal(from.IP)) {
			continue
		}
		if console == nil || !console.IP.Equal(from.IP) {
			if err := pad.plug(); err != nil {
				c.setErr(err.Error())
				continue
			}
			console = &net.UDPAddr{IP: from.IP, Port: proto.BeaconPort}
			lastSeq, count, rateAt = 0, 0, time.Now()
			c.Lock()
			c.console, c.connected, c.err = from.IP.String(), time.Now(), ""
			c.bump()
			c.Unlock()
		}
		lastPacket = time.Now()
		if time.Since(lastAck) > 700*time.Millisecond {
			conn.WriteToUDP([]byte(proto.Ack), console)
			lastAck = time.Now()
		}
		if s.Bye {
			disconnect()
			continue
		}
		if s.Seq != 0 && s.Seq < lastSeq && lastSeq-s.Seq < 1000 {
			continue
		}
		lastSeq = s.Seq
		s.Seq = 0
		count++
		c.Lock()
		if s != c.state {
			pad.update(s)
			c.state = s
			c.bump()
		}
		if time.Since(rateAt) >= time.Second {
			c.rate = count
			count, rateAt = 0, time.Now()
			c.bump()
		}
		c.Unlock()
	}
}
