package mdoc

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"weak"

	"github.com/egoist/mygo/ui"
	"golang.org/x/image/draw"
)

const (
	maxImageBytes  = 20 << 20
	maxImagePixels = 32 << 20
	maxImageSide   = 1024
)

// DocumentImage keeps the logical size independent of the display bitmap.
// HTML sizing and the aspect ratio still use the original dimensions.
type DocumentImage struct {
	*ui.Bitmap
	width, height int
}

func (img *DocumentImage) Size() (int, int) { return img.width, img.height }

// ImageLayout specifies the same DIP box the renderer uses, independently
// of the number of pixels retained in the preview.
type ImageLayout struct {
	Width, Height, Zoom, MaxWidth float32
}

func (l ImageLayout) Size(w, h float32) (float32, float32) {
	switch {
	case l.Width > 0 && l.Height > 0:
		w, h = l.Width, l.Height
	case l.Width > 0:
		w, h = l.Width, h*l.Width/w
	case l.Height > 0:
		w, h = w*l.Height/h, l.Height
	}
	if l.Zoom > 0 {
		w, h = w*l.Zoom, h*l.Zoom
	}
	if l.MaxWidth > 0 && w > l.MaxWidth {
		w, h = l.MaxWidth, h*l.MaxWidth/w
	}
	return w, h
}

func (l ImageLayout) previewLayout() ImageLayout {
	// Bucket small window resizes so they can reuse the same preview.
	l.MaxWidth = float32(math.Ceil(float64(l.MaxWidth)/64) * 64)
	return l
}

func (l ImageLayout) previewSide(w, h int, orientation int) int {
	if orientation >= 5 {
		w, h = h, w
	}
	dw, dh := l.Size(float32(w), float32(h))
	// Allow headroom above the DIP size for filtering and display scaling.
	// This is a raster budget; it does not change the layout dimensions.
	scale := max(float64(dw)/float64(w), float64(dh)/float64(h))
	pixels := math.Ceil(float64(max(w, h)) * scale * 1.5)
	if math.IsNaN(pixels) || pixels > maxImageSide {
		return maxImageSide
	}
	return max(1, int(pixels))
}

var documentImages = bitmapCache[*DocumentImage]{budget: 7 << 20}

func cacheImage(key string, img *DocumentImage) {
	var bmp *ui.Bitmap
	if img != nil {
		bmp = img.Bitmap
	}
	documentImages.store(key, img, bmp)
}

func readImageBytes(r io.Reader) []byte {
	data, err := io.ReadAll(io.LimitReader(r, maxImageBytes+1))
	if err != nil || len(data) > maxImageBytes {
		return nil
	}
	return data
}

func readImage(r io.Reader, layout ImageLayout) *DocumentImage {
	return decodeImageForLayout(readImageBytes(r), layout)
}

func decodeImageForLayout(data []byte, layout ImageLayout) *DocumentImage {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxImagePixels/cfg.Height {
		return nil
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	if w <= 0 || h <= 0 || w > maxImagePixels/h {
		return nil
	}
	orientation := jpegOrientation(data)
	if side, target := max(w, h), layout.previewSide(w, h, orientation); side > target {
		preview := image.NewRGBA(image.Rect(0, 0, max(1, w*target/side), max(1, h*target/side)))
		draw.ApproxBiLinear.Scale(preview, preview.Bounds(), src, src.Bounds(), draw.Src, nil)
		src = preview
	}
	if orientation > 1 {
		src = orientImage(src, orientation)
		if orientation >= 5 {
			w, h = h, w
		}
	}
	return &DocumentImage{ui.NewBitmap(src), w, h}
}

func isRemoteImage(src string) bool {
	return strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://")
}

var remoteLoads = struct {
	sync.Mutex
	pending map[string][]func()
}{pending: make(map[string][]func())}

var imageClient = &http.Client{Timeout: 15 * time.Second}

// A displayed bitmap may outlive its LRU entry. Reuse it on relayout rather
// than starting another fetch, without retaining its pixels in this index.
type remoteImageRef struct {
	bitmap        weak.Pointer[ui.Bitmap]
	width, height int
}

var displayedRemote = bitmapCache[remoteImageRef]{budget: 256 << 10}

func remoteBitmap(src string, done func()) *DocumentImage {
	if len(src) > 8192 {
		return nil
	}
	key := "url:" + src
	remoteLoads.Lock()
	defer remoteLoads.Unlock()
	if img, ok := documentImages.load(key); ok {
		return img
	}
	if ref, ok := displayedRemote.load(key); ok {
		if bmp := ref.bitmap.Value(); bmp != nil {
			return &DocumentImage{bmp, ref.width, ref.height}
		}
	}
	if callbacks, pending := remoteLoads.pending[key]; pending {
		if done != nil && len(callbacks) < 16 {
			remoteLoads.pending[key] = append(callbacks, done)
		}
		return nil
	}
	if len(remoteLoads.pending) >= 2 {
		// A view that could not start loading can retry after a slot frees.
		if done != nil {
			for active, callbacks := range remoteLoads.pending {
				if len(callbacks) < 16 {
					remoteLoads.pending[active] = append(callbacks, done)
					break
				}
			}
		}
		return nil
	}
	remoteLoads.pending[key] = nil
	if done != nil {
		remoteLoads.pending[key] = []func(){done}
	}
	go func() {
		var img *DocumentImage
		if resp, err := imageClient.Get(src); err == nil {
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				img = readImage(resp.Body, ImageLayout{})
			}
			resp.Body.Close()
		}
		remoteLoads.Lock()
		cacheImage(key, img)
		if img != nil {
			displayedRemote.store(key, remoteImageRef{weak.Make(img.Bitmap), img.width, img.height}, nil)
		}
		callbacks := remoteLoads.pending[key]
		delete(remoteLoads.pending, key)
		remoteLoads.Unlock()
		for _, callback := range callbacks {
			callback()
		}
	}()
	return nil
}

func resolveImagePath(src, base string) string {
	src = strings.TrimSpace(src)
	if src == "" || isRemoteImage(src) || strings.HasPrefix(src, "data:") {
		return ""
	}
	if local, ok := strings.CutPrefix(src, "file://"); ok {
		src = local
		// Accept file URLs generated by Slides for attachments on another drive
		// or network share, as well as the older file://C:/path form.
		if filepath.VolumeName(local) == "" {
			file, err := url.Parse("file://" + local)
			if err != nil {
				return ""
			}
			local := file.Path
			if file.Host != "" && !strings.EqualFold(file.Host, "localhost") {
				local = "//" + file.Host + local
			} else if strings.HasPrefix(local, "/") && filepath.VolumeName(local[1:]) != "" {
				local = local[1:]
			}
			return filepath.FromSlash(local)
		}
	}
	if unescaped, err := url.PathUnescape(src); err == nil {
		src = unescaped
	}
	if !filepath.IsAbs(src) {
		src = filepath.Join(base, src)
	}
	return src
}

func loadBitmap(path string, layout ImageLayout) *DocumentImage {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil
	}
	st, err := os.Stat(path)
	if err != nil || !st.Mode().IsRegular() || st.Size() > maxImageBytes {
		return nil
	}
	key := fmt.Sprintf("file:%s\x00%d\x00%d\x00%v", path, st.ModTime().UnixNano(), st.Size(), layout)
	if img, ok := documentImages.load(key); ok {
		return img
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	data := readImageBytes(f)
	img := decodeImageForLayout(data, layout)
	if img == nil && data != nil && strings.EqualFold(filepath.Ext(path), ".svg") {
		img = decodeSVGForLayout(data, layout)
	}
	cacheImage(key, img)
	return img
}

func decodeSVGForLayout(data []byte, layout ImageLayout) *DocumentImage {
	svg, err := ui.ParseSVG(data)
	if err != nil {
		return nil
	}
	w, h := svg.Size()
	if !(w > 0 && h > 0) || float64(max(w, h)) > math.MaxInt32 {
		return nil
	}
	width, height := max(1, int(math.Round(float64(w)))), max(1, int(math.Round(float64(h))))
	side := layout.previewSide(width, height, 1)
	scale := float64(side) / float64(max(width, height))
	pw, ph := max(1, int(float64(width)*scale)), max(1, int(float64(height)*scale))
	return &DocumentImage{ui.NewBitmap(svg.Image(pw, ph, nil)), width, height}
}

// LoadImage returns the image of a local file, data URL or remote URL. A
// remote fetch returns nil until it completes, then calls onLoad off the UI thread.
func LoadImage(src, baseDir string, layout ImageLayout, onLoad func()) *DocumentImage {
	src = strings.TrimSpace(src)
	layout = layout.previewLayout()
	switch {
	case src == "":
		return nil
	case isRemoteImage(src):
		return remoteBitmap(src, onLoad)
	case strings.HasPrefix(src, "data:"):
		return dataBitmap(src, layout)
	}
	path := resolveImagePath(src, baseDir)
	if path == "" {
		return nil
	}
	return loadBitmap(path, layout)
}

func dataBitmap(src string, layout ImageLayout) *DocumentImage {
	comma := strings.IndexByte(src, ',')
	if comma < 0 || comma > 256 || !strings.Contains(src[:comma], ";base64") ||
		len(src)-comma-1 > base64.StdEncoding.EncodedLen(maxImageBytes) {
		return nil
	}
	key := fmt.Sprintf("data:%x:%v", sha256.Sum256([]byte(src)), layout)
	if img, ok := documentImages.load(key); ok {
		return img
	}
	img := readImage(base64.NewDecoder(base64.StdEncoding, strings.NewReader(strings.TrimSpace(src[comma+1:]))), layout)
	cacheImage(key, img)
	return img
}
