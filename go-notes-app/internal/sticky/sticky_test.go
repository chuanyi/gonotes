package sticky

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestCollectionRoundTripAndTags(t *testing.T) {
	created := time.Date(2026, 3, 19, 18, 41, 23, 147588400, time.Local)
	m := NewMetadata(created, "https://example.com/#source")
	body := "\n# 标题\n多行 #中文/二级/三级 #另一个 #中文/二级/三级\n`#行内代码` [链接](https://example.com/#地址)\n\n~~~md\n#围栏\n~~~\n\n    #缩进代码\n\n" + end + "\n" + escape + "\n结尾\n\n"
	source, added, err := Append(Template, Collection{}, m, body)
	if err != nil || !added {
		t.Fatalf("append failed: %v", err)
	}
	if header := `<!-- gonotes-sticky {"created":"2026-03-19 18:41:23","source":"https://example.com/#source"} -->`; !strings.Contains(source, header) {
		t.Fatalf("serialized metadata missing: %s", source)
	}
	next := NewMetadata(created.Add(time.Second), "")
	source += "\n" + Encode(next, "# 后续标题\n\n#独立")
	for _, sample := range []string{source, strings.ReplaceAll(source, "\n", "\r\n")} {
		c, err := Parse(sample)
		if err != nil {
			t.Fatal(err)
		}
		note, ok := c.Find(m.ID())
		if !ok || note.Body != body || note.Created != m.Created || note.Source != m.Source {
			t.Fatalf("round trip: %#v", note)
		}
		if !slices.Equal(note.Tags, []string{"中文/二级/三级", "另一个"}) {
			t.Fatalf("tags: %v", note.Tags)
		}
		if !note.HasTag("中文") || !note.HasTag("中文/二级") || note.HasTag("中文/二") {
			t.Fatal("incorrect tag hierarchy matching")
		}
		parent := c.TagTree()[0]
		if parent.Path != "中文" || parent.Children[0].Children[0].Path != "中文/二级/三级" {
			t.Fatalf("tag tree: %#v", parent)
		}
		offset := strings.Index(sample, "结尾")
		if n, ok := c.At(offset); !ok || n.ID != m.ID() {
			t.Fatalf("lookup offset: %v %v", n.ID, ok)
		}
		if next, added, err := Append(sample, c, NewMetadata(created.Add(time.Millisecond), m.Source), body); err != nil || added || next != sample {
			t.Fatalf("duplicate was rewritten: %v", err)
		}
		if next, added, err := Append(sample, c, m, "不同内容"); !errors.Is(err, ErrCreatedConflict) || added || next != sample {
			t.Fatalf("same-second conflict was not rejected: %v", err)
		}
	}
	if _, err := Parse(source + Encode(m, "重复")); err == nil {
		t.Fatal("accepted a duplicate creation time")
	}
	if _, err := Parse(strings.TrimSuffix(source, end+"\n")); err == nil {
		t.Fatal("accepted an unterminated record")
	}
	for _, invalid := range []string{"2026-11-29T21:54:33.1475884+08:00", "2026-03-19 18:41:23.1", "2026-02-30 18:41:23", ""} {
		if _, err := Parse(strings.Replace(source, m.Created, invalid, 1)); err == nil {
			t.Errorf("accepted invalid creation time %q", invalid)
		}
	}
	c, _ := Parse(source)
	note, _ := c.Find(m.ID())
	if got := note.BodyOffset(source, strings.Index(source, "结尾")); got != strings.Index(body, "结尾") {
		t.Fatalf("decoded offset = %d, want %d", got, strings.Index(body, "结尾"))
	}
}
