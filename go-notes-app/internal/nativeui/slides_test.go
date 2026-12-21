package nativeui

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"go-notes-app/internal/slides"
)

const slidesTestSource = "---\r\nmarp: true\r\ntheme: gaia\r\npaginate: true\r\n---\r\n\r\n<!-- _class: lead -->\r\n\r\n# 开场\r\n\r\n研究记录与下一步\r\n\r\n---\r\n\r\n# 计划\r\n\r\n- 讨论设计\r\n- 测试实现\r\n\r\n<!-- 提醒：讨论验收 -->\r\n"

func openTestSlides(t *testing.T, source string) (*App, string, *ui.Tester) {
	t.Helper()
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	path := filepath.Join(t.TempDir(), "计划.SLIDES.md")
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	a := New()
	if !a.openPathNow(path) {
		t.Fatal("open slides document")
	}
	t.Cleanup(func() { a.onMain(a.settleVisualSave) })
	tt := ui.NewTester(a.View, 1160, 740)
	tt.Frame()
	tt.Frame()
	return a, path, tt
}

func doubleClickSlideBody(t *testing.T, tt *ui.Tester) {
	t.Helper()
	for i := 0; i < 2; i++ {
		if err := tt.Click("编辑当前幻灯片正文"); err != nil {
			t.Fatal(err)
		}
	}
	tt.Frame()
}

func TestSlidesEditingAndPlayback(t *testing.T) {
	a, path, tt := openTestSlides(t, slidesTestSource)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("%s: %v; %v", label, err, tt.Texts())
		}
		tt.Frame()
	}
	if !a.slidesVisible() || markdownExtension(path) != ".SLIDES.md" {
		t.Fatal("file kind")
	}
	canvas, ok := tt.Find("编辑当前幻灯片正文")
	if !ok || canvas.W < 350 || canvas.H < 180 {
		t.Fatalf("slide stage: %+v", canvas)
	}
	click("第 2 页")
	if a.slides.page != 1 {
		t.Fatal("did not select thumbnail")
	}
	doubleClickSlideBody(t, tt)
	if a.slides.draft == nil {
		t.Fatal("body editing did not start")
	}
	tt.Key(ui.Cmd, ui.KeyEnd)
	tt.Compose("zhong", 5)
	tt.Key(ui.Cmd, ui.KeySlash)
	if a.slides.draft == nil || !a.slides.pendingToggle || a.slides.source {
		t.Fatal("source switch interrupted composition")
	}
	tt.Type("中文")
	tt.Frame()
	if !a.slides.source || a.slides.draft != nil || !strings.Contains(a.source, "中文") {
		t.Fatalf("draft did not commit: %q", a.source)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if strings.Contains(a.source, "中文") {
		t.Fatal("source undo missed slide edit")
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	tt.Key(ui.Cmd, ui.KeySlash)
	tt.Frame()
	if !a.slidesVisible() || !strings.Contains(a.source, "中文") {
		t.Fatal("redo or view switch lost edit")
	}
	a.navigateSlide(0)
	tt.Frame()
	click("播放")
	if !a.slides.presenting {
		t.Fatal("did not enter playback")
	}
	tt.Key(0, ui.KeyRight)
	if a.slides.page != 1 {
		t.Fatal("playback did not advance")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.slides.presenting || a.slides.page != 1 {
		t.Fatal("playback exit lost the active page")
	}
	a.flushVisualSave()
	raw, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(raw), "中文") || strings.Contains(strings.ReplaceAll(string(raw), "\r\n", ""), "\n") {
		t.Fatalf("save or CRLF: %v %q", err, raw)
	}
}

func TestSlidesResizeOverflowAndSourceFallback(t *testing.T) {
	body := "# A wide title for a fixed slide\n\n" + strings.Repeat("A long paragraph that must fit on the logical canvas.\n\n", 48)
	a, _, tt := openTestSlides(t, "---\nmarp: true\nsize: '4:3'\n---\n\n"+body)
	box, ok := tt.Find("编辑当前幻灯片正文")
	if !ok || box.W/box.H < 1.32 || box.W/box.H > 1.35 {
		t.Fatalf("4:3 stage: %+v", box)
	}
	if _, ok = tt.Find("正文超出本页，请缩短内容或另起一页"); !ok {
		t.Fatalf("no overflow: %v", tt.Texts())
	}
	tt.SetSize(760, 580)
	tt.SetScale(1.5)
	tt.Frame()
	for _, label := range []string{"新增页", "页面", "版式", "属性", "备注", "播放"} {
		if control, ok := tt.Find(label); !ok || control.X+control.W > 751 {
			t.Fatalf("narrow toolbar clipped %s: %+v", label, control)
		}
	}
	narrow, ok := tt.Find("编辑当前幻灯片正文")
	if !ok || narrow.W >= box.W || narrow.W/narrow.H < 1.31 || narrow.W/narrow.H > 1.36 {
		t.Fatalf("scaled stage: wide=%+v narrow=%+v", box, narrow)
	}
	a.editDoc("---\nmarp: true\nheadingDivider: 2\n---\n\n# First\n\n## Second\n")
	tt.Frame()
	if !a.slides.source {
		t.Fatal("headingDivider did not fall back to source")
	}
}

func TestSlidesDragAndCancelInheritedStyleChange(t *testing.T) {
	a, _, tt := openTestSlides(t, "# One\n\n<!-- color: red -->\n\n---\n\n# Two\n")
	from, first := tt.Find("第 2 页")
	to, second := tt.Find("第 1 页")
	if !first || !second {
		t.Fatalf("page thumbnails unavailable: %v", tt.Texts())
	}
	sx, sy := from.X+from.W/2, from.Y+from.H/2
	x, y := to.X+to.W/2, to.Y+to.H/2
	tt.Press(sx, sy)
	tt.Move(sx+9, sy)
	tt.Move(x, y)
	tt.Release(x, y)
	tt.Frame()
	if a.slides.confirm == nil || !a.slides.confirm.open || !strings.HasPrefix(a.source, "# One") {
		t.Fatalf("drag should wait for confirmation: %q", a.source)
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !strings.HasPrefix(a.source, "# One") {
		t.Fatal("cancel changed the document")
	}
	a.moveSlide(2, 1, 0)
	tt.Frame()
	if err := tt.Click("继续"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	d, err := a.slidesDeck()
	if err != nil || d.Pages[0].Title != "Two" || d.Pages[0].Style["color"] != "" {
		t.Fatalf("move failed: %v %q", err, a.source)
	}
	a.slideUndo(false)
	if !strings.HasPrefix(a.source, "# One") {
		t.Fatal("move cannot be undone in one step")
	}
}

func TestSlidesSearchAndDiskConflict(t *testing.T) {
	a, path, _ := openTestSlides(t, slidesTestSource)
	a.query = "讨论验收"
	a.goToHit(0)
	if !a.slidesVisible() || a.slides.page != 1 {
		t.Fatal("search did not reveal the right slide")
	}
	a.goToSourceHit(0)
	if !a.slides.source || a.ed.SelectedText() != a.query {
		t.Fatal("source search did not select the original bytes")
	}
	const external = "# external\r\n"
	if err := os.WriteFile(path, []byte(external), 0o600); err != nil {
		t.Fatal(err)
	}
	const draft = "# draft\n"
	a.editDoc(draft)
	a.flushVisualSave()
	raw, err := os.ReadFile(path)
	if err != nil || string(raw) != external || !a.dirty || a.source != draft ||
		!errors.Is(a.visualSaveError, errFileChanged) {
		t.Fatalf("disk conflict changed the file or lost a draft: %v %q %q", err, raw, a.source)
	}
}

func TestSlidesThumbnailPreviewIsReadOnly(t *testing.T) {
	a, _, tt := openTestSlides(t, "# First\n\n---\n\n# Second\n\n[Link](https://example.invalid)\n")
	for _, index := range []int{1, 0, 1} {
		label := "第 1 页"
		if index == 1 {
			label = "第 2 页"
		}
		row, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing %s", label)
		}
		// Click within the picture, away from the gray card border and caption.
		x, y := row.X+24, row.Y+25
		tt.Move(x, y)
		if tt.Cursor() == ui.CursorText {
			t.Fatal("thumbnail text takes the I-beam cursor")
		}
		tt.ClickAt(x, y)
		tt.Frame()
		if a.slides.page != index {
			t.Fatalf("%s did not select by clicking the picture", label)
		}
	}
}

func TestSlidesBodyDraftPreservesHiddenComments(t *testing.T) {
	const original = "# 标题\n\n<!-- _header: '页眉' -->\n<!--\n_footer: '页脚'\n-->\n\n正文 <!-- 行内备注 -->续写。\n\n<!-- 演讲备注 -->\n\n" + "```html\n<!-- 示例代码 -->\n```\n"
	a, path, tt := openTestSlides(t, original)
	doubleClickSlideBody(t, tt)
	e := a.slides.draft.editor
	for _, hidden := range []string{"_header", "_footer", "行内备注", "演讲备注"} {
		if strings.Contains(e.Source(), hidden) {
			t.Fatalf("editable draft leaked %s: %q", hidden, e.Source())
		}
	}
	if !strings.Contains(e.Source(), "<!-- 示例代码 -->") {
		t.Fatal("literal Markdown code example was hidden")
	}
	i := strings.Index(e.Source(), "正文")
	e.Replace(i, i+len("正文"), "更新正文")
	changed := e.Source()
	e.Replace(0, len(changed), "# 临时替换整页\n")
	e.Undo()
	if e.Source() != changed {
		t.Fatal("draft undo failed")
	}
	if err := tt.Click("完成"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	expected := strings.Replace(original, "正文", "更新正文", 1)
	if a.source != expected {
		t.Fatalf("comment placement or source changed:\n%s", a.source)
	}
	a.flushVisualSave()
	onDisk, err := os.ReadFile(path)
	if err != nil || string(onDisk) != expected {
		t.Fatalf("saved comments did not survive: %v, %q", err, onDisk)
	}
	a.slideUndo(false)
	if a.source != original {
		t.Fatal("one undo didn't restore the original page")
	}
}

func TestSlidesUncoverHasVisibleCanvasOutline(t *testing.T) {
	_, _, tt := openTestSlides(t, "---\nmarp: true\ntheme: uncover\n---\n\n# Title\n")
	stage, ok := tt.Find("编辑当前幻灯片正文")
	if !ok {
		t.Fatal("missing slide stage")
	}
	img := tt.Image()
	x, y := int(stage.X), int(stage.Y+stage.H/2)
	outside := img.RGBAAt(x-4, y)
	inside := img.RGBAAt(x+4, y)
	outline := min(img.RGBAAt(x-1, y).R, img.RGBAAt(x, y).R)
	if int(outline)+20 >= min(int(outside.R), int(inside.R)) {
		t.Fatalf("canvas needs a visible outline: exterior=%v interior=%v outline red=%d", outside, inside, outline)
	}
}

func TestSlidesDoubleClickParagraphAndRestorePosition(t *testing.T) {
	const target = "第二段目标"
	a, _, tt := openTestSlides(t, "---\nmarp: true\ntheme: gaia\n---\n\n# 示例标题\n\n第一段内容\n\n<!-- 原稿备注 -->\n\n"+target+"\n\n"+strings.Repeat("需要滚动的后续段落。\n\n", 20)+"---\n\n# 第二页\n")
	tt.SetSize(900, 740)
	tt.Frame()
	tt.Frame()
	body, ok := tt.Find(target)
	if !ok {
		t.Fatalf("paragraph not rendered: %v", tt.Texts())
	}
	x, y := body.X+min(10, body.W/2), body.Y+body.H/2
	tt.ClickAt(x, y)
	tt.Advance(700 * time.Millisecond)
	if a.slides.draft != nil {
		t.Fatal("a single click opened the slide editor")
	}
	tt.ClickAt(x, y)
	tt.ClickAt(x, y)
	tt.Frame()
	draft := a.slides.draft
	if draft == nil {
		stage, _ := tt.Find("编辑当前幻灯片正文")
		t.Fatalf("double click did not open draft: text=%+v stage=%+v hits=%d", body, stage, len(a.slides.hits.visible))
	}
	if start := strings.Index(draft.editor.Source(), target); draft.editor.Caret() != start {
		t.Fatalf("clicked paragraph begins at %d, caret=%d", start, draft.editor.Caret())
	}
	tt.SetSize(1160, 740)
	tt.Frame()
	draft.editor.ScrollToOffset(draft.editor.Caret())
	tt.Frame()
	pos := draft.editor.ViewPosition()
	if pos.ScrollY <= 0 {
		t.Fatal("test did not scroll the editor")
	}
	if err := tt.Click("第 2 页"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.slides.page != 1 || a.slides.draft != nil {
		t.Fatal("switching pages did not close the previous edit")
	}
	if err := tt.Click("第 1 页"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if edited := a.slides.draft; edited == nil || edited.editor.ViewPosition() != pos {
		if edited == nil {
			t.Fatal("returning did not reopen previous edit")
		}
		t.Fatalf("want %+v, restored %+v", pos, edited.editor.ViewPosition())
	}
}

func TestSlidesFocusedCanvasKeyboardEdit(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		a, _, tt := openTestSlides(t, "# Title\n")
		if err := tt.Click("编辑当前幻灯片正文"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, key)
		if a.slides.draft == nil {
			t.Errorf("key %v did not open the focused slide editor", key)
		}
	}
}

func TestSlidesRailCommandsAndNewTitle(t *testing.T) {
	a, _, tt := openTestSlides(t, "# One\n\n---\n\n# Two\n")
	if err := tt.Click("第 1 页"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	if a.slides.page != 1 {
		t.Fatal("rail Down did not select next slide")
	}
	tt.Key(ui.Cmd, ui.KeyD)
	d, _ := a.slidesDeck()
	if len(d.Pages) != 3 || a.slides.page != 2 || d.Pages[2].Title != "Two" {
		t.Fatal("duplicate did not select the duplicated page")
	}
	tt.Key(ui.Alt, ui.KeyUp)
	if a.slides.page != 1 {
		t.Fatal("rail move did not follow the current slide")
	}
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.Frame()
	d, _ = a.slidesDeck()
	if len(d.Pages) != 4 || a.slides.page != 2 || a.slides.draft == nil ||
		a.slides.draft.editor.SelectedText() != "新建幻灯片" {
		t.Fatal("new slide did not select the title")
	}
	tt.Type("现场新页")
	if err := tt.Click("完成"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(a.source, "# 现场新页") {
		t.Fatalf("typing did not replace the title: %s", a.source)
	}
	tt.SetSize(720, 480)
	tt.Frame()
	if err := tt.Click("新增页"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.slides.draft == nil || a.slides.draft.editor.SelectedText() != "新建幻灯片" {
		t.Fatal("add icon in a narrow window did not open a new title")
	}
}

func TestSlidesNotesPropertiesAndDraftPreview(t *testing.T) {
	a, _, tt := openTestSlides(t, "# One\n\n---\n\n# Two\n")
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("%s: %v (%v)", label, err, tt.Texts())
		}
		tt.Frame()
	}
	click("备注")
	click("添加备注")
	tt.Type("演讲备注一")
	click("完成")
	if !strings.Contains(a.source, "<!--\n演讲备注一\n-->") || !tt.HasText("演讲备注一") {
		t.Fatalf("notes did not remain visible and save to source: %s", a.source)
	}
	click("收起备注")
	click("属性")
	if err := tt.ChooseMenuItem("整份演示", "页面比例", "4:3"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	click("属性")
	if err := tt.ChooseMenuItem("本页显示页码"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	d, _ := a.slidesDeck()
	if d.Size != "4:3" || d.Pages[0].Number != 1 || d.Pages[1].Number != 0 {
		t.Fatalf("properties scope: size %s page numbers %d/%d", d.Size, d.Pages[0].Number, d.Pages[1].Number)
	}
	doubleClickSlideBody(t, tt)
	original := a.source
	e := a.slides.draft.editor
	e.ReplaceAll("# 草稿标题\n\n" + strings.Repeat("这一段文字用于验证编辑时的真实排版超限。\n\n", 34))
	tt.Frame()
	tt.Frame()
	if !tt.HasText("正文超出本页，请缩短内容或另起一页") {
		t.Fatalf("no warning in draft: %v", tt.Texts())
	}
	click("预览整页")
	if a.source != original || !a.slides.previewDraft || !tt.HasText("草稿标题") {
		t.Fatal("preview committed or failed to show draft")
	}
	click("继续编辑")
	if a.slides.previewDraft || a.slides.draft.editor != e {
		t.Fatal("preview discarded editor state")
	}
	e.ReplaceAll("# 草稿标题\n")
	tt.Frame()
	tt.Frame()
	if tt.HasText("正文超出本页，请缩短内容或另起一页") {
		t.Fatal("overflow warning stayed after shrinking the draft")
	}
}

func TestSlidesPageContextMenuTargetsClickedThumbnail(t *testing.T) {
	a, _, tt := openTestSlides(t, "# One\n\n---\n\n# Two\n\n---\n\n# Three\n")
	choose := func(page, command string) {
		t.Helper()
		row, ok := tt.Find(page)
		if !ok {
			t.Fatalf("missing thumbnail %s", page)
		}
		tt.RightClickAt(row.X+24, row.Y+25)
		if err := tt.ChooseMenuItem(command); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	choose("第 2 页", "复制此页")
	d, err := a.slidesDeck()
	if err != nil || len(d.Pages) != 4 || d.Pages[0].Title != "One" || d.Pages[2].Title != "Two" || a.slides.page != 2 {
		t.Fatalf("did not duplicate the clicked page: %v %s", err, a.source)
	}
	choose("第 1 页", "删除此页")
	d, err = a.slidesDeck()
	if err != nil || len(d.Pages) != 3 || d.Pages[0].Title != "Two" || d.Pages[2].Title != "Three" {
		t.Fatalf("did not delete the clicked page: %v %s", err, a.source)
	}
	choose("第 2 页", "新增页")
	d, err = a.slidesDeck()
	if err != nil || len(d.Pages) != 4 || d.Pages[2].Title != "新建幻灯片" ||
		a.slides.page != 2 || a.slides.draft == nil {
		t.Fatalf("did not insert after the clicked page: %v %s", err, a.source)
	}
}

func TestSlidesColorDialogAcceptsInputAndPicker(t *testing.T) {
	a, _, tt := openTestSlides(t, "# One\n\n---\n\n# Two\n")
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("%s: %v; %v", label, err, tt.Texts())
		}
		tt.Frame()
	}
	open := func(label string) {
		t.Helper()
		click("属性")
		if err := tt.ChooseMenuItem(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	const original = "# One\n\n---\n\n# Two\n"
	open("本页背景颜色…")
	if !tt.Focused("背景颜色") {
		t.Fatalf("manual color input is not focused: %v", tt.Texts())
	}
	tt.Type("wrong-color")
	click("应用")
	if a.source != original || !tt.HasText("请输入十六进制颜色或 CSS 颜色名称") {
		t.Fatal("invalid color applied or did not get inline feedback")
	}
	click("背景颜色")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("#2463eb")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	d, err := a.slidesDeck()
	if err != nil || d.Pages[0].Style["backgroundColor"] != "#2463eb" || d.Pages[1].Style["backgroundColor"] != "" {
		t.Fatalf("manual input didn't set only the current slide: %v %q", err, a.source)
	}

	tt.SetSize(720, 480)
	tt.Frame()
	open("本页文字颜色…")
	click("选择颜色")
	red := "Red"
	if _, ok := tt.Find(red); !ok {
		red = "红色"
	}
	click(red)
	if a.slides.property.value != "#ef4444" || strings.Contains(a.source, "_color:") {
		t.Fatalf("picking a swatch did not update the draft only: %+v", a.slides.property)
	}
	click("应用")
	d, err = a.slidesDeck()
	if err != nil || d.Pages[0].Style["color"] != "#ef4444" || d.Pages[1].Style["color"] != "" {
		t.Fatalf("color picker didn't set only the current slide: %v %q", err, a.source)
	}
}

func TestSlidesPlaybackJumpAndOverview(t *testing.T) {
	a, _, tt := openTestSlides(t, "# One\n\n---\n\n# Two\n\n---\n\n# Three\n")
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	click("播放")
	click("显示播放操作")
	click("跳转页码")
	tt.Type("9")
	tt.Key(0, ui.KeyEnter)
	if a.slides.page != 0 || !tt.HasText("请输入 1 到 3 之间的页码") {
		t.Fatal("invalid page number changed playback")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("3")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.slides.page != 2 || a.slides.playback.jump {
		t.Fatal("page number did not jump to the requested slide")
	}
	tt.Key(0, ui.KeyO)
	tt.Frame()
	click("播放第 2 页")
	if a.slides.page != 1 || a.slides.playback.overview {
		t.Fatal("thumbnail did not jump to the requested slide")
	}
	tt.Key(0, ui.KeyO)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyEscape)
	if a.slides.page != 1 || !a.slides.presenting || a.slides.playback.overview {
		t.Fatal("Escape did not leave overview without changing slide")
	}
	tt.Key(0, ui.KeyG)
	tt.Key(0, ui.KeyEscape)
	if !a.slides.presenting || a.slides.playback.jump {
		t.Fatal("Escape in jump exited the presentation")
	}
	tt.Key(0, ui.KeyG)
	tt.Type("g3")
	tt.Key(0, ui.KeyEnter)
	if a.slides.page != 2 || a.slides.playback.jump {
		t.Fatal("the Windows shortcut character interfered with the page number")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.slides.presenting || a.slides.page != 2 {
		t.Fatal("exiting the presentation lost its current slide")
	}
}

func TestSlidesLayoutMenuAndLocalImage(t *testing.T) {
	const original = "# First\n\n<!-- speaker note -->\n\n---\n\n# Second\n"
	a, path, tt := openTestSlides(t, original)
	image := filepath.Join(filepath.Dir(path), "图片 #1.svg")
	if err := os.WriteFile(image, []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="25"><rect width="40" height="25" fill="#1296db"/></svg>`), 0600); err != nil {
		t.Fatal(err)
	}
	calls := 0
	old := openDialog
	openDialog = func(opts mygo.OpenDialogOptions) ([]string, error) {
		calls++
		if opts.DefaultPath != filepath.Dir(path) || opts.Multiple {
			return nil, errors.New("incorrect image dialog options")
		}
		return []string{image}, nil
	}
	t.Cleanup(func() { openDialog = old })
	choose := func(label string) {
		t.Helper()
		if err := tt.Click("版式"); err != nil {
			t.Fatal(err)
		}
		if err := tt.ChooseMenuItem(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	choose("左图右文")
	waitKanban(t, func() bool {
		a.mainMu.Lock()
		defer a.mainMu.Unlock()
		return !a.busy
	})
	tt.Frame()
	d, err := a.slidesDeck()
	if err != nil || calls != 1 || d.Pages[0].Layout(d.Theme) != slides.LayoutImageLeft || d.Pages[1].Background.URL != "" ||
		!strings.Contains(a.source, "![bg left:45%]") || !strings.Contains(a.source, "%23") {
		t.Fatalf("image preset: %v %s", err, a.source)
	}
	ref := d.Pages[0].Background.URL
	if got, err := slideImageLoader(filepath.Dir(path), 0)(ref); err != nil || got == nil {
		t.Fatalf("selected SVG failed to load: %v", err)
	}
	choose("右图左文")
	choose("整页背景")
	d, _ = a.slidesDeck()
	if calls != 1 || d.Pages[0].Layout(d.Theme) != slides.LayoutImageBackground || d.Pages[0].Background.URL != ref {
		t.Fatal("switching image presets did not reuse the image")
	}
	choose("普通正文")
	if strings.Contains(a.source, "![bg") || !strings.Contains(a.source, "<!-- speaker note -->") {
		t.Fatalf("normal layout damaged content: %s", a.source)
	}
	choose("封面")
	if a.slides.confirm == nil || !a.slides.confirm.open {
		t.Fatal("changing the deck theme needs explicit confirmation")
	}
	if err := tt.Click("切换主题并应用"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	d, err = a.slidesDeck()
	if err != nil || d.Theme != "gaia" || d.Pages[0].Layout(d.Theme) != slides.LayoutCover || d.Pages[1].Style["class"] != "" {
		t.Fatalf("cover preset: %v %s", err, a.source)
	}
	a.slideUndo(false)
	d, _ = a.slidesDeck()
	if d.Theme != "default" || d.Pages[0].Style["class"] != "" {
		t.Fatal("cover and theme change should undo together")
	}
}

func TestSlidesBodyEditorDrawsLocalImages(t *testing.T) {
	const title = "# Image slide\n\n"
	ink := color.RGBA{R: 226, G: 19, B: 157, A: 255}
	for _, tc := range []struct {
		name, markup string
		svg, fileURL bool
	}{
		{name: "relative PNG", markup: "caption"},
		{name: "relative SVG background", markup: "bg left:45%", svg: true},
		{name: "PNG file URL", markup: "caption", fileURL: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, path, tt := openTestSlides(t, title)
			dir := filepath.Dir(path)
			asset := filepath.Join(dir, "图片 #1.png")
			var data []byte
			if tc.svg {
				asset = filepath.Join(dir, "图片 #1.svg")
				data = []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="72" height="54"><rect width="72" height="54" fill="#e2139d"/></svg>`)
			} else {
				pixels := image.NewRGBA(image.Rect(0, 0, 72, 54))
				draw.Draw(pixels, pixels.Bounds(), image.NewUniform(ink), image.Point{}, draw.Src)
				var buf bytes.Buffer
				if err := png.Encode(&buf, pixels); err != nil {
					t.Fatal(err)
				}
				data = buf.Bytes()
			}
			if err := os.WriteFile(asset, data, 0600); err != nil {
				t.Fatal(err)
			}

			ref := slideImageReference(dir, asset)
			if tc.fileURL {
				local := filepath.ToSlash(asset)
				if !strings.HasPrefix(local, "/") {
					local = "/" + local
				}
				ref = (&url.URL{Scheme: "file", Path: local}).String()
			}
			source := title + "![" + tc.markup + "](" + ref + ")\n"
			if err := os.WriteFile(path, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			if !a.openPathNow(path) {
				t.Fatal("open slide with local image")
			}
			tt.Frame()
			stage, ok := tt.Find("编辑当前幻灯片正文")
			if !ok {
				t.Fatal("slide preview is unavailable")
			}
			hasImage := func() bool {
				pixels := tt.Image()
				for y := int(stage.Y); y < int(stage.Y+stage.H); y++ {
					for x := int(stage.X); x < int(stage.X+stage.W); x++ {
						if pixels.RGBAAt(x, y) == ink {
							return true
						}
					}
				}
				return false
			}
			deadline := time.Now().Add(2 * time.Second)
			for !hasImage() {
				if time.Now().After(deadline) {
					t.Fatal("local image did not render in slide preview")
				}
				time.Sleep(time.Millisecond)
				tt.Frame()
			}

			doubleClickSlideBody(t, tt)
			tt.Key(ui.Cmd, ui.KeyHome)
			tt.Frame()
			if a.slides.draft == nil || a.slides.previewDraft {
				t.Fatal("slide body editor did not open")
			}
			if !hasImage() {
				t.Errorf("local image did not render in slide body editor: %s", ref)
			}
			if err := tt.Click("完成"); err != nil {
				t.Fatal(err)
			}
			if a.source != source {
				t.Fatalf("entering and leaving the editor changed the slide Markdown: %q", a.source)
			}
		})
	}
}
