//go:build !notray && linux

package tray

import (
	"sync/atomic"

	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/pkg/application"
)

const trayCanvasSize = 64

// configurePlatformTray 保留 Linux 原有的明暗图标, 并让状态刷新统一更新托盘.
func configurePlatformTray(app *application.App, tray *application.SystemTray) func() []byte {
	tray.SetLabel("Lazyagent")
	var darkPanel atomic.Bool
	darkPanel.Store(linuxPanelIsDark())
	original := func() []byte {
		if darkPanel.Load() {
			return trayIconLinuxDark
		}
		return trayIconLinuxLight
	}
	tray.SetIcon(original())

	// Wails 无法在没有会话总线时初始化 StatusNotifierItem.
	if _, err := dbus.SessionBus(); err != nil {
		return nil
	}
	go watchLinuxColorScheme(app.Context(), darkPanel.Store)
	return original
}

func linuxPanelIsDark() bool {
	if dark, ok := portalPrefersDark(); ok {
		return dark
	}
	// Portal unavailable: Linux bars are typically dark.
	return true
}
