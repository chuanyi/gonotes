package nativeui

import "syscall"

func publishNewNote(from, to string) error { return syscall.Rename(from, to) }

func renameTreeEntry(from, to string) error { return syscall.Rename(from, to) }
