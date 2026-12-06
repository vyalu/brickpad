//go:build windows && !console

package main

// Окно BrickPad на чистом Win32: картинку рисует renderUI, окно её только выводит.

import (
	"image"
	"image/color"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"brickpad/proto"
)

var (
	user32 = syscall.NewLazyDLL("user32.dll")
	gdi32  = syscall.NewLazyDLL("gdi32.dll")
	dwmapi = syscall.NewLazyDLL("dwmapi.dll")
	kern32 = syscall.NewLazyDLL("kernel32.dll")

	pRegisterClassEx    = user32.NewProc("RegisterClassExW")
	pCreateWindowEx     = user32.NewProc("CreateWindowExW")
	pDefWindowProc      = user32.NewProc("DefWindowProcW")
	pGetMessage         = user32.NewProc("GetMessageW")
	pTranslateMessage   = user32.NewProc("TranslateMessage")
	pDispatchMessage    = user32.NewProc("DispatchMessageW")
	pPostQuitMessage    = user32.NewProc("PostQuitMessage")
	pBeginPaint         = user32.NewProc("BeginPaint")
	pEndPaint           = user32.NewProc("EndPaint")
	pInvalidateRect     = user32.NewProc("InvalidateRect")
	pSetTimer           = user32.NewProc("SetTimer")
	pLoadCursor         = user32.NewProc("LoadCursorW")
	pShowWindow         = user32.NewProc("ShowWindow")
	pAdjustWindowRectEx = user32.NewProc("AdjustWindowRectEx")
	pGetSystemMetrics   = user32.NewProc("GetSystemMetrics")
	pSetWindowPos       = user32.NewProc("SetWindowPos")
	pSendMessage        = user32.NewProc("SendMessageW")
	pCreateIconIndirect = user32.NewProc("CreateIconIndirect")
	pSetDpiAwarenessCtx = user32.NewProc("SetProcessDpiAwarenessContext")
	pSetProcessDPIAware = user32.NewProc("SetProcessDPIAware")
	pGetDpiForSystem    = user32.NewProc("GetDpiForSystem")
	pStretchDIBits      = gdi32.NewProc("StretchDIBits")
	pCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	pCreateBitmap       = gdi32.NewProc("CreateBitmap")
	pDwmSetWindowAttr   = dwmapi.NewProc("DwmSetWindowAttribute")
	pGetModuleHandle    = kern32.NewProc("GetModuleHandleW")
)

const (
	wmDestroy    = 0x0002
	wmPaint      = 0x000F
	wmEraseBkgnd = 0x0014
	wmSetIcon    = 0x0080
	wmTimer      = 0x0113
	wmDpiChanged = 0x02E0
	style        = 0x00C00000 | 0x00080000 | 0x00020000 // заголовок, системное меню, свернуть
)

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type msgT struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	ptX     int32
	ptY     int32
	private uint32
}

type rectT struct{ left, top, right, bottom int32 }

type paintStruct struct {
	hdc         uintptr
	fErase      int32
	rcPaint     rectT
	fRestore    int32
	fIncUpdate  int32
	rgbReserved [32]byte
}

type bitmapInfoHeader struct {
	biSize          uint32
	biWidth         int32
	biHeight        int32
	biPlanes        uint16
	biBitCount      uint16
	biCompression   uint32
	biSizeImage     uint32
	biXPelsPerMeter int32
	biYPelsPerMeter int32
	biClrUsed       uint32
	biClrImportant  uint32
}

type iconInfo struct {
	fIcon    int32
	xHotspot uint32
	yHotspot uint32
	hbmMask  uintptr
	hbmColor uintptr
}

var (
	core     *Core
	hwndMain uintptr
	pixBuf   []byte
	lastVer  = -1
	lastSec  int64
)

func bgra(img *image.RGBA) []byte {
	n := len(img.Pix)
	if cap(pixBuf) < n {
		pixBuf = make([]byte, n)
	}
	b := pixBuf[:n]
	for i := 0; i < n; i += 4 {
		b[i], b[i+1], b[i+2], b[i+3] = img.Pix[i+2], img.Pix[i+1], img.Pix[i], 255
	}
	return b
}

func paint(hwnd uintptr) {
	var ps paintStruct
	hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	img := renderUI(core)
	w, h := img.Rect.Dx(), img.Rect.Dy()
	bmi := bitmapInfoHeader{biSize: 40, biWidth: int32(w), biHeight: -int32(h), biPlanes: 1, biBitCount: 32}
	px := bgra(img)
	pStretchDIBits.Call(hdc, 0, 0, uintptr(w), uintptr(h), 0, 0, uintptr(w), uintptr(h),
		uintptr(unsafe.Pointer(&px[0])), uintptr(unsafe.Pointer(&bmi)), 0, 0x00CC0020)
	pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
}

func wndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmPaint:
		paint(hwnd)
		return 0
	case wmEraseBkgnd:
		return 1 // фон рисуем сами — без мерцания
	case wmTimer:
		ver, e, console, _, _, _ := core.snapshot()
		trayUpdate(e, console)
		if !windowVisible() {
			return 0
		}
		sec := time.Now().Unix()
		if ver != lastVer || (console != "" && sec != lastSec) {
			lastVer, lastSec = ver, sec
			pInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	case wmClose: // крестик — спрятать в трей, а не выходить
		pShowWindow.Call(hwnd, 0)
		return 0
	case wmSysCommand:
		if wParam&0xFFF0 == 0xF020 { // «свернуть» — тоже в трей
			pShowWindow.Call(hwnd, 0)
			return 0
		}
	case wmTray:
		switch lParam & 0xFFFF {
		case 0x0202: // левый щелчок — показать/спрятать окно
			if windowVisible() {
				pShowWindow.Call(hwnd, 0)
			} else {
				showWindow()
			}
		case 0x0205: // правый щелчок — меню
			trayMenu(hwnd)
		}
		return 0
	case wmShowMe: // запустили второй раз — показать первое окно
		showWindow()
		return 0
	case wmDpiChanged:
		setScale(int(wParam & 0xFFFF))
		r := (*rectT)(unsafe.Pointer(lParam))
		w, h := clientToWindow(winSize())
		pSetWindowPos.Call(hwnd, 0, uintptr(r.left), uintptr(r.top), uintptr(w), uintptr(h), 0x0004|0x0010)
		pInvalidateRect.Call(hwnd, 0, 0)
		return 0
	case wmDestroy:
		trayRemove()
		pPostQuitMessage.Call(0)
		return 0
	}
	if msg == wmTaskbarCreated && msg != 0 { // Проводник перезапустился — вернуть значок
		trayAdded = false
		trayAdd()
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, msg, wParam, lParam)
	return r
}

func clientToWindow(w, h int) (int, int) {
	r := rectT{0, 0, int32(w), int32(h)}
	pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&r)), style, 0, 0)
	return int(r.right - r.left), int(r.bottom - r.top)
}

// значок окна: скруглённый квадрат цвета акцента с кружками-кнопками
func makeIcon(size int) uintptr { return makeIconC(size, cOn) }

func makeIconC(size int, fg color.RGBA) uintptr {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	roundRect(img, img.Rect, size/4, fg)
	ink := color.RGBA{11, 12, 15, 255}
	s := float64(size)
	roundRect(img, image.Rect(int(s*0.16), int(s*0.34), int(s*0.84), int(s*0.68)), int(s*0.17), ink)
	circle(img, int(s*0.33), int(s*0.51), int(s*0.07), fg)
	circle(img, int(s*0.64), int(s*0.47), int(s*0.05), fg)
	circle(img, int(s*0.72), int(s*0.56), int(s*0.05), fg)
	// углы прозрачные
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			i := img.PixOffset(x, y)
			if img.Pix[i+3] == 0 {
				img.Pix[i], img.Pix[i+1], img.Pix[i+2] = 0, 0, 0
			}
		}
	}
	bmi := bitmapInfoHeader{biSize: 40, biWidth: int32(size), biHeight: -int32(size), biPlanes: 1, biBitCount: 32}
	var bits unsafe.Pointer
	hbm, _, _ := pCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&bmi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hbm == 0 || bits == nil {
		return 0
	}
	dst := unsafe.Slice((*byte)(bits), size*size*4)
	for i := 0; i < len(dst); i += 4 {
		dst[i], dst[i+1], dst[i+2], dst[i+3] = img.Pix[i+2], img.Pix[i+1], img.Pix[i], img.Pix[i+3]
	}
	mask, _, _ := pCreateBitmap.Call(uintptr(size), uintptr(size), 1, 1, 0)
	ii := iconInfo{fIcon: 1, hbmMask: mask, hbmColor: hbm}
	h, _, _ := pCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	return h
}

func main() {
	runtime.LockOSThread()
	defer crashLog()
	// чёткая картинка на экранах с масштабом 125–200 %
	if pSetDpiAwarenessCtx.Find() == nil {
		pSetDpiAwarenessCtx.Call(^uintptr(3)) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = -4
	} else if pSetProcessDPIAware.Find() == nil {
		pSetProcessDPIAware.Call()
	}
	dpi := 96
	if pGetDpiForSystem.Find() == nil {
		if d, _, _ := pGetDpiForSystem.Call(); d > 0 {
			dpi = int(d)
		}
	}
	setScale(dpi)
	if !singleInstance() {
		return
	}
	loadFonts()

	core = &Core{}
	go core.run()

	inst, _, _ := pGetModuleHandle.Call(0)
	cls, _ := syscall.UTF16PtrFromString("BrickPadWindow")
	title, _ := syscall.UTF16PtrFromString("BrickPad")
	cursor, _, _ := pLoadCursor.Call(0, 32512) // IDC_ARROW
	iconBig, iconSmall := makeIcon(32), makeIcon(16)
	wc := wndClassEx{
		lpfnWndProc: syscall.NewCallback(wndProc), hInstance: inst, hCursor: cursor,
		lpszClassName: cls, hIcon: iconBig, hIconSm: iconSmall,
	}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))

	w, h := clientToWindow(winSize())
	sw, _, _ := pGetSystemMetrics.Call(0)
	sh, _, _ := pGetSystemMetrics.Call(1)
	x, y := (int(sw)-w)/2, (int(sh)-h)/2
	hwnd, _, _ := pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(title)), style,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, inst, 0)
	if hwnd == 0 {
		logf("не удалось создать окно")
		msgBox("Не удалось запустить BrickPad. Попробуйте BrickPad-консоль.exe.")
		return
	}
	hwndMain = hwnd
	// тёмный заголовок окна (Windows 10/11) и его цвет под фон (Windows 11)
	if pDwmSetWindowAttr.Find() == nil {
		dark := int32(1)
		pDwmSetWindowAttr.Call(hwnd, 20, uintptr(unsafe.Pointer(&dark)), 4)
		caption := uint32(cBg.B)<<16 | uint32(cBg.G)<<8 | uint32(cBg.R)
		pDwmSetWindowAttr.Call(hwnd, 35, uintptr(unsafe.Pointer(&caption)), 4)
	}
	pSendMessage.Call(hwnd, wmSetIcon, 1, iconBig)
	pSendMessage.Call(hwnd, wmSetIcon, 0, iconSmall)
	trayAdd() // окно не показываем — программа сразу живёт в трее
	firstRunHint()
	pSetTimer.Call(hwnd, 1, 33, 0)

	var m msgT
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	if core.pad != nil { // окно закрыли — убрать геймпад из системы
		core.pad.update(proto.State{})
		core.pad.unplug()
	}
}

var pMessageBox = user32.NewProc("MessageBoxW")

func msgBox(text string) {
	t, _ := syscall.UTF16PtrFromString(text)
	c, _ := syscall.UTF16PtrFromString("BrickPad")
	pMessageBox.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), 0x10)
}
