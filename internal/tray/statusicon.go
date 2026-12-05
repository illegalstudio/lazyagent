//go:build !notray

package tray

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"time"

	"github.com/illegalstudio/lazyagent/internal/core"
	"github.com/wailsapp/wails/v3/pkg/application"
)

const capsuleSamples = 4

func watchTrayStatus(ctx context.Context, manager *core.SessionManager, tray *application.SystemTray, original func() []byte) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	// 定期检查时间窗口, 使最后一个会话过期时也能恢复原图标.
	lastFill := -1
	var lastOriginal []byte
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			waiting, active := manager.SessionActivityCounts()
			if waiting+active == 0 {
				icon := original()
				if lastFill >= 0 || !bytes.Equal(icon, lastOriginal) {
					tray.SetIcon(icon)
					lastOriginal = icon
					lastFill = -1
				}
				continue
			}
			fill := capsuleActiveFill(trayCanvasSize, waiting, active)
			if fill != lastFill {
				tray.SetIcon(renderStatusCapsule(trayCanvasSize, fill))
				lastFill = fill
			}
		}
	}
}

// capsuleActiveFill 返回红色区域的宽度, 单位为抗锯齿采样点.
func capsuleActiveFill(size, waiting, active int) int {
	width := size * capsuleSamples
	if active == 0 {
		return 0
	}
	if waiting == 0 {
		return width
	}
	fill := int(float64(width)*float64(active)/float64(waiting+active) + 0.5)
	// 混合状态为每种颜色保留至少一个源图像像素.
	return max(capsuleSamples, min(width-capsuleSamples, fill))
}

// renderStatusCapsule 绘制横向铺满原图画布、纵向居中的胶囊.
func renderStatusCapsule(size, fill int) []byte {
	width, height := size, size*5/16
	top := (size - height) / 2
	icon := image.NewNRGBA(image.Rect(0, 0, size, size))
	const samplesPerPixel = capsuleSamples * capsuleSamples
	radius := float64(height) / 2
	green := color.NRGBA{R: 35, G: 163, B: 101}
	red := color.NRGBA{R: 227, G: 70, B: 82}

	// 在每个像素内均匀采样, 平滑胶囊的圆角和红绿分界.
	for y := range height {
		for x := range width {
			covered, active := 0, 0
			for sy := range capsuleSamples {
				py := float64(y) + (float64(sy)+0.5)/capsuleSamples - radius
				for sx := range capsuleSamples {
					sampleX := x*capsuleSamples + sx
					px := (float64(sampleX) + 0.5) / capsuleSamples
					dx := max(radius-px, 0, px-(float64(width)-radius))
					if dx*dx+py*py <= radius*radius {
						covered++
						if sampleX < fill {
							active++
						}
					}
				}
			}
			if covered == 0 {
				continue
			}
			waiting := covered - active
			icon.SetNRGBA(x, top+y, color.NRGBA{
				R: uint8((int(red.R)*active + int(green.R)*waiting) / covered),
				G: uint8((int(red.G)*active + int(green.G)*waiting) / covered),
				B: uint8((int(red.B)*active + int(green.B)*waiting) / covered),
				A: uint8(255 * covered / samplesPerPixel),
			})
		}
	}
	var encoded bytes.Buffer
	_ = png.Encode(&encoded, icon)
	return encoded.Bytes()
}
