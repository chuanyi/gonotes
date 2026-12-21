package nativeui

import (
	"bytes"
	"crypto/rand"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"go-notes-app/internal/mdedit"
	"go-notes-app/internal/whiteboard"
	"go-notes-app/locales"
)

const imageAssets = "assets"
const draftImageFolder = "gonotes-images"

func (a *App) saveImage(data []byte, ext string) (string, error) {
	if a.busy {
		return "", errors.New(locales.NoteBusy())
	}
	return saveImageIn(a.docDir(), data, ext)
}

func saveImageIn(dir string, data []byte, ext string) (string, error) {
	if ext == "" {
		ext = ".png"
	}
	if dir != "" {
		return writeImageAsset(dir, imageAssets, data, ext)
	}
	dir = os.TempDir()
	path, err := writeImageAsset(dir, draftImageFolder, data, ext)
	if err != nil {
		return "", err
	}
	return filepath.ToSlash(filepath.Join(dir, path)), nil
}

func writeImageAsset(dir, folder string, data []byte, ext string) (string, error) {
	if !strings.HasPrefix(ext, ".") || strings.ContainsAny(ext, "/\\:") {
		return "", errors.New(locales.InvalidImageExtension())
	}
	path := filepath.Join(folder, "image-"+strings.ToLower(rand.Text())+ext)
	_, err := publishImageAsset(dir, path, data)
	if err != nil {
		return "", err
	}
	return filepath.ToSlash(path), nil
}

func publishImageAsset(dir, path string, data []byte) (bool, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return false, err
	}
	defer root.Close()
	if err := root.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	file, err := root.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, os.ErrExist) {
		existing, readErr := root.ReadFile(path)
		if readErr != nil {
			return false, readErr
		}
		if !bytes.Equal(data, existing) {
			return false, errors.New(locales.ImageNameConflict(filepath.Base(path)))
		}
		return false, nil
	}
	if err != nil {
		return false, err
	}
	_, err = file.Write(data)
	if err = errors.Join(err, file.Close()); err != nil {
		_ = root.Remove(path)
		return false, err
	}
	return true, nil
}

// managedImage identifies an inline attachment created by GoNotes.
func managedImage(dest, note string) (dir, name string, ok bool) {
	if decoded, err := url.PathUnescape(dest); err == nil {
		dest = decoded
	}
	if note == "" {
		// Only direct children of the two known temporary folders are
		// managed. Older unsaved notes may still reference the former name.
		for _, folder := range []string{draftImageFolder, "muse-images"} {
			dir = filepath.Join(os.TempDir(), folder)
			rel, err := filepath.Rel(dir, filepath.FromSlash(dest))
			if err == nil && rel == filepath.Base(rel) {
				name = rel
				break
			}
		}
	} else {
		dest = filepath.Clean(filepath.FromSlash(dest))
		if filepath.Dir(dest) != imageAssets {
			return "", "", false
		}
		dir, name = filepath.Join(filepath.Dir(note), imageAssets), filepath.Base(dest)
	}
	return dir, name, strings.HasPrefix(name, "image-") && filepath.Ext(name) != ""
}

// saveWithImages copies managed images when a regular note moves to another
// directory. The original files remain available to the old note and Undo.
func (s noteSnapshot) saveWithImages(path string) (noteSnapshot, map[string]string, error) {
	if whiteboard.IsPath(s.path) && whiteboard.IsPath(path) &&
		!sameSavePath(filepath.Dir(path), filepath.Dir(s.path)) {
		if err := copyWhiteboardImages(s.path, path, s.source); err != nil {
			return s, nil, err
		}
		return s, nil, s.saveTo(path)
	}
	if !isEditableFile(path) || codeLanguage(path) != "" || codeLanguage(s.path) != "" ||
		hasVisualEditor(path) || hasVisualEditor(s.path) || s.path != "" && sameSavePath(filepath.Dir(path), filepath.Dir(s.path)) ||
		!strings.Contains(s.source, "![") {
		return s, nil, s.saveTo(path)
	}
	nextDir := filepath.Dir(path)
	moved := make(map[string]string)
	copied := make(map[string]string)
	var created []string
	copyImage := func(dest string) (string, error) {
		if next, ok := copied[dest]; ok {
			return next, nil
		}
		dir, name, ok := managedImage(dest, s.path)
		if !ok {
			return "", nil
		}
		root, err := os.OpenRoot(dir)
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		if err != nil {
			return "", err
		}
		defer root.Close()
		data, err := root.ReadFile(name)
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		if err != nil {
			return "", err
		}
		next := filepath.ToSlash(filepath.Join(imageAssets, name))
		isNew, err := publishImageAsset(nextDir, next, data)
		if err != nil {
			return "", err
		}
		if isNew {
			created = append(created, next)
		}
		// Saved documents already use this path. Keep its existing Markdown
		// spelling, so Undo still refers to the copied attachment.
		if s.path == "" {
			moved[dest] = next
		} else {
			next = ""
		}
		copied[dest] = next
		return next, nil
	}
	next, err := mdedit.RewriteImagePaths(s.source, copyImage)
	if err == nil {
		s.source = next
		err = s.saveTo(path)
	}
	if err != nil {
		if root, openErr := os.OpenRoot(nextDir); openErr == nil {
			defer root.Close()
			for _, dest := range created {
				_ = root.Remove(filepath.FromSlash(dest))
			}
		}
		return s, nil, err
	}
	return s, moved, nil
}

func (a *App) acceptSavedWithImages(saved noteSnapshot, path string, moved map[string]string) bool {
	if a.docID != saved.id || a.path != saved.path {
		return false
	}
	if len(moved) != 0 {
		wasCurrent := a.docRevision == saved.revision
		src, _ := mdedit.RewriteImagePaths(a.source, func(dest string) (string, error) { return moved[dest], nil })
		a.ed.ReplaceAll(src)
		if wasCurrent {
			saved.revision = a.docRevision
		}
	}
	return a.acceptSaved(saved, path)
}
