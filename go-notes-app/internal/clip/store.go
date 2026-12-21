package clip

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"go-notes-app/internal/platform"
)

type Receipt struct {
	Name   string `json:"name"`
	SHA256 string `json:"sha256"`
	Saved  bool   `json:"saved"`
}

type Result struct {
	Path      string `json:"path"`
	Duplicate bool   `json:"duplicate"`
}

func Filename(title string) string {
	var b strings.Builder
	for _, r := range title {
		if unicode.IsControl(r) || strings.ContainsRune(`<>:"/\|?*`, r) {
			b.WriteRune('-')
		} else {
			b.WriteRune(r)
		}
	}
	name := strings.Trim(b.String(), " .")
	// Keep the whole basename comfortably below the NTFS component limit.
	runes := []rune(name)
	if len(runes) > 70 {
		name = string(runes[:70])
	}
	name = strings.TrimRight(name, " .")
	if name == "" {
		name = "Untitled"
	}
	base := strings.ToUpper(strings.SplitN(name, ".", 2)[0])
	reserved := base == "CON" || base == "PRN" || base == "AUX" || base == "NUL" || base == "CONIN$" || base == "CONOUT$"
	baseRunes := []rune(base)
	if len(baseRunes) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) && strings.ContainsRune("123456789¹²³", baseRunes[3]) {
		reserved = true
	}
	if reserved {
		name = "_" + name
	}
	return name
}

func Save(directory string, c Clip) (Result, error) {
	var result Result
	if !uuid.MatchString(c.ID) {
		return result, errors.New("无效的剪藏 ID")
	}
	dir, err := filepath.Abs(directory)
	if err != nil {
		return result, err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return result, err
	}
	dir, err = filepath.EvalSymlinks(dir)
	if err != nil {
		return result, err
	}
	unlock, err := platform.LockDirectory(dir)
	if err != nil {
		return result, err
	}
	defer unlock()
	root, err := os.OpenRoot(dir)
	if err != nil {
		return result, err
	}
	defer root.Close()
	if err = root.MkdirAll(".go-notes/receipts", 0700); err != nil {
		return result, err
	}
	data := c.Document()
	hash := sha256.Sum256(data)
	digest := hex.EncodeToString(hash[:])
	recordName := ".go-notes/receipts/" + strings.ToLower(c.ID) + ".json"
	var record Receipt
	if f, e := root.Open(recordName); e == nil {
		defer f.Close()
		if e = json.NewDecoder(f).Decode(&record); e != nil {
			return result, fmt.Errorf("剪藏记录损坏: %w", e)
		}
		if record.SHA256 != digest {
			return result, errors.New("相同剪藏 ID 对应了不同内容，拒绝重复写入")
		}
		if filepath.Base(record.Name) != record.Name || record.Name == "." || record.Name == "" {
			return result, errors.New("剪藏记录文件名无效")
		}
		if record.Saved {
			return Result{Path: filepath.Join(dir, record.Name), Duplicate: true}, nil
		}
		// Recover a crash between publishing the note and marking it saved.
		if existing, e := root.ReadFile(record.Name); e == nil {
			if sha256.Sum256(existing) == hash {
				record.Saved = true
				if e = writeReceipt(root, recordName, record); e != nil {
					return result, e
				}
				return Result{Path: filepath.Join(dir, record.Name), Duplicate: true}, nil
			}
		} else if !errors.Is(e, os.ErrNotExist) {
			return result, e
		}
	} else if !errors.Is(e, os.ErrNotExist) {
		return result, e
	}

	base := Filename(c.Title)
	for n := 1; ; n++ {
		name := base + ".md"
		if n > 1 {
			name = fmt.Sprintf("%s (%d).md", base, n)
		}
		if _, e := root.Lstat(name); e == nil {
			continue
		} else if !errors.Is(e, os.ErrNotExist) {
			return result, e
		}
		record = Receipt{Name: name, SHA256: digest}
		if err = writeReceipt(root, recordName, record); err != nil {
			return result, err
		}
		// Write and flush before atomically publishing without overwriting a file.
		temp := ".go-notes/" + strings.ToLower(c.ID) + ".tmp"
		_ = root.Remove(temp)
		if err = writeNew(root, temp, data); err != nil {
			return result, err
		}
		err = root.Link(temp, name)
		_ = root.Remove(temp)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return result, fmt.Errorf("无法发布笔记（目标文件系统需支持硬链接）: %w", err)
		}
		record.Saved = true
		if err = writeReceipt(root, recordName, record); err != nil {
			return result, err
		}
		return Result{Path: filepath.Join(dir, name)}, nil
	}
}

func writeNew(root *os.Root, name string, data []byte) error {
	f, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		_ = root.Remove(name)
		return err
	}
	return closeErr
}

func writeReceipt(root *os.Root, name string, record Receipt) error {
	data, err := json.Marshal(record)
	if err != nil {
		return err
	}
	temp := name + ".tmp"
	if err = root.Remove(temp); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err = writeNew(root, temp, data); err != nil {
		return err
	}
	defer root.Remove(temp)
	return root.Rename(temp, name)
}
