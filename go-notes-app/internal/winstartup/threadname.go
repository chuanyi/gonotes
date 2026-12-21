//go:build windows && (amd64 || arm64)

package winstartup

import (
	"fmt"
	"sync"
	"syscall"
)

const threadNameException = 0x406d1388

// Some native components raise the legacy Visual Studio thread-name
// notification during COM initialization. Go's last continue handler treats
// an otherwise unhandled notification as fatal. Handle only this continuable
// notification, before Go's handler; real faults still follow normal handling.
var (
	threadNameOnce     sync.Once
	threadNameErr      error
	threadNameCallback = threadNameHandlerAddress()
)

// The callback uses the native Windows ABI without entering Go: notifications
// can also arrive during runtime shutdown, when Go callbacks are no longer safe.
func threadNameHandlerAddress() uintptr

// Prepare handles legacy Windows thread-name notifications before COM starts.
func Prepare() error {
	threadNameOnce.Do(func() {
		// Windows also visits continue handlers after a vectored exception
		// handler resumes execution. Both must precede Go's fatal fallback.
		kernel32 := syscall.NewLazyDLL("kernel32.dll")
		for _, name := range []string{"AddVectoredExceptionHandler", "AddVectoredContinueHandler"} {
			h, _, err := kernel32.NewProc(name).Call(1, threadNameCallback)
			if h == 0 {
				threadNameErr = fmt.Errorf("GoNotes: %s for thread-name notifications: %w", name, err)
				return
			}
		}
	})
	return threadNameErr
}
