//go:build windows && (amd64 || arm64)

package winstartup

import (
	"syscall"
	"testing"
	"unsafe"
)

type threadNameExceptionRecord struct {
	Code, Flags     uint32
	Record, Address uintptr
	Count           uint32
	Information     [15]uintptr
}

type threadNameExceptionPointers struct {
	Record  *threadNameExceptionRecord
	Context uintptr
}

func callThreadNameHandler(r *threadNameExceptionRecord) uintptr {
	p := threadNameExceptionPointers{Record: r}
	result, _, _ := syscall.SyscallN(threadNameCallback, uintptr(unsafe.Pointer(&p)))
	return result
}

func TestThreadNameNotification(t *testing.T) {
	if offset := unsafe.Offsetof(threadNameExceptionRecord{}.Information); offset != 32 {
		t.Fatalf("EXCEPTION_RECORD information offset = %d, want 32", offset)
	}
	if err := Prepare(); err != nil {
		t.Fatal(err)
	}
	name := append([]byte("gonotes-test"), 0)
	info := [3]uintptr{0x1000, uintptr(unsafe.Pointer(&name[0])), 0xffffffff}
	// Exercise real Windows exception dispatch; returning from this call means
	// the notification survived Go's normally fatal last continue handler.
	syscall.NewLazyDLL("kernel32.dll").NewProc("RaiseException").Call(threadNameException, 0, 3, uintptr(unsafe.Pointer(&info[0])))
}

func TestContinuableThreadNameFlags(t *testing.T) {
	for _, flags := range []uint32{0, 0x80} {
		r := threadNameExceptionRecord{Code: threadNameException, Flags: flags}
		if got := callThreadNameHandler(&r); got != ^uintptr(0) {
			t.Fatalf("continuable notification flags %#x: got %#x", flags, got)
		}
	}
}

func TestThreadNameHandlerPreservesFaults(t *testing.T) {
	for _, code := range []uint32{0xc0000005, 0xc000001d, 0xe06d7363} {
		r := threadNameExceptionRecord{Code: code, Count: 3}
		r.Information[0] = 0x1000
		if got := callThreadNameHandler(&r); got != 0 {
			t.Fatalf("exception %#x was swallowed", code)
		}
	}
	r := threadNameExceptionRecord{Code: threadNameException, Flags: 1, Count: 3}
	r.Information[0] = 0x1000
	if got := callThreadNameHandler(&r); got != 0 {
		t.Fatal("noncontinuable exception was swallowed")
	}
}
