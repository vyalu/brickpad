package main

// Вывод прямо в видеопамять /dev/fb0: FBIOGET_VSCREENINFO, mmap, запись
// в первый буфер, FBIOPAN_DISPLAY с yoffset=0 — так же, как стоковый pic2fb.

import (
	"encoding/binary"
	"image"
	"log"
	"os"
	"syscall"
	"unsafe"
)

type fbDev struct {
	f                      *os.File
	mem                    []byte
	vinfo                  [160]byte
	w, h, stride           int
	rOff, gOff, bOff, aOff uint32
	aLen                   uint32
}

func ioctl(fd, req uintptr, arg unsafe.Pointer) error {
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(arg)); e != 0 {
		return e
	}
	return nil
}

func openFB() *fbDev {
	if os.Getenv("NOFB") != "" {
		return nil
	}
	f, err := os.OpenFile("/dev/fb0", os.O_RDWR, 0)
	if err != nil {
		log.Printf("fb: %v", err)
		return nil
	}
	d := &fbDev{f: f}
	if err := ioctl(f.Fd(), 0x4600, unsafe.Pointer(&d.vinfo[0])); err != nil {
		f.Close()
		return nil
	}
	le := binary.LittleEndian
	xres, yres, yvirt, bpp := le.Uint32(d.vinfo[0:]), le.Uint32(d.vinfo[4:]), le.Uint32(d.vinfo[12:]), le.Uint32(d.vinfo[24:])
	d.rOff, d.gOff, d.bOff = le.Uint32(d.vinfo[32:]), le.Uint32(d.vinfo[44:]), le.Uint32(d.vinfo[56:])
	d.aOff, d.aLen = le.Uint32(d.vinfo[68:]), le.Uint32(d.vinfo[72:])
	if bpp != 32 || xres == 0 || yres == 0 {
		log.Printf("fb: %dx%d %dbpp не поддерживается", xres, yres, bpp)
		f.Close()
		return nil
	}
	stride := int(xres) * 4
	var finfo [80]byte
	smem := 0
	if ioctl(f.Fd(), 0x4602, unsafe.Pointer(&finfo[0])) == nil {
		if ll := int(le.Uint32(finfo[48:])); ll >= stride {
			stride = ll
		}
		smem = int(le.Uint32(finfo[24:]))
	}
	size := stride * int(yres)
	if yvirt > yres && smem >= stride*int(yvirt) {
		size = stride * int(yvirt)
	}
	mem, err := syscall.Mmap(int(f.Fd()), 0, size, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		f.Close()
		return nil
	}
	d.mem, d.w, d.h, d.stride = mem, int(xres), int(yres), stride
	log.Printf("fb: %dx%d stride=%d r%d g%d b%d", d.w, d.h, d.stride, d.rOff, d.gOff, d.bOff)
	return d
}

func (d *fbDev) show(img *image.RGBA) {
	w, h := min(d.w, img.Rect.Dx()), min(d.h, img.Rect.Dy())
	alpha := uint32(0)
	if d.aLen > 0 {
		alpha = 0xFF << d.aOff
	}
	for y := 0; y < h; y++ {
		src := img.Pix[y*img.Stride:]
		dst := d.mem[y*d.stride:]
		for x := 0; x < w; x++ {
			i := x * 4
			v := uint32(src[i])<<d.rOff | uint32(src[i+1])<<d.gOff | uint32(src[i+2])<<d.bOff | alpha
			binary.LittleEndian.PutUint32(dst[i:], v)
		}
	}
	binary.LittleEndian.PutUint32(d.vinfo[16:], 0)
	binary.LittleEndian.PutUint32(d.vinfo[20:], 0)
	ioctl(d.f.Fd(), 0x4606, unsafe.Pointer(&d.vinfo[0]))
}
