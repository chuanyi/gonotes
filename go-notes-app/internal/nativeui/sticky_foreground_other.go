//go:build !windows

package nativeui

func stickyForeground() uintptr       { return 0 }
func restoreStickyForeground(uintptr) {}
