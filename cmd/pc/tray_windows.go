//go:build windows && !console

package main

// Значок в трее: подсказка со статусом, меню «Открыть / Запускать с Windows / Выход».

import (
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

var (
	shell32  = syscall.NewLazyDLL("shell32.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")

	pShellNotifyIcon       = shell32.NewProc("Shell_NotifyIconW")
	pCreatePopupMenu       = user32.NewProc("CreatePopupMenu")
	pAppendMenu            = user32.NewProc("AppendMenuW")
	pSetMenuDefaultItem    = user32.NewProc("SetMenuDefaultItem")
	pTrackPopupMenu        = user32.NewProc("TrackPopupMenu")
	pDestroyMenu           = user32.NewProc("DestroyMenu")
	pGetCursorPos          = user32.NewProc("GetCursorPos")
	pSetForegroundWindow   = user32.NewProc("SetForegroundWindow")
	pPostMessage           = user32.NewProc("PostMessageW")
	pIsWindowVisible       = user32.NewProc("IsWindowVisible")
	pDestroyWindow         = user32.NewProc("DestroyWindow")
	pRegisterWindowMessage = user32.NewProc("RegisterWindowMessageW")
	pFindWindow            = user32.NewProc("FindWindowW")
	pCreateMutex           = kern32.NewProc("CreateMutexW")
	pRegOpenKeyEx          = advapi32.NewProc("RegOpenKeyExW")
	pRegSetValueEx         = advapi32.NewProc("RegSetValueExW")
	pRegQueryValueEx       = advapi32.NewProc("RegQueryValueExW")
	pRegDeleteValue        = advapi32.NewProc("RegDeleteValueW")
	pRegCloseKey           = advapi32.NewProc("RegCloseKey")
)

const (
	wmClose      = 0x0010
	wmSysCommand = 0x0112
	wmTray       = 0x8001 // WM_APP+1
	wmShowMe     = 0x8002

	nifMessage = 0x01
	nifIcon    = 0x02
	nifTip     = 0x04
	nifInfo    = 0x10

	menuOpen = 1
	menuAuto = 2
	menuExit = 3
)

type notifyIconData struct {
	cbSize           uint32
	hWnd             uintptr
	uID              uint32
	uFlags           uint32
	uCallbackMessage uint32
	hIcon            uintptr
	szTip            [128]uint16
	dwState          uint32
	dwStateMask      uint32
	szInfo           [256]uint16
	uVersion         uint32
	szInfoTitle      [64]uint16
	dwInfoFlags      uint32
	guidItem         [16]byte
	hBalloonIcon     uintptr
}

var (
	wmTaskbarCreated uintptr
	trayAdded        bool
	trayIcons        = map[string]uintptr{}
	trayState        = "?"
	trayTipText      string
)

func init() {
	n, _ := syscall.UTF16PtrFromString("TaskbarCreated")
	wmTaskbarCreated, _, _ = pRegisterWindowMessage.Call(uintptr(unsafe.Pointer(n)))
}

func copyUTF16(dst []uint16, s string) {
	u, _ := syscall.UTF16FromString(s)
	if len(u) > len(dst) {
		u = u[:len(dst)-1]
		u = append(u, 0)
	}
	copy(dst, u)
}

func trayIcon(state string) uintptr {
	if h, ok := trayIcons[state]; ok {
		return h
	}
	sz, _, _ := pGetSystemMetrics.Call(49) // SM_CXSMICON — с учётом масштаба экрана
	if sz < 16 {
		sz = 16
	}
	c := cKeyTxt // ожидание — серый
	switch state {
	case "on":
		c = cOn
	case "err":
		c = cErr
	}
	h := makeIconC(int(sz), c)
	trayIcons[state] = h
	return h
}

func trayData(flags uint32) notifyIconData {
	d := notifyIconData{hWnd: hwndMain, uID: 1, uFlags: flags, uCallbackMessage: wmTray}
	d.cbSize = uint32(unsafe.Sizeof(d))
	return d
}

func trayAdd() {
	if trayAdded {
		return
	}
	st := trayState
	if st == "?" {
		st = "wait"
	}
	d := trayData(nifMessage | nifIcon | nifTip)
	d.hIcon = trayIcon(st)
	if trayTipText == "" {
		trayTipText = "BrickPad — жду приставку"
	}
	copyUTF16(d.szTip[:], trayTipText)
	if r, _, _ := pShellNotifyIcon.Call(0, uintptr(unsafe.Pointer(&d))); r != 0 { // NIM_ADD
		trayAdded = true
	} else {
		logf("не удалось добавить значок в трей")
	}
}

func trayRemove() {
	if !trayAdded {
		return
	}
	d := trayData(0)
	pShellNotifyIcon.Call(2, uintptr(unsafe.Pointer(&d))) // NIM_DELETE
	trayAdded = false
}

// всплывающее уведомление Windows
func trayBalloon(title, text string) {
	d := trayData(nifInfo)
	copyUTF16(d.szInfoTitle[:], title)
	copyUTF16(d.szInfo[:], text)
	d.dwInfoFlags = 0x04 | 0x10 // NIIF_USER (наш значок) | NIIF_NOSOUND
	pShellNotifyIcon.Call(1, uintptr(unsafe.Pointer(&d)))
}

// обновить значок и подсказку, если статус изменился
func trayUpdate(e, console string) {
	st, tip := "wait", "BrickPad — жду приставку"
	switch {
	case e != "":
		st, tip = "err", "BrickPad — ошибка: "+e
	case console != "":
		st, tip = "on", "BrickPad — подключено: "+console
	}
	if st == trayState && tip == trayTipText {
		return
	}
	prev := trayState
	trayState, trayTipText = st, tip
	if !trayAdded {
		trayAdd()
		return
	}
	d := trayData(nifIcon | nifTip)
	d.hIcon = trayIcon(st)
	copyUTF16(d.szTip[:], tip)
	pShellNotifyIcon.Call(1, uintptr(unsafe.Pointer(&d))) // NIM_MODIFY
	switch {
	case st == "on" && prev != "on":
		trayBalloon("Приставка подключена", "В Windows появился геймпад Xbox 360 ("+console+").")
	case st == "wait" && prev == "on":
		trayBalloon("Приставка отключилась", "Геймпад убран из системы.")
	case st == "err":
		showWindow() // ошибку лучше сразу показать в окне
	}
}

func windowVisible() bool {
	r, _, _ := pIsWindowVisible.Call(hwndMain)
	return r != 0
}

func showWindow() {
	pShowWindow.Call(hwndMain, 9) // SW_RESTORE
	pShowWindow.Call(hwndMain, 5) // SW_SHOW
	pSetForegroundWindow.Call(hwndMain)
	lastVer = -1
	pInvalidateRect.Call(hwndMain, 0, 0)
}

func trayMenu(hwnd uintptr) {
	m, _, _ := pCreatePopupMenu.Call()
	add := func(flags, id uintptr, text string) {
		t, _ := syscall.UTF16PtrFromString(text)
		pAppendMenu.Call(m, flags, id, uintptr(unsafe.Pointer(t)))
	}
	add(0x1, 0, trayTipText) // MF_GRAYED — строка статуса
	add(0x800, 0, "")        // разделитель
	add(0, menuOpen, "Открыть окно")
	auto := uintptr(0)
	if autostartOn() {
		auto = 0x8 // MF_CHECKED
	}
	add(auto, menuAuto, "Запускать вместе с Windows")
	add(0x800, 0, "")
	add(0, menuExit, "Выход")
	pSetMenuDefaultItem.Call(m, menuOpen, 0)

	var pt struct{ x, y int32 }
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWindow.Call(hwnd) // иначе меню не закрывается щелчком мимо
	cmd, _, _ := pTrackPopupMenu.Call(m, 0x0100|0x0002|0x0020, uintptr(pt.x), uintptr(pt.y), 0, hwnd, 0)
	pPostMessage.Call(hwnd, 0, 0, 0)
	pDestroyMenu.Call(m)
	switch cmd {
	case menuOpen:
		showWindow()
	case menuAuto:
		setAutostart(!autostartOn())
	case menuExit:
		pDestroyWindow.Call(hwnd)
	}
}

// ---- один экземпляр ----

func singleInstance() bool {
	name, _ := syscall.UTF16PtrFromString("Local\\BrickPadSingleInstance")
	_, _, err := pCreateMutex.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if err == syscall.Errno(183) { // ERROR_ALREADY_EXISTS
		cls, _ := syscall.UTF16PtrFromString("BrickPadWindow")
		if w, _, _ := pFindWindow.Call(uintptr(unsafe.Pointer(cls)), 0); w != 0 {
			pPostMessage.Call(w, wmShowMe, 0, 0)
		}
		return false
	}
	return true
}

// ---- автозапуск (HKCU\...\Run, без прав администратора) ----

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

func openRun(access uintptr) (uintptr, bool) {
	k, _ := syscall.UTF16PtrFromString(runKey)
	var h uintptr
	r, _, _ := pRegOpenKeyEx.Call(0x80000001, uintptr(unsafe.Pointer(k)), 0, access, uintptr(unsafe.Pointer(&h)))
	return h, r == 0
}

func autostartOn() bool {
	h, ok := openRun(0x20019) // KEY_READ
	if !ok {
		return false
	}
	defer pRegCloseKey.Call(h)
	v, _ := syscall.UTF16PtrFromString("BrickPad")
	r, _, _ := pRegQueryValueEx.Call(h, uintptr(unsafe.Pointer(v)), 0, 0, 0, 0)
	return r == 0
}

func setAutostart(on bool) {
	h, ok := openRun(0x20006) // KEY_WRITE
	if !ok {
		logf("автозапуск: нет доступа к реестру")
		return
	}
	defer pRegCloseKey.Call(h)
	v, _ := syscall.UTF16PtrFromString("BrickPad")
	if !on {
		pRegDeleteValue.Call(h, uintptr(unsafe.Pointer(v)))
		return
	}
	exe, _ := os.Executable()
	data, _ := syscall.UTF16FromString(`"` + exe + `"`)
	pRegSetValueEx.Call(h, uintptr(unsafe.Pointer(v)), 0, 1, // REG_SZ
		uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)*2))
}

// при самом первом запуске подсказать, где искать программу
func firstRunHint() {
	dir, err := os.UserConfigDir()
	if err != nil {
		return
	}
	mark := filepath.Join(dir, "BrickPad", "first-run-done")
	if _, err := os.Stat(mark); err == nil {
		return
	}
	trayBalloon("BrickPad работает в трее", "Щёлкните по значку, чтобы открыть окно. Правая кнопка — меню и выход.")
	os.MkdirAll(filepath.Dir(mark), 0755)
	os.WriteFile(mark, nil, 0644)
}
