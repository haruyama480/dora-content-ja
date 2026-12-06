//go:build unix

package main

import (
	"syscall"
	"unsafe"
)

func termColumns(fd int) int {
	var ws struct {
		Row    uint16
		Col    uint16
		Xpixel uint16
		Ypixel uint16
	}
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), syscall.TIOCGWINSZ, uintptr(unsafe.Pointer(&ws)))
	if errno != 0 || ws.Col < 1 {
		return 0
	}
	return int(ws.Col)
}
