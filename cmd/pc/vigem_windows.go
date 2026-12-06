//go:build windows

package main

// Виртуальный геймпад Xbox 360 через ViGEmClient.dll (нужен драйвер ViGEmBus).

import (
	"fmt"
	"syscall"
	"unsafe"

	"brickpad/proto"
)

var (
	dll           = syscall.NewLazyDLL("ViGEmClient.dll")
	pAlloc        = dll.NewProc("vigem_alloc")
	pConnect      = dll.NewProc("vigem_connect")
	pX360Alloc    = dll.NewProc("vigem_target_x360_alloc")
	pTargetAdd    = dll.NewProc("vigem_target_add")
	pTargetRemove = dll.NewProc("vigem_target_remove")
	pTargetFree   = dll.NewProc("vigem_target_free")
	pX360Update   = dll.NewProc("vigem_target_x360_update")
	kernel32      = syscall.NewLazyDLL("kernel32.dll")
)

const vigemOK = 0x20000000

// XUSB_REPORT: 12 байт; в Windows x64 структура больше 8 байт передаётся по указателю
type xusbReport struct {
	Buttons        uint16
	LT, RT         uint8
	LX, LY, RX, RY int16
}

type Gamepad struct {
	client, target uintptr
	added          bool
}

func setupConsole() {
	kernel32.NewProc("SetConsoleOutputCP").Call(65001)
	kernel32.NewProc("SetConsoleTitleW").Call(uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr("BrickPad — геймпад из TrimUI Brick Pro"))))
}

func newGamepad() (*Gamepad, error) {
	if err := dll.Load(); err != nil {
		return nil, fmt.Errorf("не найден файл ViGEmClient.dll — он должен лежать рядом с BrickPad.exe")
	}
	c, _, _ := pAlloc.Call()
	if c == 0 {
		return nil, fmt.Errorf("не удалось инициализировать ViGEm")
	}
	if r, _, _ := pConnect.Call(c); r != vigemOK {
		return nil, fmt.Errorf("не найден драйвер ViGEmBus (код %#x) — установите ViGEmBusSetup_x64.msi из архива и перезагрузите компьютер", r)
	}
	return &Gamepad{client: c}, nil
}

func (g *Gamepad) plug() error {
	if g.added {
		return nil
	}
	t, _, _ := pX360Alloc.Call()
	if t == 0 {
		return fmt.Errorf("не удалось создать геймпад")
	}
	if r, _, _ := pTargetAdd.Call(g.client, t); r != vigemOK {
		pTargetFree.Call(t)
		return fmt.Errorf("не удалось подключить геймпад (код %#x)", r)
	}
	g.target, g.added = t, true
	return nil
}

func (g *Gamepad) unplug() {
	if !g.added {
		return
	}
	pTargetRemove.Call(g.client, g.target)
	pTargetFree.Call(g.target)
	g.added = false
}

func (g *Gamepad) update(s proto.State) {
	if !g.added {
		return
	}
	r := xusbReport{s.Buttons, s.LT, s.RT, s.LX, s.LY, s.RX, s.RY}
	pX360Update.Call(g.client, g.target, uintptr(unsafe.Pointer(&r)))
}
