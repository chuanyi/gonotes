//go:build !windows

package nativeui

import "os"

func publishNewNote(from, to string) error { return os.Link(from, to) }

func renameTreeEntry(from, to string) error { return os.Rename(from, to) }
