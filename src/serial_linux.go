// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Required Notice: Copyright 2026 @Daniel_F.
// GS860x Adaption Tool - https://github.com/DanielF1978/GS860x-Adaption-Tool

//go:build linux

package main

import (
	"os"
	"strings"
	"syscall"
	"unsafe"
)

type linPort struct{ fd int }

func listPorts() []string {
	var out []string
	ents, _ := os.ReadDir("/dev")
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), "ttyUSB") || strings.HasPrefix(e.Name(), "ttyACM") {
			out = append(out, "/dev/"+e.Name())
		}
	}
	return out
}

func openPort(name string, baud int) (port, error) {
	fd, err := syscall.Open(name, syscall.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		return nil, err
	}
	var t syscall.Termios
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), syscall.TCGETS, uintptr(unsafe.Pointer(&t))); e != 0 {
		syscall.Close(fd)
		return nil, e
	}
	t.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP | syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON | syscall.INPCK
	t.Oflag &^= syscall.OPOST
	t.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	t.Cflag &^= syscall.CSIZE | syscall.PARODD | syscall.CSTOPB | 0x100f
	t.Cflag |= syscall.CS8 | syscall.PARENB | syscall.CLOCAL | syscall.CREAD | syscall.B9600
	t.Cc[syscall.VMIN] = 0
	t.Cc[syscall.VTIME] = 1
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), syscall.TCSETS, uintptr(unsafe.Pointer(&t))); e != 0 {
		syscall.Close(fd)
		return nil, e
	}
	return &linPort{fd}, nil
}

func (l *linPort) Read(b []byte) (int, error)  { n, err := syscall.Read(l.fd, b); if n < 0 { n = 0 }; return n, err }
func (l *linPort) Write(b []byte) (int, error) { return syscall.Write(l.fd, b) }
func (l *linPort) Purge() {
	var q int = 0 // TCIFLUSH
	syscall.Syscall(syscall.SYS_IOCTL, uintptr(l.fd), 0x540B, uintptr(q))
}
func (l *linPort) Close() { syscall.Close(l.fd) }

func isGerman() bool { return strings.HasPrefix(os.Getenv("LANG"), "de") }
