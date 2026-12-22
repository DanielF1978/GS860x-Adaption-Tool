// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Required Notice: Copyright 2026 @Daniel_F.
// GS860x Adaption Tool - https://github.com/DanielF1978/GS860x-Adaption-Tool

//go:build windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	k32            = syscall.NewLazyDLL("kernel32.dll")
	pGetCommState  = k32.NewProc("GetCommState")
	pSetCommState  = k32.NewProc("SetCommState")
	pSetCommTO     = k32.NewProc("SetCommTimeouts")
	pPurgeComm     = k32.NewProc("PurgeComm")
	pGetUILang     = k32.NewProc("GetUserDefaultUILanguage")
	pSetupComm     = k32.NewProc("SetupComm")
)

type dcb struct {
	DCBlength  uint32
	BaudRate   uint32
	Flags      uint32
	WReserved  uint16
	XonLim     uint16
	XoffLim    uint16
	ByteSize   byte
	Parity     byte
	StopBits   byte
	XonChar    int8
	XoffChar   int8
	ErrorChar  int8
	EofChar    int8
	EvtChar    int8
	WReserved1 uint16
}

type commTimeouts struct {
	ReadIntervalTimeout         uint32
	ReadTotalTimeoutMultiplier  uint32
	ReadTotalTimeoutConstant    uint32
	WriteTotalTimeoutMultiplier uint32
	WriteTotalTimeoutConstant   uint32
}

type winPort struct{ h syscall.Handle }

func listPorts() []string {
	var out []string
	for i := 1; i <= 64; i++ {
		name := fmt.Sprintf("COM%d", i)
		p, err := syscall.UTF16PtrFromString(`\\.\` + name)
		if err != nil {
			continue
		}
		h, err := syscall.CreateFile(p, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_EXISTING, 0, 0)
		if err == nil {
			syscall.CloseHandle(h)
			out = append(out, name)
		} else if err == syscall.ERROR_ACCESS_DENIED {
			out = append(out, name+" (belegt/in use)")
		}
	}
	return out
}

func openPort(name string, baud int) (port, error) {
	p, err := syscall.UTF16PtrFromString(`\\.\` + name)
	if err != nil {
		return nil, err
	}
	h, err := syscall.CreateFile(p, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		return nil, err
	}
	pSetupComm.Call(uintptr(h), 4096, 4096)
	var d dcb
	d.DCBlength = uint32(unsafe.Sizeof(d))
	if r, _, e := pGetCommState.Call(uintptr(h), uintptr(unsafe.Pointer(&d))); r == 0 {
		syscall.CloseHandle(h)
		return nil, fmt.Errorf("GetCommState: %v", e)
	}
	d.BaudRate = uint32(baud)
	d.ByteSize = 8
	d.Parity = 2   // EVENPARITY
	d.StopBits = 0 // ONESTOPBIT
	// fBinary(bit0) | fParity(bit1) | fDtrControl=ENABLE(bits4-5 =1) | fRtsControl=ENABLE(bits12-13 =1); kein Handshake
	d.Flags = 1 | 2 | (1 << 4) | (1 << 12)
	if r, _, e := pSetCommState.Call(uintptr(h), uintptr(unsafe.Pointer(&d))); r == 0 {
		syscall.CloseHandle(h)
		return nil, fmt.Errorf("SetCommState: %v", e)
	}
	to := commTimeouts{ReadTotalTimeoutConstant: 100, WriteTotalTimeoutConstant: 500}
	if r, _, e := pSetCommTO.Call(uintptr(h), uintptr(unsafe.Pointer(&to))); r == 0 {
		syscall.CloseHandle(h)
		return nil, fmt.Errorf("SetCommTimeouts: %v", e)
	}
	return &winPort{h}, nil
}

func (w *winPort) Read(b []byte) (int, error) {
	var n uint32
	err := syscall.ReadFile(w.h, b, &n, nil)
	return int(n), err
}
func (w *winPort) Write(b []byte) (int, error) {
	var n uint32
	err := syscall.WriteFile(w.h, b, &n, nil)
	return int(n), err
}
func (w *winPort) Purge() { pPurgeComm.Call(uintptr(w.h), 0x0F) }
func (w *winPort) Close() { syscall.CloseHandle(w.h) }

func isGerman() bool {
	r, _, _ := pGetUILang.Call()
	return r&0x3FF == 0x07
}
