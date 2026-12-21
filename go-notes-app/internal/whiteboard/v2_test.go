package whiteboard

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go-notes-app/internal/whiteboard/godraw/doc"
)

func sampleV2(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("testdata/release-v2.whiteboard.md")
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestV2SourceChanges(t *testing.T) {
	original := strings.ReplaceAll(sampleV2(t), "\n", "\r\n")
	original += "\r\n" + "~~~markdown\r\n### box @fake\r\n~~~\r\n"
	d, source, err := Read(strings.NewReader(original))
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Pages) != 2 || len(d.Shapes) != 4 || len(d.Bindings) != 2 {
		t.Fatalf("unexpected canvas: %d pages, %d shapes, %d bindings", len(d.Pages), len(d.Shapes), len(d.Bindings))
	}
	var out strings.Builder
	if err := Write(&out, d, source); err != nil || out.String() != original {
		t.Fatalf("unmodified source changed: %v", err)
	}
	before := d.Shapes["shape:review"]
	moved := before.Moved()
	moved.X, moved.Y = 12.5, -42
	d.Shapes[moved.ID] = moved
	out.Reset()
	if err := Write(&out, d, source); err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(original, "- at: 0,0", "- at: 12.5,-42", 1)
	if out.String() != want {
		t.Fatalf("drag should edit just at:\n%s", out.String())
	}
	added := doc.NewShape("shape:Added1", doc.TypeGeo)
	added.Parent, added.Index = moved.Parent, doc.IndexBetween("", moved.Index)
	d.Shapes[added.ID] = added
	out.Reset()
	if err := Write(&out, d, source); err != nil {
		t.Fatal(err)
	}
	next, _, err := Read(strings.NewReader(out.String()))
	if err != nil {
		t.Fatalf("cannot read structural edit: %v\n%s", err, out.String())
	}
	if next.Shapes[added.ID].Parent != moved.Parent || !(next.Shapes[added.ID].Index < next.Shapes[moved.ID].Index) ||
		!strings.Contains(out.String(), "### box @fake") || !strings.Contains(out.String(), "这份") {
		t.Fatalf("insertion lost ordering or free Markdown:\n%s", out.String())
	}
}

func TestV2Validation(t *testing.T) {
	original := sampleV2(t)
	for _, tc := range []struct{ old, next, want string }{
		{"@deploy.w", "@retro-note", "same page"},
		{"- color: blue", "- color: blue\n- color: green", "duplicate property"},
		{"- color: blue", "- colour: blue", "colour"},
		{"- at: 0,0", "- at: NaN,0", "comma-separated"},
		{"### box @deploy", "### box @review", "duplicate ID"},
		{"- from: @review.e", "- from: @review(1,0.25)", ""},
	} {
		t.Run(tc.next, func(t *testing.T) {
			_, _, err := Read(strings.NewReader(strings.Replace(original, tc.old, tc.next, 1)))
			if tc.want == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
		})
	}
}

func TestReadRejectsUnsupportedWhiteboardVersion(t *testing.T) {
	source := strings.Replace(sampleV2(t), headerV2, "<!-- whiteboard:1 -->", 1)
	drawing, parsed, err := Read(strings.NewReader(source))
	if drawing != nil || parsed != nil || err == nil || !strings.Contains(err.Error(), "whiteboard line 1: expected "+headerV2) {
		t.Fatalf("unsupported whiteboard version did not report the expected header: %v", err)
	}
}

func TestV2Attachments(t *testing.T) {
	root := t.TempDir()
	board := filepath.Join(root, "pages", "diagram.whiteboard.md")
	img := filepath.Join(root, "image.png")
	f, err := os.Create(img)
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(f, image.NewRGBA(image.Rect(0, 0, 2, 3)))
	if closeErr := f.Close(); err != nil || closeErr != nil {
		t.Fatalf("image: %v %v", err, closeErr)
	}
	if _, err = ReadAttachment(board, root, "../../image.png"); err == nil {
		t.Fatal("attachment escaped workspace")
	}
	data, err := ReadAttachment(board, root, "../image.png")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width != 2 || cfg.Height != 3 {
		t.Fatalf("unexpected attachment: %v, %v", cfg, err)
	}
}
