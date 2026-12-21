package nativeui

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
)

type startupSession struct {
	FileNameHeading bool   `json:"fileNameHeading,omitempty"`
	Disabled        bool   `json:"disabled,omitempty"`
	Workspace       string `json:"workspace,omitempty"`
	File            string `json:"file,omitempty"`
}

func sessionPath() string {
	return filepath.Join(filepath.Dir(appearancePath()), "session.json")
}

func readSession() startupSession {
	var session startupSession
	if data, err := os.ReadFile(sessionPath()); err == nil {
		if json.Unmarshal(data, &session) != nil {
			return startupSession{}
		}
	}
	return session
}

func (a *App) saveSession() error {
	session := startupSession{FileNameHeading: a.fileNameHeading, Disabled: !a.restoreSession}
	if a.restoreSession {
		session.Workspace, session.File = a.root, a.path
	}
	path := sessionPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(session, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func (a *App) rememberSession() {
	if err := a.saveSession(); err != nil {
		log.Printf("GoNotes: save session: %v", err)
	}
}

func (a *App) restoreStartupSession() {
	session := readSession()
	if session.Disabled {
		return
	}
	if info, err := os.Stat(session.Workspace); err == nil && info.IsDir() {
		a.setWorkspace(session.Workspace)
	}
	if !isEditableFile(session.File) {
		return
	}
	if info, err := os.Stat(session.File); err != nil || !info.Mode().IsRegular() {
		return
	}
	a.openPathNow(session.File)
	if a.root != "" && a.path == session.File && withinTree(a.root, a.path) {
		for dir := filepath.Dir(a.path); dir != a.root && withinTree(a.root, dir); dir = filepath.Dir(dir) {
			a.expanded[dir] = true
		}
	}
}
