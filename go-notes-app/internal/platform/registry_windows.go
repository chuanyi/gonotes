package platform

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

const protocolKey = `Software\Classes\go-notes`
const ownerMarker = "go-notes-app/v1"

var advapi32 = syscall.NewLazyDLL("advapi32.dll")
var regCreate = advapi32.NewProc("RegCreateKeyExW")
var regSet = advapi32.NewProc("RegSetValueExW")
var regDeleteTree = advapi32.NewProc("RegDeleteTreeW")

func readValue(path, name string) (string, error) {
	keyName, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return "", err
	}
	var key syscall.Handle
	if err = syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, keyName, 0, syscall.KEY_READ, &key); err != nil {
		return "", err
	}
	defer syscall.RegCloseKey(key)
	valueName, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return "", err
	}
	var kind, size uint32
	if err = syscall.RegQueryValueEx(key, valueName, nil, &kind, nil, &size); err != nil {
		return "", err
	}
	if kind != syscall.REG_SZ || size > 32768 {
		return "", errors.New("协议注册值格式无效")
	}
	buf := make([]uint16, (size+1)/2)
	if len(buf) == 0 {
		return "", nil
	}
	if err = syscall.RegQueryValueEx(key, valueName, nil, &kind, (*byte)(unsafe.Pointer(&buf[0])), &size); err != nil {
		return "", err
	}
	return syscall.UTF16ToString(buf), nil
}

func setValue(path, name, value string) error {
	keyName, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	var key syscall.Handle
	r, _, _ := regCreate.Call(uintptr(syscall.HKEY_CURRENT_USER), uintptr(unsafe.Pointer(keyName)), 0, 0, 0, syscall.KEY_WRITE, 0, uintptr(unsafe.Pointer(&key)), 0)
	if r != 0 {
		return syscall.Errno(r)
	}
	defer syscall.RegCloseKey(key)
	valueName, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	data, err := syscall.UTF16FromString(value)
	if err != nil {
		return err
	}
	r, _, _ = regSet.Call(uintptr(key), uintptr(unsafe.Pointer(valueName)), 0, syscall.REG_SZ, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)*2))
	if r != 0 {
		return syscall.Errno(r)
	}
	return nil
}

func Registration() (string, error) {
	command, err := readValue(protocolKey+`\shell\open\command`, "")
	if errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) {
		return "", nil
	}
	return command, err
}

// RegisteredConfig returns the configuration referenced by our protocol handler.
func RegisteredConfig() (string, error) {
	command, err := Registration()
	if err != nil || command == "" {
		return "", err
	}
	owner, err := readValue(protocolKey, "GoNotesOwner")
	if err != nil || owner != ownerMarker {
		return "", errors.New("go-notes 协议已由其他程序注册")
	}
	_, args, ok := strings.Cut(command, `" --config "`)
	path, okPath := strings.CutSuffix(args, `" handle-uri "%1"`)
	if !ok || !okPath || !filepath.IsAbs(path) || strings.Contains(path, `"`) {
		return "", errors.New("GoNotes 协议注册中的配置路径无效")
	}
	return path, nil
}

func Register(executable, config, icon string) error {
	owner, err := readValue(protocolKey, "GoNotesOwner")
	if err == nil && owner != ownerMarker {
		return errors.New("go-notes 协议已被其他程序注册，未覆盖")
	}
	if err != nil && !errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) {
		return fmt.Errorf("检查协议归属失败: %w", err)
	}
	// If a key exists without our marker, do not take over another application's association.
	var key syscall.Handle
	keyName, _ := syscall.UTF16PtrFromString(protocolKey)
	if e := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, keyName, 0, syscall.KEY_READ, &key); e == nil {
		syscall.RegCloseKey(key)
		if err != nil {
			return errors.New("go-notes 协议已存在且不属于本程序，未覆盖")
		}
	} else if !errors.Is(e, syscall.ERROR_FILE_NOT_FOUND) {
		return e
	}
	command := fmt.Sprintf(`"%s" --config "%s" handle-uri "%%1"`, executable, config)
	for _, entry := range []struct{ path, name, value string }{
		{protocolKey, "", "URL:GoNotes Clipper"},
		{protocolKey, "URL Protocol", ""},
		{protocolKey, "GoNotesOwner", ownerMarker},
		{protocolKey + `\DefaultIcon`, "", fmt.Sprintf(`"%s",0`, icon)},
		{protocolKey + `\shell\open\command`, "", command},
	} {
		if err = setValue(entry.path, entry.name, entry.value); err != nil {
			return err
		}
	}
	return nil
}

func Unregister(executable string) error {
	owner, err := readValue(protocolKey, "GoNotesOwner")
	if errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) {
		return nil
	}
	if err != nil {
		return err
	}
	command, err := Registration()
	if err != nil {
		return err
	}
	if owner != ownerMarker || !strings.HasPrefix(strings.ToLower(command), strings.ToLower(`"`+executable+`" `)) {
		return errors.New("协议不属于当前程序，拒绝注销")
	}
	keyName, _ := syscall.UTF16PtrFromString(protocolKey)
	r, _, _ := regDeleteTree.Call(uintptr(syscall.HKEY_CURRENT_USER), uintptr(unsafe.Pointer(keyName)))
	if r != 0 && r != uintptr(syscall.ERROR_FILE_NOT_FOUND) {
		return syscall.Errno(r)
	}
	return nil
}
