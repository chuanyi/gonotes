package clip

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func sample() Clip {
	return Clip{Version: 1, ID: "e24b2a7a-69dd-48ee-bab8-09fb21395a53", Title: `测试: "标题"`, Source: "https://example.org/article?a=1&b=2", Created: "2026-11-16T21:30:00+08:00", Markdown: "# 正文\n\n中文内容"}
}
func packed(c Clip) string { b, _ := json.Marshal(c); return Marker + string(b) }

func TestValidateProtocolAndClipboard(t *testing.T) {
	c := sample()
	uri := "go-notes://clip?clipboard=true&id=" + c.ID
	id, err := ParseURI(uri)
	if err != nil {
		t.Fatal(err)
	}
	if slashID, err := ParseURI("go-notes://clip/?clipboard=true&id=" + c.ID); err != nil || slashID != id {
		t.Fatalf("browser-normalized URI: id=%q err=%v", slashID, err)
	}
	parsed, err := Parse(packed(c), id)
	if err != nil || parsed != c {
		t.Fatalf("parsed=%+v error=%v", parsed, err)
	}
	for _, uri := range []string{
		"https://clip?clipboard=true&id=" + id,
		"go-notes://clip/../../evil?clipboard=true&id=" + id,
		uri + "&id=" + id, uri + "&path=C:/evil", "go-notes://clip?clipboard=true&id=bad",
	} {
		if _, err := ParseURI(uri); err == nil {
			t.Errorf("accepted %q", uri)
		}
	}
	for name, raw := range map[string]string{
		"ordinary clipboard": "personal copied text", "mismatched ID": strings.Replace(packed(c), id, "00000000-0000-0000-0000-000000000000", 1),
		"trailing JSON": packed(c) + "{}", "oversized": Marker + strings.Repeat("x", MaxBytes),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse(raw, id); err == nil {
				t.Fatal("accepted invalid clip")
			}
		})
	}
	for name, modify := range map[string]func(*Clip){
		"version": func(c *Clip) { c.Version = 2 }, "source": func(c *Clip) { c.Source = "file:///C:/secret" },
		"date": func(c *Clip) { c.Created = "yesterday" }, "blank body": func(c *Clip) { c.Markdown = " " },
	} {
		t.Run(name, func(t *testing.T) {
			c := sample()
			modify(&c)
			if _, err := Parse(packed(c), c.ID); err == nil {
				t.Fatal("accepted invalid field")
			}
		})
	}
}

func TestSaveCollisionDedupAndFrontmatter(t *testing.T) {
	dir := t.TempDir()
	c := sample()
	first, err := Save(dir, c)
	if err != nil {
		t.Fatal(err)
	}
	wantDir, _ := os.Stat(dir)
	gotDir, _ := os.Stat(filepath.Dir(first.Path))
	if !os.SameFile(wantDir, gotDir) {
		t.Fatal("escaped directory")
	}
	data, err := os.ReadFile(first.Path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(data), "---\ntitle: \"测试: \\\"标题\\\"\"\nsource:") || !strings.HasSuffix(string(data), c.Markdown+"\n") {
		t.Fatalf("bad document: %s", data)
	}
	again, err := Save(dir, c)
	if err != nil || !again.Duplicate || again.Path != first.Path {
		t.Fatalf("duplicate=%+v error=%v", again, err)
	}
	c.Markdown = "changed"
	if _, err = Save(dir, c); err == nil {
		t.Fatal("accepted changed data for existing ID")
	}
	c = sample()
	c.ID = "00000000-0000-0000-0000-000000000001"
	second, err := Save(dir, c)
	if err != nil || second.Path == first.Path || !strings.HasSuffix(second.Path, " (2).md") {
		t.Fatalf("collision=%+v error=%v", second, err)
	}
	if current, _ := os.ReadFile(first.Path); string(current) != string(data) {
		t.Fatal("overwrote original")
	}
}

func TestConcurrentDuplicate(t *testing.T) {
	dir := t.TempDir()
	var wg sync.WaitGroup
	errors := make(chan error, 8)
	for range 8 {
		wg.Add(1)
		go func() { defer wg.Done(); _, err := Save(dir, sample()); errors <- err }()
	}
	wg.Wait()
	close(errors)
	for err := range errors {
		if err != nil {
			t.Fatal(err)
		}
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil || len(files) != 1 {
		t.Fatalf("files=%v error=%v", files, err)
	}
}

func TestPendingReceiptRecovery(t *testing.T) {
	dir := t.TempDir()
	c := sample()
	first, err := Save(dir, c)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, ".go-notes", "receipts", c.ID+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var receipt Receipt
	if err = json.Unmarshal(data, &receipt); err != nil {
		t.Fatal(err)
	}
	receipt.Saved = false
	data, _ = json.Marshal(receipt)
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	recovered, err := Save(dir, c)
	if err != nil || !recovered.Duplicate || recovered.Path != first.Path {
		t.Fatalf("recovery=%+v error=%v", recovered, err)
	}
}

func TestFilenames(t *testing.T) {
	for _, title := range []string{"../../escape", `C:\outside\file`, "CON", "NUL.txt", "..", strings.Repeat("笔记", 240)} {
		t.Run(fmt.Sprintf("%q", title[:min(len(title), 30)]), func(t *testing.T) {
			name := Filename(title)
			if strings.ContainsAny(name, `<>:"/\|?*`) || strings.HasSuffix(name, ".") || len([]rune(name)) > 71 || name == "" {
				t.Fatalf("unsafe filename %q", name)
			}
		})
	}
}
