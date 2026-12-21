package kanban

import "testing"

func TestBoardEditsPreserveMarkdown(t *testing.T) {
	src := "# 发布 ###\n\n## 待办\n- **同名**  \n+ **同名**\n\n## 进行中\n3. [x] 三\n9. 九\n\n## 完成"
	board, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	moved := "# 发布 ###\n\n## 待办\n- **同名**  \n\n## 进行中\n3. [x] 三\n9. 九\n\n## 完成\n+ **同名**"
	for _, test := range []struct{ name, got, want string }{
		{"card", board.MoveCard(0, 1, 2, 0), moved},
		{"column", board.MoveColumn(2, 0), "# 发布 ###\n\n## 完成\n## 待办\n- **同名**  \n+ **同名**\n\n## 进行中\n3. [x] 三\n9. 九\n"},
		{"rename", board.Rename(board.Title, "新标题"), "# 新标题 ###" + src[len("# 发布 ###"):]},
		{"noop", board.MoveCard(0, 0, 0, 1), src},
	} {
		t.Run(test.name, func(t *testing.T) {
			if test.got != test.want {
				t.Fatalf("got %q, want %q", test.got, test.want)
			}
			if _, err := Parse(test.got); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestBoardRejectsUnsupportedMarkdown(t *testing.T) {
	for _, source := range []string{
		"", "标题\n===", "# 标题\n\n- 卡片", "# 标题\n\n## 列\n* 卡片",
		"# 标题\n\n## 列\n- 卡片\n  - 子卡片", "# 标题\n\n## 列\n- 卡片\n续行",
		"# 标题\n\n## 列\n[链接]: https://example.org", "# 标题\n\n## 列\n~~~\n## 围栏内\n~~~",
	} {
		if _, err := Parse(source); err == nil {
			t.Errorf("accepted unsupported source %q", source)
		}
	}
}

func TestBoardMoveAcrossMarkerStyles(t *testing.T) {
	board, err := Parse("# Board\n\n## Numbers\n4. First\n9. Second\n\n## Bullets\n- One\n+ Two\n")
	if err != nil {
		t.Fatal(err)
	}
	for _, src := range []string{
		board.MoveCard(0, 1, 1, 1),
		board.MoveCard(0, 1, 1, 2),
		board.MoveCard(1, 1, 0, 1),
		board.AddCard(0, "Ten"),
	} {
		changed, err := Parse(src)
		if err != nil {
			t.Fatalf("%v with source %q", err, src)
		}
		if len(changed.Columns[0].Cards)+len(changed.Columns[1].Cards) < 4 {
			t.Fatalf("lost cards in %q", src)
		}
	}
}
