package mdoc

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"image"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestBitmapCacheEvictsLeastRecentByBytes(t *testing.T) {
	bmp := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 8, 8)))
	cache := bitmapCache[*ui.Bitmap]{budget: 2 * (6*8*8 + 257)}
	cache.store("a", bmp, bmp)
	cache.store("b", bmp, bmp)
	cache.load("a")
	cache.store("c", bmp, bmp)
	if _, ok := cache.load("b"); ok || cache.used > cache.budget || len(cache.entries) != 2 {
		t.Fatalf("failed to evict least recent entry: used=%d entries=%d", cache.used, len(cache.entries))
	}
	if _, ok := cache.load("a"); !ok {
		t.Fatal("hit did not update recency")
	}
}

func TestDocumentImageKeepsSizeWithBoundedPreview(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2048, 1536))); err != nil {
		t.Fatal(err)
	}
	src := "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
	got := LoadImage(src, "", ImageLayout{}, nil)
	if got == nil {
		t.Fatal("image did not load")
	}
	if w, h := got.Size(); w != 2048 || h != 1536 {
		t.Fatalf("logical size = %d×%d", w, h)
	}
	if w, h := got.Bitmap.Size(); w != 1024 || h != 768 {
		t.Fatalf("preview size = %d×%d", w, h)
	}
	if LoadImage(src, "", ImageLayout{}, nil) != got {
		t.Fatal("data URL did not reuse its cached preview")
	}
	layout := ImageLayout{Width: 320, Height: 180, MaxWidth: 720}
	small := LoadImage(src, "", layout, nil)
	if small == nil {
		t.Fatal("sized preview did not load")
	}
	if w, h := small.Size(); w != 2048 || h != 1536 {
		t.Fatalf("sized preview changed logical size to %d×%d", w, h)
	}
	if w, h := small.Bitmap.Size(); w != 480 || h != 360 {
		t.Fatalf("sized preview = %d×%d; want 480×360", w, h)
	}
	layout.MaxWidth = 730 // Same width bucket as 720.
	if LoadImage(src, "", layout, nil) != small {
		t.Fatal("small resize did not reuse its cached preview")
	}
	layout.Width = 90
	layout.Height = 68
	tiny := LoadImage(src, "", layout, nil)
	if tiny == nil {
		t.Fatal("thumbnail did not load")
	}
	if w, h := tiny.Bitmap.Size(); w != 136 || h != 102 {
		t.Fatalf("thumbnail = %d×%d; want 136×102", w, h)
	}
}

func TestLocalImageCacheUsesPathAndFileVersion(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	write := func(dir string, width int) {
		t.Helper()
		var buf bytes.Buffer
		if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, width, 5))); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "same.png")
		if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
		mark := time.Unix(int64(width), 0)
		if err := os.Chtimes(path, mark, mark); err != nil {
			t.Fatal(err)
		}
	}
	check := func(dir string, width int) {
		t.Helper()
		img := LoadImage("same.png", dir, ImageLayout{}, nil)
		if img == nil {
			t.Fatal("image did not load")
		}
		if w, _ := img.Size(); w != width {
			t.Fatalf("got width %d, want %d", w, width)
		}
	}
	write(a, 5)
	write(b, 10)
	check(a, 5)
	check(b, 10)
	write(a, 15)
	check(a, 15)
}

func TestJPEGPreviewRetainsEXIFOrientation(t *testing.T) {
	var plain bytes.Buffer
	if err := jpeg.Encode(&plain, image.NewRGBA(image.Rect(0, 0, 1200, 600)), nil); err != nil {
		t.Fatal(err)
	}
	// EXIF APP1 with a little-endian IFD containing Orientation=6.
	app1 := []byte{0xff, 0xe1, 0, 0, 'E', 'x', 'i', 'f', 0, 0,
		'I', 'I', 42, 0, 8, 0, 0, 0, 1, 0, 0x12, 1, 3, 0, 1, 0, 0, 0, 6, 0, 0, 0, 0, 0, 0, 0}
	binary.BigEndian.PutUint16(app1[2:], uint16(len(app1)-2))
	data := append([]byte{0xff, 0xd8}, app1...)
	img := decodeImageForLayout(append(data, plain.Bytes()[2:]...), ImageLayout{})
	if img == nil {
		t.Fatal("JPEG could not be decoded")
	}
	if w, h := img.Size(); w != 600 || h != 1200 {
		t.Fatalf("oriented logical size = %d×%d", w, h)
	}
	if w, h := img.Bitmap.Size(); w != 512 || h != 1024 {
		t.Fatalf("oriented preview size = %d×%d", w, h)
	}
}

func TestRemoteImageLoadsAndCaches(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_ = png.Encode(w, image.NewRGBA(image.Rect(0, 0, 2, 2)))
	}))
	defer srv.Close()

	done := make(chan struct{}, 1)
	if bmp := remoteBitmap(srv.URL, func() { done <- struct{}{} }); bmp != nil {
		t.Fatal("remote image was returned before it loaded")
	}
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("remote image did not finish loading")
	}
	bmp := remoteBitmap(srv.URL, nil)
	if bmp == nil {
		t.Fatal("remote image was not cached")
	}
	if w, h := bmp.Size(); w != 2 || h != 2 {
		t.Fatalf("remote image is %dx%d", w, h)
	}
}
