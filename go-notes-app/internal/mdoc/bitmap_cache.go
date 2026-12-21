package mdoc

import (
	"container/list"
	"sync"

	"github.com/egoist/mygo/ui"
)

// bitmapCache accounts for retained keys, RGBA pixels and the full pyramid
// of downsampled levels MyGo can build during drawing. Native textures and
// bitmaps still being displayed are owned by the renderer and editor.
type bitmapCache[T any] struct {
	mu           sync.Mutex
	budget, used int64
	entries      map[string]*list.Element
	order        list.List
}

type cachedBitmap[T any] struct {
	key   string
	value T
	bytes int64
}

func (c *bitmapCache[T]) load(key string) (T, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el := c.entries[key]; el != nil {
		c.order.MoveToFront(el)
		return el.Value.(cachedBitmap[T]).value, true
	}
	var zero T
	return zero, false
}

func (c *bitmapCache[T]) store(key string, value T, bmp *ui.Bitmap) {
	cost := int64(len(key)) + 256
	if bmp != nil {
		w, h := bmp.Size()
		cost += 6 * int64(w) * int64(h)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if el := c.entries[key]; el != nil {
		c.remove(el)
	}
	if cost > c.budget {
		return
	}
	for c.used+cost > c.budget || c.order.Len() >= 256 {
		c.remove(c.order.Back())
	}
	if c.entries == nil {
		c.entries = make(map[string]*list.Element)
	}
	c.entries[key] = c.order.PushFront(cachedBitmap[T]{key, value, cost})
	c.used += cost
}

func (c *bitmapCache[T]) remove(el *list.Element) {
	entry := el.Value.(cachedBitmap[T])
	delete(c.entries, entry.key)
	c.used -= entry.bytes
	c.order.Remove(el)
}
