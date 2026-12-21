//go:build windows

package desktop

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

type lastInputInfo struct {
	cbSize uint32
	dwTime uint32
}

var (
	winUser32            = windows.NewLazySystemDLL("user32.dll")
	procGetLastInputInfo = winUser32.NewProc("GetLastInputInfo")
	winKernel32          = windows.NewLazySystemDLL("kernel32.dll")
	procGetTickCount     = winKernel32.NewProc("GetTickCount")
)

func realLastInputTick() (uint32, error) {
	info := lastInputInfo{cbSize: uint32(unsafe.Sizeof(lastInputInfo{}))}
	r1, _, err := procGetLastInputInfo.Call(uintptr(unsafe.Pointer(&info)))
	if r1 == 0 {
		if errno, ok := err.(syscall.Errno); ok && errno != 0 {
			return 0, errno
		}
		return 0, syscall.EINVAL
	}
	return info.dwTime, nil
}

func realTickCount() uint32 {
	r1, _, _ := procGetTickCount.Call()
	return uint32(r1)
}

type windowsIdleSource struct {
	lastInputTick func() (uint32, error)
	tickCount     func() uint32
}

func (s windowsIdleSource) IdleMilliseconds() (uint64, error) {
	lastInput, err := s.lastInputTick()
	if err != nil {
		return 0, err
	}
	// DSK-R15
	return windowsIdleMilliseconds(lastInput, s.tickCount()), nil
}

func NewPlatformIdleSource() (IdleSource, error) {
	// DSK-R15
	return windowsIdleSource{lastInputTick: realLastInputTick, tickCount: realTickCount}, nil
}
