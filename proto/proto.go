// Package proto — общий формат сообщений между приставкой и компьютером.
//
//	компьютер → широковещательно :47998   «BPADPC1» + имя компьютера   (поиск)
//	компьютер → приставке :47998          «BPADACK»                    (связь есть)
//	приставка → компьютеру :47999         состояние геймпада, 24 байта
package proto

import (
	"encoding/binary"
	"errors"
)

const (
	BeaconPort = 47998
	StatePort  = 47999
	Beacon     = "BPADPC1"
	Ack        = "BPADACK"
	stateMagic = "BPD1"
	StateSize  = 24
)

// Кнопки — как в XInput / XUSB_REPORT (геймпад Xbox 360)
const (
	DpadUp    = 0x0001
	DpadDown  = 0x0002
	DpadLeft  = 0x0004
	DpadRight = 0x0008
	Start     = 0x0010
	Back      = 0x0020
	LThumb    = 0x0040
	RThumb    = 0x0080
	LShoulder = 0x0100
	RShoulder = 0x0200
	Guide     = 0x0400
	A         = 0x1000
	B         = 0x2000
	X         = 0x4000
	Y         = 0x8000
)

// Кнопки Brick Pro, которых нет у геймпада Xbox: показываются в окне, в Windows не уходят.
const (
	ExMenu = 0x01 // левая нижняя — меню Brick
	ExFn1  = 0x02 // верхние по центру
	ExFn2  = 0x04
)

type State struct {
	Seq            uint32
	Buttons        uint16
	LT, RT         uint8
	LX, LY, RX, RY int16 // −32768…32767, вверх и вправо — плюс
	Bye            bool  // приставка выходит — отпустить всё
	Extra          uint8 // ExMenu | ExFn1 | ExFn2
}

func (s *State) Marshal() []byte {
	b := make([]byte, StateSize)
	copy(b, stateMagic)
	le := binary.LittleEndian
	le.PutUint32(b[4:], s.Seq)
	le.PutUint16(b[8:], s.Buttons)
	b[10], b[11] = s.LT, s.RT
	le.PutUint16(b[12:], uint16(s.LX))
	le.PutUint16(b[14:], uint16(s.LY))
	le.PutUint16(b[16:], uint16(s.RX))
	le.PutUint16(b[18:], uint16(s.RY))
	if s.Bye {
		b[20] = 1
	}
	b[21] = s.Extra
	return b
}

func Unmarshal(b []byte) (State, error) {
	var s State
	if len(b) < StateSize || string(b[:4]) != stateMagic {
		return s, errors.New("не пакет геймпада")
	}
	le := binary.LittleEndian
	s.Seq = le.Uint32(b[4:])
	s.Buttons = le.Uint16(b[8:])
	s.LT, s.RT = b[10], b[11]
	s.LX = int16(le.Uint16(b[12:]))
	s.LY = int16(le.Uint16(b[14:]))
	s.RX = int16(le.Uint16(b[16:]))
	s.RY = int16(le.Uint16(b[18:]))
	s.Bye = b[20]&1 != 0
	s.Extra = b[21]
	return s, nil
}
