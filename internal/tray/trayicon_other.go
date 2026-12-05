//go:build !notray && !linux

package tray

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const trayCanvasSize = 44

func configurePlatformTray(app *application.App, tray *application.SystemTray) func() []byte {
	// 当前 Wails 的 macOS 模板标记会保留到后续更新, 因此原图和胶囊均使用普通图标.
	tray.SetIcon(trayIcon)
	if runtime.GOOS != "darwin" {
		return func() []byte { return trayIcon }
	}
	source, err := png.Decode(bytes.NewReader(trayIcon))
	if err != nil {
		return func() []byte { return trayIcon }
	}
	lightGlyph := image.NewNRGBA(source.Bounds())
	for y := range source.Bounds().Dy() {
		for x := range source.Bounds().Dx() {
			_, _, _, alpha := source.At(x, y).RGBA()
			lightGlyph.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: uint8(alpha >> 8)})
		}
	}
	var encoded bytes.Buffer
	_ = png.Encode(&encoded, lightGlyph)
	return func() []byte {
		if app.Env.IsDarkMode() {
			return encoded.Bytes()
		}
		return trayIcon
	}
}
