package platform

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

var user32 = syscall.NewLazyDLL("user32.dll")
var kernel32 = syscall.NewLazyDLL("kernel32.dll")
var openClipboard = user32.NewProc("OpenClipboard")
var closeClipboard = user32.NewProc("CloseClipboard")
var getClipboardData = user32.NewProc("GetClipboardData")
var globalLock = kernel32.NewProc("GlobalLock")
var globalUnlock = kernel32.NewProc("GlobalUnlock")
var globalSize = kernel32.NewProc("GlobalSize")
var copyMemory = kernel32.NewProc("RtlMoveMemory")
var createMutex = kernel32.NewProc("CreateMutexW")
var releaseMutex = kernel32.NewProc("ReleaseMutex")

func ClipboardText(maxBytes int) (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	opened := false
	for attempt := 0; attempt < 10; attempt++ {
		if r, _, _ := openClipboard.Call(0); r != 0 {
			opened = true
			break
		}
		// Short bounded retries only for clipboard contention, never monitoring.
		if attempt < 9 {
			time.Sleep(20 * time.Millisecond)
		}
	}
	if !opened {
		return "", errors.New("剪贴板被占用，请重新发送")
	}
	defer closeClipboard.Call()
	h, _, _ := getClipboardData.Call(13) // CF_UNICODETEXT
	if h == 0 {
		return "", errors.New("剪贴板没有 Unicode 文本")
	}
	size, _, _ := globalSize.Call(h)
	if size < 2 || size > uintptr((maxBytes+1)*2) || size%2 != 0 {
		return "", errors.New("剪贴板内容大小无效或超过限制")
	}
	pointer, _, _ := globalLock.Call(h)
	if pointer == 0 {
		return "", errors.New("无法读取剪贴板")
	}
	defer globalUnlock.Call(h)
	// Copy bounded native memory into Go-owned storage; do not turn a foreign
	// uintptr into a Go pointer that the runtime cannot track.
	units := make([]uint16, int(size/2))
	copyMemory.Call(uintptr(unsafe.Pointer(&units[0])), pointer, size)
	for i, unit := range units {
		if unit == 0 {
			text := string(utf16.Decode(units[:i]))
			if len(text) > maxBytes {
				return "", errors.New("剪藏内容超过 8 MiB")
			}
			return text, nil
		}
	}
	return "", errors.New("剪贴板文本缺少结束符")
}

func LockDirectory(directory string) (func(), error) {
	runtime.LockOSThread()
	hash := sha256.Sum256([]byte(strings.ToLower(directory)))
	name, _ := syscall.UTF16PtrFromString(fmt.Sprintf(`Local\GoNotes-Clip-%x`, hash))
	h, _, err := createMutex.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		runtime.UnlockOSThread()
		return nil, fmt.Errorf("创建保存锁失败: %w", err)
	}
	event, err := syscall.WaitForSingleObject(syscall.Handle(h), syscall.INFINITE)
	if err != nil || (event != syscall.WAIT_OBJECT_0 && event != 0x80) {
		syscall.CloseHandle(syscall.Handle(h))
		runtime.UnlockOSThread()
		return nil, errors.New("无法获取保存锁")
	}
	return func() { releaseMutex.Call(h); syscall.CloseHandle(syscall.Handle(h)); runtime.UnlockOSThread() }, nil
}
