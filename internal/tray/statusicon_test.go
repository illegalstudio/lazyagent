//go:build !notray

package tray

import (
	"bytes"
	"image/color"
	"image/png"
	"testing"
)

func TestRenderStatusCapsule(t *testing.T) {
	originals := [][]byte{trayIcon}
	if trayCanvasSize == 64 {
		originals = [][]byte{trayIconLinuxDark, trayIconLinuxLight}
	}
	for _, original := range originals {
		cfg, err := png.DecodeConfig(bytes.NewReader(original))
		if err != nil || cfg.Width != trayCanvasSize || cfg.Height != trayCanvasSize {
			t.Fatalf("original icon: %dx%d, want %dx%d, error: %v", cfg.Width, cfg.Height, trayCanvasSize, trayCanvasSize, err)
		}
	}
	tests := []struct {
		name               string
		waiting, active    int
		leftRed, middleRed bool
		rightRed           bool
	}{
		{name: "all waiting", waiting: 3},
		{name: "all active", active: 3, leftRed: true, middleRed: true, rightRed: true},
		{name: "quarter active", waiting: 3, active: 1, leftRed: true},
		{name: "three quarters active", waiting: 1, active: 3, leftRed: true, middleRed: true},
		{name: "one active", waiting: 1000, active: 1, leftRed: true},
		{name: "one waiting", waiting: 1, active: 1000, leftRed: true, middleRed: true},
	}
	height := trayCanvasSize * 5 / 16
	top := (trayCanvasSize - height) / 2
	centerX, centerY := trayCanvasSize/2, top+height/2
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fill := capsuleActiveFill(trayCanvasSize, tt.waiting, tt.active)
			img, err := png.Decode(bytes.NewReader(renderStatusCapsule(trayCanvasSize, fill)))
			if err != nil {
				t.Fatal(err)
			}
			if img.Bounds().Dx() != trayCanvasSize || img.Bounds().Dy() != trayCanvasSize {
				t.Fatalf("unexpected canvas %v", img.Bounds())
			}
			// 检查上下留白, 确认胶囊加宽后高度保持不变.
			for _, y := range []int{top - 1, top + height} {
				if _, _, _, alpha := img.At(centerX, y).RGBA(); alpha != 0 {
					t.Errorf("expected transparent padding at (%d, %d)", centerX, y)
				}
			}
			for _, y := range []int{top, top + height - 1} {
				if _, _, _, alpha := img.At(centerX, y).RGBA(); alpha != 0xffff {
					t.Errorf("expected opaque capsule at (%d, %d)", centerX, y)
				}
			}
			// 取胶囊中心线上的左右端和中点, 验证状态变化只改变颜色和分界.
			for _, sample := range []struct {
				x   int
				red bool
			}{
				{0, tt.leftRed},
				{centerX, tt.middleRed},
				{trayCanvasSize - 1, tt.rightRed},
			} {
				pixel := color.NRGBAModel.Convert(img.At(sample.x, centerY)).(color.NRGBA)
				if pixel.A != 255 || (pixel.R > pixel.G) != sample.red {
					t.Errorf("pixel at x=%d: %v, want opaque, red=%v", sample.x, pixel, sample.red)
				}
			}
		})
	}
}
