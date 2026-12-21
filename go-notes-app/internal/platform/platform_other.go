//go:build !windows

package platform

import (
	"errors"
	"sync"
)

var directoryLock sync.Mutex

func ClipboardText(int) (string, error) { return "", errors.New("剪贴板接收暂仅支持 Windows") }

// Only the Windows receiver is supported. This lock permits portable core tests.
func LockDirectory(string) (func(), error)  { directoryLock.Lock(); return directoryLock.Unlock, nil }
func Register(string, string, string) error { return errors.New("协议注册暂仅支持 Windows") }
func Unregister(string) error               { return errors.New("协议注销暂仅支持 Windows") }
func Registration() (string, error)         { return "", errors.New("协议查询暂仅支持 Windows") }
func RegisteredConfig() (string, error)     { return "", nil }
