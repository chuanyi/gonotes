package nativeui

import "golang.org/x/sys/windows"

var stickyUser32 = windows.NewLazySystemDLL("user32.dll")
var stickyGetForeground = stickyUser32.NewProc("GetForegroundWindow")
var stickySetForeground = stickyUser32.NewProc("SetForegroundWindow")

func stickyForeground() uintptr {
	window, _, _ := stickyGetForeground.Call()
	return window
}

func restoreStickyForeground(window uintptr) {
	if window != 0 {
		stickySetForeground.Call(window)
	}
}
