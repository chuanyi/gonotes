// Upstream: https://github.com/egoist/godraw
// Original godraw code: copyright and licensing rights remain with the
// upstream rights holders. See godraw/UPSTREAM.md for attribution and changes.

package app

import (
	"encoding/base64"
	"errors"
	"net/http"
	"strings"

	"go-notes-app/internal/whiteboard/godraw/doc"
	"go-notes-app/locales"
)

// SetAttachmentWriter lets the host persist newly inserted images.
func (a *App) SetAttachmentWriter(write func(string, []byte) (string, error), report func(string)) {
	a.writeAttachment, a.imageError = write, report
}

func (a *App) reportImageError(message string, err error) {
	if a.imageError != nil {
		a.imageError(message + "：" + err.Error())
	}
}

func (a *App) imageSource(mime string, data []byte) (string, error) {
	if a.writeAttachment != nil {
		return a.writeAttachment(mime, data)
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

// Clipboard data crosses documents and processes, so it carries image bytes.
func (a *App) copyImageAsset(asset *doc.Asset) (*doc.Asset, error) {
	if asset.Type != "image" || a.readAttachment == nil || strings.HasPrefix(asset.Src, "data:") || strings.Contains(asset.Src, "://") {
		return asset, nil
	}
	data, err := a.readAttachment(asset.Src)
	if err != nil {
		return nil, err
	}
	src := "data:" + http.DetectContentType(data) + ";base64," + base64.StdEncoding.EncodeToString(data)
	return asset.WithSource(src), nil
}

func (a *App) pasteImageAsset(asset *doc.Asset) (*doc.Asset, error) {
	if asset.Type != "image" || a.writeAttachment == nil || !strings.HasPrefix(asset.Src, "data:") {
		return asset, nil
	}
	media, encoded, ok := strings.Cut(asset.Src, ",")
	if !ok || !strings.HasSuffix(media, ";base64") || len(encoded) > base64.StdEncoding.EncodedLen(doc.MaxImageBytes) {
		return nil, errors.New(locales.WhiteboardInvalidImage())
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, err
	}
	src, err := a.writeAttachment(http.DetectContentType(data), data)
	if err != nil {
		return nil, err
	}
	return asset.WithSource(src), nil
}
