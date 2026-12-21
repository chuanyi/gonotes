package clipapp

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go-notes-app/internal/platform"
	"go-notes-app/locales"
)

func desktopConfig() (string, error) {
	path, err := platform.RegisteredConfig()
	if path == "" {
		path = defaultConfig()
	}
	return path, err
}

type protocolStatus func() string

func (status protocolStatus) Error() string { return status() }

// DesktopDirectory resolves the directory used by the registered protocol
// and reports any problem with the registration separately.
func DesktopDirectory() (string, error, error) {
	path, protocolErr := desktopConfig()
	dir, err := clippingDirectory(path)
	var status error
	if protocolErr != nil {
		status = protocolErr
	} else if command, queryErr := platform.Registration(); queryErr != nil {
		status = queryErr
	} else if command == "" {
		status = protocolStatus(locales.ProtocolNotRegistered)
	} else if executable, executableErr := os.Executable(); executableErr == nil &&
		!strings.HasPrefix(strings.ToLower(command), strings.ToLower(`"`+executable+`" `)) {
		status = protocolStatus(locales.ProtocolOtherApp)
	}
	return dir, status, err
}

func clippingDirectory(path string) (string, error) {
	cfg, err := readConfig(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if cfg.Directory != "" {
		return cfg.Directory, nil
	}
	return platform.GoNotesDocumentsPath("Clippings")
}

func ensureDirectory(path string) (string, error) {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return path, fmt.Errorf("%s: %w", locales.PrepareClipFolderFailed(path), err)
	}
	return path, nil
}

func PrepareDesktopDirectory() (string, error) {
	path, _ := desktopConfig()
	dir, err := clippingDirectory(path)
	if err != nil {
		return "", err
	}
	return ensureDirectory(dir)
}

func SetDesktopDirectory(dir string) error {
	path, _ := desktopConfig()
	effective := dir
	var err error
	if dir == "" {
		effective, err = platform.GoNotesDocumentsPath("Clippings")
	} else {
		dir, err = filepath.Abs(dir)
		effective = dir
	}
	if err != nil {
		return err
	}
	if _, err := ensureDirectory(effective); err != nil {
		return err
	}
	return writeJSON(path, config{Directory: dir})
}

// RegisterDesktopProtocol initializes a missing association on startup and
// allows the user to re-enable it explicitly from Settings.
func RegisterDesktopProtocol(explicit bool) error {
	command, err := platform.Registration()
	if err != nil || (!explicit && command != "") {
		return err
	}
	if !explicit {
		if _, err := os.Stat(protocolDisabledPath()); err == nil {
			return nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	path, err := desktopConfig()
	if err != nil {
		return err
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return err
	}
	return registerProtocol(executable, path)
}

func protocolDisabledPath() string { return defaultConfig() + ".protocol-disabled" }

func registerProtocol(executable, path string) error {
	if err := platform.Register(executable, path, executable); err != nil {
		return err
	}
	if err := os.Remove(protocolDisabledPath()); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
