//go:build windows && !console

package main

import "unsafe"

// NOTIFYICONDATAW на x64 — 976 байт; ошибка компиляции, если не совпадает
var _ [976 - unsafe.Sizeof(notifyIconData{})]byte
var _ [unsafe.Sizeof(notifyIconData{}) - 976]byte
