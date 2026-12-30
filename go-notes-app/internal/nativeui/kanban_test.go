package nativeui

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"go-notes-app/internal/mdedit"
)

func openTestKanban(t *testing.T, name, source string) (*App, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), name+".kanban.md")
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	app := New()
	if !app.openPathNow(path) {
		t.Fatal("could not open board")
	}
	t.Cleanup(func() {
		app.onMain(app.settleVisualSave)
	})
	return app, path
}

func doubleClickKanban(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	tt.Advance(time.Second)
	for range 2 {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
}

func TestKanbanDragUndoAndAutoSave(t *testing.T) {
	source := "# Board\n\n## Left\n- Alpha\n- Beta\n\n## Right\n- Gamma\n\n## Empty\n"
	a, path := openTestKanban(t, "drag", source)
	tt := ui.NewTester(a.View, 1200, 675)
	tt.Frame()

	find := func(label string) ui.Rect {
		t.Helper()
		r, found := tt.Find(label)
		if !found {
			t.Fatalf("missing %q; texts %q", label, tt.Texts())
		}
		return r
	}
	drag := func(dragLabel string, x, y float32) {
		t.Helper()
		from := find(dragLabel)
		sx, sy := from.X+from.W/2, from.Y+from.H/2
		tt.Press(sx, sy)
		tt.Move(sx+8, sy)
		tt.Move(x, y)
		tt.Release(x, y)
		tt.Frame()
	}
	// Only the header starts a column drag. Empty space below cards is inert.
	leftTitle, rightTitle := find("重命名列 Left"), find("重命名列 Right")
	tt.Press(rightTitle.X+5, rightTitle.Y+250)
	tt.Move(rightTitle.X-20, rightTitle.Y+250)
	tt.Move(leftTitle.X+5, leftTitle.Y+5)
	tt.Release(leftTitle.X+5, leftTitle.Y+5)
	tt.Frame()
	if a.source != source {
		t.Fatalf("drag on empty list space moved a column: %q", a.source)
	}
	gamma := find("编辑卡片 Gamma")
	if err := tt.Click("编辑卡片 Alpha"); err != nil {
		t.Fatal(err)
	}
	if a.kanban.draft != nil {
		t.Fatal("single click opened the editor")
	}
	// Drag the second press of a potential double click from the card body.
	drag("编辑卡片 Alpha", gamma.X+6, gamma.Y+gamma.H-2)
	cross := "# Board\n\n## Left\n- Beta\n\n## Right\n- Gamma\n- Alpha\n\n## Empty\n"
	if a.source != cross {
		t.Fatalf("cross-column drag: %q", a.source)
	}
	alpha := find("编辑卡片 Alpha")
	drag("编辑卡片 Gamma", alpha.X+6, alpha.Y+alpha.H-2)
	reordered := strings.Replace(cross, "- Gamma\n- Alpha", "- Alpha\n- Gamma", 1)
	if a.source != reordered {
		t.Fatalf("within-column drag: %q", a.source)
	}
	empty := find("拖动列 Empty")
	drag("编辑卡片 Alpha", empty.X+45, empty.Y+100)
	inEmpty := "# Board\n\n## Left\n- Beta\n\n## Right\n- Gamma\n\n## Empty\n- Alpha\n"
	if a.source != inEmpty {
		t.Fatalf("empty-column drag: %q", a.source)
	}
	left := find("拖动列 Left")
	if err := tt.Click("重命名列 Empty"); err != nil {
		t.Fatal(err)
	}
	if a.kanban.draft != nil {
		t.Fatal("single click opened the column title editor")
	}
	drag("重命名列 Empty", left.X+5, left.Y+left.H/2)
	final := "# Board\n\n## Empty\n- Alpha\n## Left\n- Beta\n\n## Right\n- Gamma\n\n"
	if a.source != final {
		t.Fatalf("column drag: %q", a.source)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if a.source != inEmpty {
		t.Fatalf("undo: %q", a.source)
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	if a.source != final {
		t.Fatalf("redo: %q", a.source)
	}
	tt.Key(ui.Cmd, ui.KeySlash)
	if !a.kanban.source || !a.ed.SourceMode() || a.ed.Source() != final {
		t.Fatal("source mode did not show the updated Markdown")
	}
	tt.Key(ui.Cmd, ui.KeySlash)
	if a.kanban.source {
		t.Fatal("did not return to the board")
	}

	waitKanban(t, func() bool {
		a.mainMu.Lock()
		defer a.mainMu.Unlock()
		return !a.dirty
	})
	if content, err := os.ReadFile(path); err != nil || string(content) != final {
		t.Fatalf("autosave on disk: %q, %v", content, err)
	}
	reopened := New()
	if !reopened.openPathNow(path) || reopened.source != final || reopened.kanban.source {
		t.Fatal("reopen did not restore the saved board")
	}
}

func TestKanbanEditInteractionsAndNames(t *testing.T) {
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	a := New()
	dir := t.TempDir()
	a.newKanbanIn(dir, false)
	if !strings.HasSuffix(a.path, "新建看板.kanban.md") {
		t.Fatalf("new board: %q", a.path)
	}
	t.Cleanup(func() { a.onMain(a.settleVisualSave) })
	tt := ui.NewTester(a.View, 1140, 630)
	tt.Frame()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %q: %v; texts %q", label, err, tt.Texts())
		}
	}
	click("添加卡片")
	tt.Type("新卡片")
	tt.Key(0, ui.KeyEnter)
	if !strings.Contains(a.source, "## 待办\n- 新卡片\n") {
		t.Fatalf("new card: %q", a.source)
	}
	doubleClickKanban(t, tt, "编辑卡片 新卡片")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("改过的卡片")
	tt.Key(0, ui.KeyEnter)
	if !strings.Contains(a.source, "- 改过的卡片\n") {
		t.Fatalf("edited card: %q", a.source)
	}
	click("卡片操作 改过的卡片")
	click("删除卡片")
	if strings.Contains(a.source, "改过的卡片") {
		t.Fatalf("delete card: %q", a.source)
	}
	click("添加列")
	tt.Type("归档")
	tt.Key(0, ui.KeyEnter)
	if !strings.Contains(a.source, "## 归档") {
		t.Fatalf("new column: %q", a.source)
	}
	tt.Frame()
	doubleClickKanban(t, tt, "重命名列 归档")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("验收")
	tt.Key(0, ui.KeyEnter)
	if !strings.Contains(a.source, "## 验收") {
		t.Fatalf("edited column: %q", a.source)
	}
	click("列操作 验收")
	click("删除列")
	if strings.Contains(a.source, "## 验收") {
		t.Fatalf("delete column: %q", a.source)
	}
	a.mainMu.Lock()
	a.beginRename(a.path)
	a.renameValue = "新名称"
	a.applyRename()
	a.flushVisualSave()
	a.mainMu.Unlock()
	if filepath.Base(a.path) != "新名称.kanban.md" {
		t.Fatalf("rename did not preserve complete extension: %q", a.path)
	}
}

func TestKanbanSourceValidatesOnReturnAndKeepsTypingFocus(t *testing.T) {
	const original = "# Board\n\n## First\n- One\n\n"
	a, _ := openTestKanban(t, "source", original)
	tt := ui.NewTester(a.View, 960, 620)
	tt.Frame()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("查看看板源码")
	a.ed.Select(len(original), len(original))
	for _, text := range []string{"临", "时"} {
		tt.Type(text)
		if tt.HasText("定位源码") {
			t.Fatal("editing source raised a Kanban format warning")
		}
	}
	if a.source != original+"临时" || a.kanban.revision == a.docRevision {
		t.Fatalf("source lost a keystroke or revalidated while typing: %q", a.source)
	}

	caret := a.ed.Caret()
	click("返回看板")
	if !a.kanban.source || !tt.HasText("无法切回看板") || !tt.HasText("定位源码") || !tt.HasText("第 6 行：请将单行列表卡片放在 ## 列名下。") {
		t.Fatalf("invalid source did not show the offending line: %q", tt.Texts())
	}
	if a.ed.Caret() != caret {
		t.Fatal("failed switch moved the source caret")
	}
	for _, text := range []string{"内", "容"} {
		tt.Type(text)
	}
	if a.source != original+"临时内容" || tt.HasText("定位源码") {
		t.Fatalf("source lost focus or kept stale feedback after typing: %q", a.source)
	}

	tt.Key(0, ui.KeyHome)
	tt.Type("- ")
	click("返回看板")
	if a.kanban.source || !tt.HasText("临时内容") || a.source != original+"- 临时内容" {
		t.Fatalf("corrected source did not open as a card: %q", a.source)
	}
}

func TestKanbanFormatFallbackAndDiskConflict(t *testing.T) {
	a, path := openTestKanban(t, "conflict", "# Board\r\n\r\n## First\r\n- One\r\n")
	tt := ui.NewTester(a.View, 960, 620)
	tt.Frame()
	const draft = "# Board\n\n## First\n- Changed\n"
	const external = "# External\r\n"
	a.mainMu.Lock()
	a.showKanbanSource()
	a.editDoc(draft)
	a.mainMu.Unlock()
	if err := os.WriteFile(path, []byte(external), 0o600); err != nil {
		t.Fatal(err)
	}
	waitKanban(t, func() bool {
		a.mainMu.Lock()
		defer a.mainMu.Unlock()
		return errors.Is(a.visualSaveError, errFileChanged)
	})
	a.mainMu.Lock()
	if !a.dirty || a.source != draft {
		t.Error("disk conflict discarded the draft")
	}
	a.editDoc(draft + "\n普通段落\n")
	a.showKanbanBoard()
	a.mainMu.Unlock()
	tt.Frame()
	if !a.kanban.source || !tt.HasText("定位源码") {
		t.Fatal("invalid markdown did not remain available in source mode")
	}
	if content, err := os.ReadFile(path); err != nil || string(content) != external {
		t.Fatalf("conflict overwrote disk: %q, %v", content, err)
	}
}

func TestKanbanDragScrollsToOffscreenColumn(t *testing.T) {
	const src = "# Board\n\n## First\n- Traveller\n\n## Second\n\n## Third\n\n## Fourth\n\n## Fifth\n"
	a, _ := openTestKanban(t, "wide", src)
	tt := ui.NewTester(a.View, 820, 600)
	tt.Frame()
	from, ok := tt.Find("编辑卡片 Traveller")
	if !ok {
		t.Fatal("draggable card not found")
	}
	x, y := from.X+from.W/2, from.Y+from.H/2
	tt.Press(x, y)
	tt.Move(x+8, y)
	tt.Move(788, y)
	for range 110 {
		tt.Frame()
	}
	if a.kanban.scroll.X < 250 {
		t.Fatalf("horizontal drag autoscroll reached %v/%v", a.kanban.scroll.X, a.kanban.scroll.MaxX)
	}
	fifth, ok := tt.Find("拖动列 Fifth")
	if !ok || fifth.X+60 >= 820 {
		t.Fatalf("last column not revealed: %+v", fifth)
	}
	x, y = fifth.X+60, fifth.Y+110
	tt.Move(x, y)
	tt.Release(x, y)
	tt.Frame()
	if !strings.HasSuffix(a.source, "## Fifth\n- Traveller\n") || strings.Contains(a.source, "## First\n- Traveller") {
		t.Fatalf("cross-screen drag: %q", a.source)
	}
}

func TestKanbanFlushesBeforeOpeningAnotherFile(t *testing.T) {
	a, path := openTestKanban(t, "switch", "# Board\r\n\r\n## Column\r\n- One\r\n")
	code := filepath.Join(t.TempDir(), "example.go")
	note := filepath.Join(filepath.Dir(code), "note.md")
	for _, path := range []string{code, note} {
		if err := os.WriteFile(path, []byte("different document"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	a.mainMu.Lock()
	a.editDoc("# Board\n\n## Column\n- Two\n")
	a.requestOpen(code)
	a.requestOpen(note)
	a.mainMu.Unlock()
	if a.path != note || a.ed.SourceMode() {
		t.Fatal("opening a board and code changed the regular Markdown view preference")
	}
	if content, err := os.ReadFile(path); err != nil || string(content) != "# Board\r\n\r\n## Column\r\n- Two\r\n" {
		t.Fatalf("file switch did not flush the CRLF board: %q, %v", content, err)
	}
}

func TestKanbanInFlightSaveKeepsNewerRevisionDirty(t *testing.T) {
	a, path := openTestKanban(t, "overlap", "# Board\n\n## Column\n- One\n")
	const first = "# Board\n\n## Column\n- Two\n"
	const latest = "# Board\n\n## Column\n- Three\n"
	a.mainMu.Lock()
	a.editDoc(first)
	a.stopVisualSaveTimer()
	a.startVisualSave()
	job := a.visualSaving
	a.editDoc(latest)
	<-job.done
	a.finishVisualSave(job)
	dirty, version := a.dirty, a.diskVersion
	a.mainMu.Unlock()
	if job.err != nil || !dirty || version != versionOf(first) {
		t.Fatalf("old save swallowed a newer edit: dirty=%t write=%v", dirty, job.err)
	}
	waitKanban(t, func() bool {
		a.mainMu.Lock()
		defer a.mainMu.Unlock()
		return !a.dirty
	})
	if content, err := os.ReadFile(path); err != nil || string(content) != latest {
		t.Fatalf("newer edit did not reach disk: %q, %v", content, err)
	}
}

func TestKanbanInlineCaretIMEAndEditMenuHistory(t *testing.T) {
	const original = "# Board\n\n## First\n- Alpha\n"
	a, _ := openTestKanban(t, "inline", original)
	tt := ui.NewTester(a.View, 1000, 680)
	tt.Frame()
	card, found := tt.Find("编辑卡片 Alpha")
	if !found {
		t.Fatal("card not found")
	}
	tt.ClickAt(card.X+1, card.Y+card.H/2)
	tt.ClickAt(card.X+1, card.Y+card.H/2)
	tt.Type("前")
	if a.kanban.draft == nil || a.kanban.draft.text() != "前Alpha" || a.source != original {
		t.Fatalf("typing should use clicked caret in the draft: draft=%+v, source=%q", a.kanban.draft, a.source)
	}
	tt.Command("undo")
	if a.kanban.draft == nil || a.kanban.draft.text() != "Alpha" {
		t.Fatal("Edit menu undo did not target the inline draft")
	}
	tt.Compose("shi", 3)
	tt.Key(0, ui.KeyEnter)
	if a.kanban.draft == nil || a.source != original {
		t.Fatal("Enter submitted the draft during composition")
	}
	tt.Type("试")
	tt.Key(0, ui.KeyEnter)
	const changed = "# Board\n\n## First\n- 试Alpha\n"
	if a.source != changed || a.kanban.draft != nil {
		t.Fatalf("inline commit: %q", a.source)
	}
	tt.Command("undo")
	if a.source != original {
		t.Fatalf("Edit menu did not undo the committed change: %q", a.source)
	}
	tt.Command("redo")
	if a.source != changed {
		t.Fatalf("Edit menu did not redo the committed change: %q", a.source)
	}
	doubleClickKanban(t, tt, "编辑卡片 试Alpha")
	tt.Type("drop")
	tt.Key(0, ui.KeyEscape)
	if a.source != changed || a.kanban.draft != nil {
		t.Fatal("Escape did not cancel the draft")
	}
}

func TestKanbanInlineBlurAndNonAdjacentMove(t *testing.T) {
	const original = "# Board\n\n## First\n- Alpha\n\n## Second\n\n## Third\n"
	a, _ := openTestKanban(t, "blur", original)
	tt := ui.NewTester(a.View, 1120, 680)
	tt.Frame()
	doubleClickKanban(t, tt, "编辑卡片 Alpha")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyEnter)
	if a.source != original || a.kanban.draft == nil || a.kanban.draft.problem == "" {
		t.Fatal("an invalid inline edit should remain editable")
	}
	tt.Type("Updated")
	tt.ClickAt(325, 500)
	if !strings.Contains(a.source, "- Updated\n") || a.kanban.draft != nil {
		t.Fatalf("a valid draft did not commit on blur: %q, draft=%+v", a.source, a.kanban.draft)
	}
	if err := tt.RightClick("编辑卡片 Updated"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("移动到…", "Third"); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(a.source, "## Third\n- Updated\n") {
		t.Fatalf("could not move to a non-adjacent column: %q", a.source)
	}
	tt.Command("undo")
	if !strings.Contains(a.source, "## First\n- Updated\n") {
		t.Fatalf("focus after a move did not route Undo: %q", a.source)
	}
}

func TestKanbanCardMarkdownPreviewAndEditing(t *testing.T) {
	const original = "# Board\n\n## First\n- **重点** 和 [链接](#missing)\n"
	a, path := openTestKanban(t, "formats", original)
	tt := ui.NewTester(a.View, 1000, 680)
	tt.Frame()
	if !tt.HasText("重点 和 链接") {
		t.Fatalf("card did not render Markdown: %q", tt.Texts())
	}
	const label = "编辑卡片 **重点** 和 [链接](#missing)"
	if err := tt.ClickWith(ui.Cmd, label); err != nil {
		t.Fatal(err)
	}
	if a.kanban.draft != nil || !tt.HasText("未找到链接指向的标题") {
		t.Fatalf("Ctrl-click did not activate the link in preview: %q", tt.Texts())
	}
	doubleClickKanban(t, tt, label)
	editor := a.activeEditor()
	if editor != a.kanban.draft.editor {
		t.Fatal("editor commands should target the card draft")
	}
	opts := editor.Options()
	opts.ReadClipboard = func() transfer.Data { return transfer.TextData("中文\r\n第二段") }
	editor.SetOptions(opts)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Command("paste")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyB)
	a.richEditorAction((*mdedit.Editor).ToggleItalic)()
	if got := a.kanban.draft.text(); got != "***中文 第二段***" {
		t.Fatalf("draft = %q", got)
	}
	if a.source != original {
		t.Fatalf("draft changed the board before submit: %q", a.source)
	}
	tt.Key(0, ui.KeyEnter)
	const updated = "# Board\n\n## First\n- ***中文 第二段***\n"
	if a.source != updated || a.kanban.draft != nil || !tt.HasText("中文 第二段") {
		t.Fatalf("formatted card did not submit and render: %q, %q", a.source, tt.Texts())
	}
	tt.Command("undo")
	if a.source != original {
		t.Fatalf("undo = %q", a.source)
	}
	tt.Command("redo")
	waitKanban(t, func() bool {
		a.mainMu.Lock()
		defer a.mainMu.Unlock()
		return !a.dirty
	})
	data, err := os.ReadFile(path)
	if err != nil || string(data) != updated {
		t.Fatalf("saved Markdown = %q, %v", data, err)
	}
}

func TestKanbanCardEditKeepsWrappingDuringTransition(t *testing.T) {
	const first = "核对 Windows 安装说明，整理首次启动的使用指南，并逐项确认截图与默认设置"
	const second = "检查文档导出结果，逐项确认代码示例、插图和引用内容是否完整"
	source := "# Board\n\n## First\n" + strings.Repeat("- 上方卡片\n", 24) +
		"- " + first + "\n- " + second + "\n- 列底卡片\n"
	a, _ := openTestKanban(t, "inline-width", source)
	spans := make(map[kanbanPosition][]float32)
	tt := ui.NewTester(func(c *ui.Context) {
		a.View(c)
		if d := a.kanban.draft; d != nil && d.editor != nil {
			_, top, firstOK := d.editor.WindowPoint(0)
			_, bottom, lastOK := d.editor.WindowPoint(len(d.text()))
			if firstOK && lastOK {
				spans[d.position] = append(spans[d.position], bottom-top)
			}
		}
	}, 1184, 780)
	top, ok := tt.Find("编辑卡片 上方卡片")
	if !ok {
		t.Fatal("column not found")
	}
	tt.Scroll(top.X+10, top.Y+10, 0, 3000)
	find := func(label string) ui.Rect {
		t.Helper()
		r, ok := tt.Find("编辑卡片 " + label)
		if !ok {
			t.Fatalf("missing card %q", label)
		}
		return r
	}
	bottom := find("列底卡片")
	for i, card := range []string{first, second} {
		preview := find(card)
		wantSpan := preview.H - bottom.H
		doubleClickKanban(t, tt, "编辑卡片 "+card)
		pos := kanbanPosition{0, 24 + i}
		if d := a.kanban.draft; d == nil || d.position != pos {
			t.Fatalf("click did not open card %q", card)
		}
		frames := spans[pos]
		if len(frames) == 0 {
			t.Fatalf("no editor layout recorded for %q", card)
		}
		// Preview heights are rounded, but text baselines retain fractional DIPs.
		const rounding = 0.5
		for _, span := range frames {
			if span > wantSpan+rounding {
				t.Fatalf("card %q temporarily wrapped beyond %.1f DIPs; per-frame spans %v", card, wantSpan, frames)
			}
		}
		if math.Abs(float64(frames[len(frames)-1]-wantSpan)) > rounding {
			t.Fatalf("unexpected settled height for %q; per-frame spans %v, want %.1f", card, frames, wantSpan)
		}
		if got := find("列底卡片"); got != bottom {
			t.Fatalf("column shifted after clicking %q: got %+v, want %+v", card, got, bottom)
		}
	}
}

func TestKanbanSearchNavigatesToCardAndCanOpenSource(t *testing.T) {
	const source = "# Board\n\n## First\n\n## Second\n\n## Third\n\n## Fourth\n- Find me\n"
	a, _ := openTestKanban(t, "search", source)
	a.showPanel(panelSearch)
	a.query = "Find me"
	tt := ui.NewTester(a.View, 820, 610)
	tt.Frame()
	a.goToHit(0)
	tt.Frame()
	if a.kanban.source || a.kanban.match == nil || *a.kanban.match != (kanbanPosition{3, 0}) || a.kanban.scroll.X == 0 {
		t.Fatalf("did not reveal the matching card: source=%v, match=%v, scroll=%v",
			a.kanban.source, a.kanban.match, a.kanban.scroll.X)
	}
	if err := tt.Click("在源码中查看"); err != nil {
		t.Fatal(err)
	}
	if !a.kanban.source || a.ed.SelectedText() != "Find me" {
		t.Fatal("did not select the same match in source")
	}
}

func TestKanbanHoverKeepsTextInPlaceAndUsesMarkdownSize(t *testing.T) {
	const text = "这是一张需要换行的卡片，用来核对全局字号和悬停状态下的正文布局。"
	a, _ := openTestKanban(t, "geometry", "# Board\n\n## First\n- "+text+"\n")
	tt := ui.NewTester(a.View, 1000, 650)
	tt.Frame()
	before, found := tt.Find("编辑卡片 " + text)
	if !found {
		t.Fatal("card not found")
	}
	grip, found := tt.Find("拖动卡片 " + text)
	if !found {
		t.Fatal("grip not found")
	}
	idle := tt.Image()
	tt.Move(before.X+before.W/2, before.Y+before.H/2)
	after, found := tt.Find("编辑卡片 " + text)
	if !found || before != after {
		t.Fatalf("hover moved the card body: %+v to %+v", before, after)
	}
	hover := tt.Image()
	visible := false
	for y := int(grip.Y); y < int(grip.Y+grip.H); y++ {
		for x := int(grip.X); x < int(grip.X+grip.W); x++ {
			visible = visible || idle.RGBAAt(x, y) != hover.RGBAAt(x, y)
		}
	}
	if !visible {
		t.Fatal("drag grip did not become visible on hover")
	}
	a.fontSize = 22
	tt.Frame()
	larger, found := tt.Find("编辑卡片 " + text)
	if !found || larger.H <= after.H {
		t.Fatalf("card did not follow Markdown font size: %.1f to %.1f", after.H, larger.H)
	}
}

func waitKanban(t *testing.T, check func() bool) {
	t.Helper()
	deadline := time.Now().Add(4 * time.Second)
	for !check() {
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for Kanban save")
		}
		time.Sleep(15 * time.Millisecond)
	}
}

func TestKanbanPrepend(t *testing.T) {
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	src := "# Board\n## Tasks\n- first\n" + strings.Repeat("- task\n", 35)
	a, path := openTestKanban(t, "test", src)
	tt := ui.NewTester(a.View, 1140, 630)
	tt.Frame()
	top, ok := tt.Find("编辑卡片 first")
	if !ok {
		t.Fatal("first missing")
	}
	tt.Scroll(top.X+10, top.Y+10, 0, 3000)
	for _, value := range []string{"cancel", "second", "third"} {
		if err := tt.Click("添加卡片"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Frame()
		if r, ok := tt.Find("卡片内容"); !ok || r.Y < 0 || r.Y > top.Y+20 {
			t.Fatalf("draft bounds %+v found %v", r, ok)
		}
		tt.Type(value)
		if value == "cancel" {
			tt.Key(0, ui.KeyEscape)
			if a.source != src {
				t.Fatal("cancel changed board")
			}
			continue
		}
		tt.Key(0, ui.KeyEnter)
	}
	a.flushVisualSave()
	data, err := os.ReadFile(path)
	if err != nil || string(data) != strings.Replace(src, "- first", "- third\n- second\n- first", 1) {
		t.Fatalf("board %q %v", data, err)
	}
}
