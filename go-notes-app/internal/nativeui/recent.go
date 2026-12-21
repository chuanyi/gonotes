package nativeui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"

	"go-notes-app/internal/appenv"
	"go-notes-app/locales"
)

// recentEntry 是一条「最近打开」记录。
type recentEntry struct {
	Path  string `json:"path"`
	IsDir bool   `json:"isDir,omitempty"`
}

const recentMaxPerKind = 6

// recentShow 是菜单里最多展示多少条。
const recentShow = 8

func recentStorePath() string {
	if dir := appenv.Get("CONFIG_DIR"); dir != "" {
		return filepath.Join(dir, "recent.json")
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "GoNotes", "recent.json")
}

func loadRecents() []recentEntry {
	data, err := os.ReadFile(recentStorePath())
	if err != nil {
		return nil
	}
	var rs []recentEntry
	if json.Unmarshal(data, &rs) != nil {
		return nil
	}
	return trimRecents(rs)
}

func trimRecents(rs []recentEntry) []recentEntry {
	var kept []recentEntry
	counts := map[bool]int{}
	for _, r := range rs {
		if r.Path == "" || counts[r.IsDir] >= recentMaxPerKind {
			continue
		}
		kept = append(kept, r)
		counts[r.IsDir]++
	}
	return kept
}

func saveRecents(rs []recentEntry) error {
	path := recentStorePath()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(rs, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

// addRecent 把一条记录挪到最前（去重），截到上限并落盘。
func (a *App) addRecent(path string, isDir bool) {
	if path == "" {
		return
	}
	out := []recentEntry{{Path: path, IsDir: isDir}}
	for _, r := range a.recents {
		if !sameSavePath(r.Path, path) {
			out = append(out, r)
		}
	}
	a.recents = trimRecents(out)
	a.persistRecents()
}

func (a *App) persistRecents() {
	_ = saveRecents(a.recents)
	a.installMenu()
}

// liveRecents 是此刻还存在的记录（失效的路径不再出现），连同它们的
// 菜单标签。
func (a *App) liveRecents() ([]recentEntry, []string) {
	var live []recentEntry
	for _, r := range a.recents {
		if r.exists() {
			live = append(live, r)
			if len(live) >= recentShow {
				break
			}
		}
	}
	return live, recentLabels(live)
}

func (r recentEntry) exists() bool {
	info, err := os.Stat(r.Path)
	return err == nil && info.IsDir() == r.IsDir
}

func (a *App) recentEntries(isDir bool) []recentEntry {
	var entries []recentEntry
	for _, entry := range a.recents {
		if entry.IsDir == isDir && entry.exists() {
			entries = append(entries, entry)
		}
	}
	return entries
}

// recentLabels 给每条记录一个菜单标签：文件/文件夹名，重名的带上
// 父目录名，超长截断——菜单不能撑出布局。
func recentLabels(rs []recentEntry) []string {
	counts := map[string]int{}
	for _, r := range rs {
		counts[strings.ToLower(filepath.Base(r.Path))]++
	}
	labels := make([]string, len(rs))
	for i, r := range rs {
		base := filepath.Base(r.Path)
		if counts[strings.ToLower(base)] > 1 {
			base = filepath.Base(filepath.Dir(r.Path)) + "/" + base
		}
		labels[i] = clipRunes(base, 24)
	}
	return labels
}

// clipRunes 按字符数截断并补省略号。
func clipRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

// openRecent 回到一条最近记录：文件夹直接进，文件走带未保存确认的
// 打开流程。
func (a *App) openRecent(e recentEntry) {
	if a.busy {
		return
	}
	if e.IsDir {
		if info, err := os.Stat(e.Path); err != nil || !info.IsDir() {
			a.notice(locales.OpenFolderPathFailed(e.Path))
			a.invalidate()
			return
		}
		a.setWorkspace(e.Path)
		a.showPanel(panelFiles)
		a.invalidate()
		return
	}
	a.requestOpen(e.Path)
}

func (a *App) recentMenu(m *ui.Menu, isDir bool) {
	entries := a.recentEntries(isDir)
	if len(entries) == 0 {
		m.Item(locales.NoRecentItems()).Disabled(true)
		return
	}
	labels := recentLabels(entries)
	for i, entry := range entries {
		if m.Item(labels[i]).ID("recent:" + entry.Path).Tooltip(entry.Path).Chosen() {
			a.openRecent(entry)
		}
	}
}
