package nativeui

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"go-notes-app/internal/sticky"
)

func openTestSticky(t *testing.T, source string) (*App, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "便签集.sticky.md")
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	a := New()
	if !a.openPathNow(path) || !a.stickyVisible() {
		t.Fatal("collection did not open in sticky view")
	}
	t.Cleanup(func() { a.onMain(a.settleVisualSave) })
	return a, path
}

func TestStickyDeleteFromCardMenu(t *testing.T) {
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	keep := sticky.NewMetadata(time.Unix(1, 0), "")
	remove := sticky.NewMetadata(time.Unix(2, 0), "")
	head := sticky.Template + "\n普通 Markdown\n\n" + sticky.Encode(keep, "保留便签 #保留") + "\n"
	entry := sticky.Encode(remove, "待删便签 #移除")
	a, path := openTestSticky(t, head+entry)
	tt := ui.NewTester(a.View, 1200, 780)
	for _, label := range []string{"搜索本集合", "便签操作", "删除便签"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		if label == "搜索本集合" {
			tt.Type("待删便签")
		}
		tt.Frame()
	}
	if a.source != head || len(a.sticky.cards) != 0 {
		t.Fatalf("the menu did not remove just the matching note: %q", a.source)
	}
	a.flushVisualSave()
	if data, err := os.ReadFile(path); err != nil || string(data) != head {
		t.Fatalf("delete was not saved: %v", err)
	}
	if !tt.HasText("已删除便签") {
		t.Fatal("delete did not show a toast")
	}
	if err := tt.Click("撤销"); err != nil {
		t.Fatal(err)
	}
	if a.source != head+entry {
		t.Fatal("Toast action did not restore the deleted note")
	}
}

func TestStickyFeedEditingAndNavigation(t *testing.T) {
	source := sticky.Template + "\n"
	firstNote := sticky.NewMetadata(time.Unix(1, 0), "")
	secondNote := sticky.NewMetadata(time.Unix(2, 0), "")
	lastNote := sticky.NewMetadata(time.Unix(67, 0), "")
	for i := range 67 {
		m := sticky.NewMetadata(time.Unix(int64(i+1), 0), "")
		body := fmt.Sprintf("第 %02d 条 #其他", i)
		switch i {
		case 0:
			body = "## 旧条标题\n\n旧条检索 #项目/计划/里程碑\n" + strings.Repeat("长正文。\n", 400)
		case 1:
			body = "历史便签检索 #项目/归档"
		}
		source += sticky.Encode(m, body) + "\n"
	}
	a, path := openTestSticky(t, source)
	tt := ui.NewTester(a.View, 1200, 780)
	tt.Frame()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("%s: %v; texts %q", label, err, tt.Texts())
		}
		tt.Frame()
	}
	if a.sticky.browse.limit != 30 || a.sticky.cards[0].note.ID != lastNote.ID() {
		t.Fatal("initial sort or limit wrong")
	}
	row, ok := tt.Find("第 66 条 #其他")
	if !ok {
		t.Fatalf("latest entry missing: %q", tt.Texts())
	}
	for i := 0; i < 55 && a.sticky.browse.limit == 30; i++ {
		tt.Scroll(row.X+20, row.Y+8, 0, 160)
		tt.Frame()
	}
	if a.sticky.browse.limit != 60 {
		t.Fatalf("scroll did not load next batch: %d", a.sticky.browse.limit)
	}
	first, _ := a.sticky.browse.list.Visible()
	click("搜索本集合")
	tt.Type("历史便签检索")
	tt.Frame()
	if len(a.sticky.cards) != 1 || a.sticky.cards[0].note.ID != secondNote.ID() {
		t.Fatalf("historical note search: %+v", a.sticky.cards)
	}
	click("清空")
	after, _ := a.sticky.browse.list.Visible()
	if after != first {
		t.Fatalf("browse position %d moved to %d", first, after)
	}

	a.query = "旧条检索"
	a.goToHit(0)
	tt.Frame()
	if a.sticky.browse.limit < 90 || a.sticky.draft == nil || a.sticky.draft.id != firstNote.ID() {
		t.Fatal("left search failed to reveal a note beyond the loaded batches")
	}
	click("取消")
	click("#项目")
	click("搜索本集合")
	tt.Type("旧条检索")
	tt.Frame()
	if len(a.sticky.cards) != 1 || a.sticky.cards[0].note.ID != firstNote.ID() {
		t.Fatal("parent tag and search did not intersect")
	}
	a.query = "旧条检索"
	a.goToHit(0)
	tt.Frame()
	d := a.sticky.draft
	if d == nil || d.id != firstNote.ID() {
		t.Fatal("left search did not expand old note")
	}
	p := d.editor.ViewPosition()
	if got := d.editor.Source()[p.Anchor:p.Caret]; got != "旧条检索" {
		t.Fatalf("selection = %q", got)
	}
	tt.Key(ui.Cmd, ui.KeySlash)
	tt.Frame()
	if !a.sticky.source || a.source != source {
		t.Fatal("source switch changed document")
	}
	tt.Key(ui.Cmd, ui.KeySlash)
	tt.Frame()
	if !a.stickyVisible() {
		t.Fatal("did not return to cards")
	}
	a.showPanel(panelOutline)
	tt.Frame()
	click("旧条标题")
	if a.sticky.draft == nil || a.sticky.draft.id != firstNote.ID() {
		t.Fatal("Markdown heading did not navigate to its note")
	}
	click("取消")

	click("新建便签")
	tt.Compose("zhong", 5)
	tt.Key(ui.Cmd, ui.KeyEnter)
	if a.sticky.draft == nil || a.source != source {
		t.Fatal("an active composition must not save the draft")
	}
	tt.Type("中文第一行")
	tt.Key(0, ui.KeyEnter)
	tt.Type("第二行 #项目/继续")
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.Frame()
	if a.sticky.draft != nil || a.sticky.tag != "项目" || !strings.Contains(a.source, "中文第一行\n\n第二行") {
		t.Fatalf("multiline entry did not commit, draft=%t, appended=%q", a.sticky.draft != nil, strings.TrimPrefix(a.source, source))
	}
	a.onMain(a.flushVisualSave)
	waitFileContains(t, path, "第二行 #项目/继续")
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
	if a.source != source {
		t.Fatal("undo did not remove new note as one step")
	}
}

func TestStickyAppendKeepsOpenDraftAndChecksDisk(t *testing.T) {
	m := sticky.NewMetadata(time.Unix(1, 0), "")
	a, path := openTestSticky(t, sticky.Template+"\n"+sticky.Encode(m, "旧正文"))
	a.sticky.draft = a.newStickyDraft("更新正文", m.ID(), &a.path)
	clip := sticky.NewMetadata(time.Unix(2, 0), "https://example.com/")
	appendOnMain := func(path string, m sticky.Metadata, body string) (dup bool, err error) {
		a.onMain(func() { dup, err = a.appendSticky(path, m, body, true) })
		return
	}
	if dup, err := appendOnMain(path, clip, "剪藏 #话题"); dup || err != nil {
		t.Fatalf("append: %v %v", dup, err)
	}
	kept := false
	a.onMain(func() { kept = a.sticky.draft != nil && a.finishStickyDraft() })
	if !kept {
		t.Fatal("append discarded inline draft")
	}
	if dup, err := appendOnMain(path, clip, "剪藏 #话题"); !dup || err != nil {
		t.Fatalf("dedupe: %v %v", dup, err)
	}
	disk := waitFileContains(t, path, "更新正文")
	reopened, _ := openTestSticky(t, disk)
	collection, err := reopened.stickyCollection()
	if err != nil {
		t.Fatal(err)
	}
	if note, ok := collection.Find(m.ID()); !ok || note.Body != "更新正文" || note.Created != m.Created || strings.Contains(disk, `"id":`) {
		t.Fatalf("edited note did not round-trip: %#v", note)
	}
	if strings.Count(disk, "剪藏 #话题") != 1 {
		t.Fatal("duplicate record")
	}
	if err := os.WriteFile(path, []byte("外部编辑"), 0600); err != nil {
		t.Fatal(err)
	}
	clip = sticky.NewMetadata(time.Unix(3, 0), clip.Source)
	if _, err := appendOnMain(path, clip, "冲突后留在缓冲区"); !errors.Is(err, errFileChanged) {
		t.Fatalf("expected disk-version conflict: %v", err)
	}
	if !strings.Contains(a.source, "冲突后留在缓冲区") || !a.dirty {
		t.Fatal("conflicted append missing from buffer")
	}
	waitFileContains(t, path, "外部编辑")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := a.validateDefaultSticky(path); err != nil {
		t.Fatal(err)
	}
	clip = sticky.NewMetadata(time.Unix(4, 0), clip.Source)
	if _, err := appendOnMain(path, clip, "文件移除后保留"); !errors.Is(err, errFileChanged) || !strings.Contains(a.source, "文件移除后保留") {
		t.Fatalf("removed target lost the buffered capture: %v", err)
	}
	closed := filepath.Join(t.TempDir(), "关闭.sticky.md")
	if err := os.WriteFile(closed, []byte("# 便签集\r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := appendOnMain(closed, clip, "未打开的集合"); err != nil {
		t.Fatal(err)
	}
	if got := waitFileContains(t, closed, "未打开的集合"); !strings.Contains(got, "\r\n未打开的集合\r\n") {
		t.Fatal("line endings changed")
	}
}

func TestStickyReadingEditingAndAddingInTag(t *testing.T) {
	meta := sticky.NewMetadata(time.Unix(3, 0), "")
	body := "## 格式化标题\n\n**强调文字** #父/子\n" + strings.Repeat("较长的便签正文。\n", 45) + "\n最后一段。"
	record := strings.Replace(sticky.Encode(meta, body), "} -->", `,"archived":true} -->`, 1)
	a, _ := openTestSticky(t, sticky.Template+"\n"+record)
	tester := ui.NewTester(a.View, 1200, 760)
	click := func(label string) {
		t.Helper()
		if err := tester.Click(label); err != nil {
			t.Fatalf("%v, texts %q", err, tester.Texts())
		}
		tester.Frame()
	}
	if len(a.sticky.cards) != 1 {
		t.Fatal("old archived note is absent from the main feed")
	}
	if _, ok := tester.Find("格式化标题"); !ok {
		t.Fatalf("preview did not render Markdown: %q", tester.Texts())
	}
	click("展开便签")
	if !a.sticky.expanded[meta.ID()] {
		t.Fatal("card did not expand in the list")
	}
	if _, ok := tester.Find("最后一段。"); !ok {
		t.Fatal("expanded card did not render its final paragraph")
	}
	if _, ok := tester.Find("搜索本集合"); !ok {
		t.Fatal("toolbar disappeared during inline reading")
	}
	title, ok := tester.Find("格式化标题")
	if !ok {
		t.Fatal("expanded card lost its title")
	}
	tester.ClickAt(title.X+8, title.Y+8)
	tester.ClickAt(title.X+8, title.Y+8)
	tester.Frame()
	if a.sticky.draft == nil || a.sticky.draft.id != meta.ID() {
		t.Fatal("double click did not edit the expanded card")
	}
	click("取消")
	click("收起便签")
	if a.sticky.expanded[meta.ID()] {
		t.Fatal("card did not collapse")
	}
	if _, ok := tester.Find("最后一段。"); ok {
		t.Fatal("collapsed card still renders the final paragraph")
	}
	click("便签操作")
	click("编辑便签")
	if a.sticky.draft == nil || a.sticky.draft.id != meta.ID() {
		t.Fatal("menu did not edit the card")
	}
	click("取消")
	preview, ok := tester.Find("格式化标题")
	if !ok {
		t.Fatal("body preview has no hit area")
	}
	tester.ClickAt(preview.X+16, preview.Y+12)
	tester.ClickAt(preview.X+16, preview.Y+12)
	tester.Frame()
	if a.sticky.draft == nil || a.sticky.draft.id != meta.ID() {
		t.Fatal("double click did not edit the card")
	}
	click("取消")
	click("#父")
	click("隐藏标签树")
	if !a.stickyTagsHidden || a.sticky.tag != "父" {
		t.Fatal("hiding the tree changed the selected tag")
	}
	if _, ok := tester.Find("全部标签"); ok {
		t.Fatal("the tag tree is still visible")
	}
	click("显示标签树")
	if a.stickyTagsHidden || a.sticky.tag != "父" {
		t.Fatal("reopening the tree changed the selected tag")
	}
	if _, ok := tester.Find("全部标签"); !ok {
		t.Fatal("the tag tree did not return")
	}
	a.fontSize, a.lineHeight = 20, 1.9
	tester.Frame()
	if a.sticky.markdownTheme.FontSize != 20 || a.sticky.markdownTheme.LineHeight != 1.9 {
		t.Fatal("the card did not use the editor typography settings")
	}
	click("新建便签")
	if a.sticky.draft == nil || a.sticky.draft.editor.Options().FontSize != 20 {
		t.Fatal("the icon did not open a draft using the configured size")
	}
	tester.Type("跟进此项")
	tester.Key(ui.Cmd, ui.KeyEnter)
	tester.Frame()
	if a.sticky.tag != "父" || len(a.sticky.cards) != 2 || !a.sticky.cards[0].note.HasTag("父") {
		t.Fatalf("new entry was not saved in the selected branch: %q, %q", a.sticky.tag, a.source)
	}
}

func TestStickyCardSelectionAndLink(t *testing.T) {
	const link = "https://example.com/guide"
	const excerpt = "Selected card text"
	meta := sticky.NewMetadata(time.Unix(1, 0), "")
	body := excerpt + "\n\n[Open guide](" + link + ")\n\n" + strings.Repeat("More card text\n", 12)
	a, _ := openTestSticky(t, sticky.Template+"\n"+sticky.Encode(meta, body))
	tester := ui.NewTester(a.View, 1200, 780)
	for _, expanded := range []bool{false, true} {
		if expanded {
			if err := tester.Click("展开便签"); err != nil {
				t.Fatal(err)
			}
		}
		text, ok := tester.Find(excerpt)
		if !ok {
			t.Fatal("missing card text")
		}
		y := text.Y + text.H/2
		tester.Press(text.X+1, y)
		tester.Move(text.X+text.W-1, y)
		tester.Release(text.X+text.W-1, y)
		tester.SetClipboard("")
		tester.Key(ui.Cmd, ui.KeyC)
		if got := tester.Clipboard(); got != excerpt {
			t.Errorf("expanded=%t: copied %q, want %q", expanded, got, excerpt)
		}
		linkNode, ok := tester.AccessByRole(ui.RoleLink, "Open guide")
		if !ok {
			t.Fatal("missing inline link")
		}
		box := linkNode.Bounds
		tester.Advance(time.Second)
		tester.Press(text.X+1, y)
		tester.Move(box.X+box.W-1, box.Y+box.H/2)
		tester.Release(box.X+box.W-1, box.Y+box.H/2)
		tester.SetClipboard("")
		tester.Key(ui.Cmd, ui.KeyC)
		if got := tester.Clipboard(); !strings.Contains(got, excerpt) || !strings.Contains(got, "Open guide") {
			t.Errorf("expanded=%t: copied across the link %q", expanded, got)
		}
		tester.Advance(time.Second)
		tester.ClickAt(box.X+box.W/2, box.Y+box.H/2)
		// A rapid second press on the link must not turn into a card edit.
		tester.ClickAt(box.X+box.W/2, box.Y+box.H/2)
		opened := tester.OpenedURLs()
		want := 2
		if expanded {
			want += 2
		}
		if len(opened) != want || opened[want-1] != link || a.sticky.draft != nil {
			t.Errorf("expanded=%t: opened %q, editing=%t", expanded, opened, a.sticky.draft != nil)
		}
	}
}

func TestStickyCardOpensRelativeNote(t *testing.T) {
	meta := sticky.NewMetadata(time.Unix(1, 0), "")
	body := "[Related note](other%20note.md#section)"
	a, path := openTestSticky(t, sticky.Template+"\n"+sticky.Encode(meta, body))
	related := filepath.Join(filepath.Dir(path), "other note.md")
	if err := os.WriteFile(related, []byte("# Section\n"), 0600); err != nil {
		t.Fatal(err)
	}
	tester := ui.NewTester(a.View, 1200, 780)
	link, ok := tester.AccessByRole(ui.RoleLink, "Related note")
	if !ok {
		t.Fatal("missing relative note link")
	}
	box := link.Bounds
	tester.ClickAt(box.X+box.W/2, box.Y+box.H/2)
	tester.Frame()
	if a.path != related || a.source != "# Section\n" {
		t.Fatalf("relative link opened %q", a.path)
	}
}

func TestStickyRichImagePaste(t *testing.T) {
	const caption = "便签里的加粗"
	meta := sticky.NewMetadata(time.Unix(1, 0), "")
	a, path := openTestSticky(t, sticky.Template+"\n"+sticky.Encode(meta, "**"+caption+"**"))
	tester := ui.NewTester(a.View, 1200, 780)
	hit, ok := tester.Find(caption)
	if !ok {
		t.Fatal("sticky card preview is missing")
	}
	tester.ClickAt(hit.X+8, hit.Y+8)
	tester.ClickAt(hit.X+8, hit.Y+8)
	draft := a.sticky.draft
	if draft == nil || draft.editor.SourceMode() {
		t.Fatal("double-click did not enter the rich Markdown editor")
	}
	size := len(draft.editor.Source())
	draft.editor.Select(size, size)
	ink := color.RGBA{R: 19, G: 148, B: 172, A: 255}
	pngData := stickyClipboardImage(t, ink)
	tester.SetClipboardData(pngData)
	tester.Key(ui.Cmd, ui.KeyV)
	imagePath := checkStickyPastedAsset(t, path, draft.editor.Source(), pngData)
	tester.Key(ui.Cmd, ui.KeyEnter)
	a.onMain(a.flushVisualSave)
	waitFileContains(t, path, imagePath)

	reopened := New()
	if !reopened.openPathNow(path) || !reopened.stickyVisible() {
		t.Fatal("could not reopen the saved sticky collection")
	}
	preview := ui.NewTester(reopened.View, 1200, 780)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		preview.Frame()
		frame := preview.Image()
		for i := 0; i < len(frame.Pix); i += 4 {
			if frame.Pix[i] == ink.R && frame.Pix[i+1] == ink.G && frame.Pix[i+2] == ink.B {
				return
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the inline image did not render in the reopened card")
}

func TestStickyQuickCaptureUsesTargetAssets(t *testing.T) {
	a, current := openTestSticky(t, sticky.Template)
	target := filepath.Join(t.TempDir(), "快记.sticky.md")
	if err := os.WriteFile(target, []byte(sticky.Template), 0600); err != nil {
		t.Fatal(err)
	}
	a.capture.target = target
	a.capture.draft = a.newStickyDraft("", "", &a.capture.target)
	tester := ui.NewTester(a.stickyCaptureView, 520, 340)
	tester.Frame()
	draft := a.capture.draft
	if draft.editor.SourceMode() || draft.editor.Options().BaseDir != filepath.Dir(target) {
		t.Fatal("quick capture did not use rich Markdown and its own target directory")
	}
	tester.Type("快记加粗")
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Key(ui.Cmd, ui.KeyB)
	if !strings.Contains(draft.editor.Source(), "**快记加粗**") {
		t.Fatalf("rich text formatting was not applied: %q", draft.editor.Source())
	}
	size := len(draft.editor.Source())
	draft.editor.Select(size, size)
	pngData := stickyClipboardImage(t, color.RGBA{R: 190, G: 74, B: 105, A: 255})
	tester.SetClipboardData(pngData)
	tester.Key(ui.Cmd, ui.KeyV)
	checkStickyPastedAsset(t, target, draft.editor.Source(), pngData)
	if _, err := os.Stat(filepath.Join(filepath.Dir(current), "assets")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("quick capture put an asset beside the current document: %v", err)
	}
}

func stickyClipboardImage(t *testing.T, ink color.RGBA) transfer.Data {
	t.Helper()
	bitmap := image.NewRGBA(image.Rect(0, 0, 96, 64))
	draw.Draw(bitmap, bitmap.Bounds(), image.NewUniform(ink), image.Point{}, draw.Src)
	var buf bytes.Buffer
	if err := png.Encode(&buf, bitmap); err != nil {
		t.Fatal(err)
	}
	return transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, buf.Bytes())))
}

func checkStickyPastedAsset(t *testing.T, target, source string, data transfer.Data) string {
	t.Helper()
	dir := filepath.Dir(target)
	files, err := os.ReadDir(filepath.Join(dir, "assets"))
	if err != nil || len(files) != 1 {
		t.Fatalf("wanted one clipboard image in the target assets: %v, %v", files, err)
	}
	path := "assets/" + files[0].Name()
	if !strings.Contains(source, "![]("+path+")") {
		t.Fatalf("the editor did not insert the relative Markdown image: %q", source)
	}
	copied, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(path)))
	original, _ := data.Read(transfer.PNG)
	if err != nil || !bytes.Equal(copied, original) {
		t.Fatalf("saved image differs from the clipboard: %v", err)
	}
	return path
}

func TestStickyPreviewLineLimit(t *testing.T) {
	ten := strings.TrimSuffix(strings.Repeat("中文正文\n\n", 10), "\n\n")
	if got := stickyPreview(ten + "\n\n"); got != ten+"\n\n" {
		t.Fatal("a ten-line body was shortened")
	}
	if got := stickyPreview(ten + "\n\n第十一行"); got != ten {
		t.Fatal("the eleventh line was not folded")
	}
	longLine := strings.Repeat("长行", 500)
	if got := stickyPreview(longLine); got != longLine {
		t.Fatal("a single line was shortened by character count")
	}
}

func TestQuickCaptureBlankDeletion(t *testing.T) {
	a, _ := openTestSticky(t, sticky.Template)
	a.capture.draft = a.newStickyDraft("", "", &a.capture.target)
	tt := ui.NewTester(a.stickyCaptureView, 520, 340)
	tt.Frame()
	ed := a.capture.draft.editor
	tt.Type("hello")
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEnter)
	tt.Type("world")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyBackspace)
	if ed.Source() != "hello\n\nworld" || ed.Caret() != 7 {
		t.Fatalf("quick capture %q @%d", ed.Source(), ed.Caret())
	}
	tt.Type("X")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if ed.Caret() != 9 {
		t.Fatalf("Enter moved off original text: %d", ed.Caret())
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyDelete)
	tt.Type("Y")
	if ed.Source() != "hello\n\nYXworld" {
		t.Fatalf("quick capture delete %q", ed.Source())
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Type("前")
	if ed.Source() != "hello\n\n\n前YXworld" {
		t.Fatalf("quick capture continuation %q", ed.Source())
	}
}
