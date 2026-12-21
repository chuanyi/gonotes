package nativeui

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
)

func TestSavePreservesExternalVersionAndDraft(t *testing.T) {
	_, path := e2eWorkspace(t)
	a := New()
	a.requestOpen(path)
	a.editDoc("# Local draft\n")
	external := "# External version\n"
	if err := os.WriteFile(path, []byte(external), 0o600); err != nil {
		t.Fatal(err)
	}
	a.save()
	version, err := readVersion(path)
	if err != nil || version != versionOf(external) || !a.dirty || a.source != "# Local draft\n" {
		t.Fatalf("external content or draft lost: %v, dirty=%v, source=%q", err, a.dirty, a.source)
	}
	if err := a.noteSnapshot().saveTo(path); !errors.Is(err, errFileChanged) {
		t.Fatalf("Save As over original returned %v", err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	a.save()
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) || !a.dirty {
		t.Fatalf("externally removed file: stat=%v, dirty=%v", err, a.dirty)
	}
}

func TestDiscardOnlyAppliesWhenReplacementOpens(t *testing.T) {
	for _, binary := range []bool{false, true} {
		name := "target removed after confirmation"
		if binary {
			name = "non-text target"
		}
		t.Run(name, func(t *testing.T) {
			dir, path := e2eWorkspace(t)
			target := filepath.Join(dir, "target.md")
			if err := os.WriteFile(target, []byte{0, 1, 2}, 0o600); err != nil {
				t.Fatal(err)
			}
			a := New()
			a.requestOpen(path)
			a.editDoc("# unsaved\n")
			oldMessage := messageDialog
			t.Cleanup(func() { messageDialog = oldMessage })
			messageDialog = func(mygo.MessageOptions) (mygo.MessageResult, error) {
				if !binary {
					if err := os.Remove(target); err != nil {
						t.Fatal(err)
					}
				}
				return mygo.MessageResult{Button: 1}, nil
			}
			var opened bool
			afterOpen := func() { opened = a.path == target && !a.dirty }
			a.startBusy()
			a.openAfterConfirmation(target, afterOpen, nil)
			reported := len(a.pendingToasts) == 1
			if a.path != path || a.source != "# unsaved\n" || !a.dirty || a.busy || !reported || opened {
				t.Fatalf("failed switch lost state: path=%s source=%q dirty=%v busy=%v reported=%v", a.path, a.source, a.dirty, a.busy, reported)
			}
			if err := os.WriteFile(target, []byte("# replacement\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			messageDialog = func(mygo.MessageOptions) (mygo.MessageResult, error) {
				return mygo.MessageResult{Button: 1}, nil
			}
			a.startBusy()
			a.openAfterConfirmation(target, afterOpen, nil)
			if a.path != target || a.source != "# replacement\n" || a.dirty || a.busy || !opened {
				t.Fatalf("valid switch did not commit: path=%s source=%q dirty=%v", a.path, a.source, a.dirty)
			}
		})
	}
}

func TestSaveAsKeepsLaterEditsDirty(t *testing.T) {
	a := New()
	a.editDoc("# first\n")
	path := filepath.Join(t.TempDir(), "draft.md")
	old := saveDialog
	t.Cleanup(func() { saveDialog = old })
	saveDialog = func(mygo.SaveDialogOptions) (string, error) {
		a.onMain(func() { a.editDoc("# newer\n") })
		return path, nil
	}
	a.saveAs()
	for deadline := time.Now().Add(3 * time.Second); ; {
		var busy bool
		a.onMain(func() { busy = a.busy })
		if !busy {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("save did not complete")
		}
		time.Sleep(time.Millisecond)
	}
	if got, err := readVersion(path); err != nil || got != versionOf("# first\n") || a.path != path || a.source != "# newer\n" || !a.dirty {
		t.Fatalf("bad save completion: err=%v path=%s source=%q dirty=%v", err, a.path, a.source, a.dirty)
	}
	a.save()
	if got, err := readVersion(path); err != nil || got != versionOf("# newer\n") || a.dirty {
		t.Fatalf("newer edit did not save: err=%v dirty=%v", err, a.dirty)
	}
}

func TestNewNotePublishLeavesExistingDestinationIntact(t *testing.T) {
	dir := t.TempDir()
	from, to := filepath.Join(dir, "complete.tmp"), filepath.Join(dir, "new.md")
	for _, path := range []string{from, to} {
		if err := os.WriteFile(path, []byte(filepath.Base(path)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := publishNewNote(from, to); !errors.Is(err, os.ErrExist) {
		t.Fatalf("publish returned %v", err)
	}
	if version, err := readVersion(to); err != nil || version != versionOf("new.md") {
		t.Fatalf("destination overwritten: %v", err)
	}
}

func TestNewEditsInvalidateDiscardPermission(t *testing.T) {
	dir, path := e2eWorkspace(t)
	target := filepath.Join(dir, "target.md")
	if err := os.WriteFile(target, []byte("# replacement\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	a := New()
	a.requestOpen(path)
	a.editDoc("# to discard\n")
	old := messageDialog
	t.Cleanup(func() { messageDialog = old })
	messageDialog = func(mygo.MessageOptions) (mygo.MessageResult, error) {
		a.onMain(func() { a.editDoc("# newer edit\n") })
		return mygo.MessageResult{Button: 1}, nil
	}
	a.startBusy()
	a.openAfterConfirmation(target, nil, nil)
	if a.path != path || a.source != "# newer edit\n" || !a.dirty {
		t.Fatalf("stale permission replaced draft: path=%s source=%q dirty=%v", a.path, a.source, a.dirty)
	}
}
