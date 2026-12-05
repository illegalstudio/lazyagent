//go:build !notray

package tray

import (
	"fmt"
	"log/slog"
	"os"
	"runtime"
	"time"

	"github.com/illegalstudio/lazyagent/internal/assets"
	"github.com/illegalstudio/lazyagent/internal/core"
	"github.com/illegalstudio/lazyagent/internal/demo"
	"github.com/illegalstudio/lazyagent/internal/version"
	"github.com/pkg/browser"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// runProvider returns the session provider for the GUI: fake data when
// demoMode is set, otherwise the live provider for agentMode. Demo must be
// decided HERE — SessionService.ServiceStartup only falls back to the demo
// provider when provider is nil, and 628cd84 made it unconditionally
// non-nil, silently killing `--gui --demo` for months.
func runProvider(demoMode bool, agentMode string) core.SessionProvider {
	if demoMode {
		return demo.Provider{}
	}
	cfg := core.LoadConfig()
	return core.BuildProvider(agentMode, cfg)
}

// Available reports whether tray support was compiled in.
func Available() bool { return true }

// Run starts the desktop app with its system tray integration.
func Run(demoMode bool, agentMode string) error {
	if !assets.HasFrontend() {
		return fmt.Errorf("frontend assets not found — run 'make build' to include the desktop app")
	}

	svc := &SessionService{demoMode: demoMode, provider: runProvider(demoMode, agentMode)}

	app := application.New(application.Options{
		Name:        "Lazyagent",
		Description: "Coding agent session monitor",
		Linux: application.LinuxOptions{
			ProgramName: "lazyagent",
		},
		Mac: application.MacOptions{
			ActivationPolicy: application.ActivationPolicyAccessory,
		},
		Assets: application.AssetOptions{
			Handler: application.BundledAssetFileServer(assets.Frontend),
		},
		Services: []application.Service{
			application.NewService(svc),
		},
		Logger: slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn})),
	})

	svc.app = app

	// System tray
	tray := app.SystemTray.New()
	originalTrayIcon := configurePlatformTray(app, tray)
	if originalTrayIcon != nil {
		app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
			watchTrayStatus(app.Context(), svc.manager, tray, originalTrayIcon)
		})
	}
	tooltip := "Lazyagent"
	if version.Version != "dev" {
		tooltip += " v" + version.Version
	}
	tray.SetTooltip(tooltip)

	// The attached panel can take keyboard focus on the current Space without
	// activating Lazyagent or its detached desktop window.
	panelWindow := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:            "main",
		Title:           "lazyagent",
		Width:           380,
		Height:          520,
		Frameless:       true,
		AlwaysOnTop:     true,
		Hidden:          true,
		DisableResize:   false,
		HideOnFocusLost: runtime.GOOS != "darwin",
		BackgroundType:  application.BackgroundTypeTranslucent,
		Mac: application.MacWindow{
			TitleBar: application.MacTitleBar{
				AppearsTransparent: true,
				Hide:               true,
			},
			Backdrop:    application.MacBackdropTranslucent,
			WindowLevel: application.MacWindowLevelFloating,
			WindowClass: application.MacWindowClassPanel,
			PanelPreferences: application.MacPanelPreferences{
				NonActivating: true,
			},
			CollectionBehavior: application.MacWindowCollectionBehaviorCanJoinAllSpaces |
				application.MacWindowCollectionBehaviorFullScreenAuxiliary,
		},
		URL: "/",
	})
	if runtime.GOOS == "darwin" {
		panelWindow.OnWindowEvent(events.Common.WindowLostFocus, func(*application.WindowEvent) {
			// AppKit can take focus away before delivering the status item click.
			// Keep the panel visible long enough for that click to toggle it off.
			time.AfterFunc(250*time.Millisecond, func() {
				application.InvokeSync(func() {
					if panelWindow.IsVisible() && !panelWindow.IsFocused() {
						panelWindow.Hide()
					}
				})
			})
		})
	}

	// Detached window (normal window, hidden at startup)
	detachedWindow := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:           "detached",
		Title:          "lazyagent",
		Width:          800,
		Height:         600,
		Hidden:         true,
		DisableResize:  false,
		BackgroundType: application.BackgroundTypeTranslucent,
		Mac: application.MacWindow{
			Backdrop: application.MacBackdropTranslucent,
			CollectionBehavior: application.MacWindowCollectionBehaviorMoveToActiveSpace |
				application.MacWindowCollectionBehaviorFullScreenPrimary,
		},
		URL: "/",
	})

	// Intercept detached window close: hide instead and switch back to panel mode.
	detachedWindow.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		if svc.IsDetached() {
			event.Cancel()
			svc.Attach()
		}
	})

	svc.panelWindow = panelWindow
	svc.detachedWindow = detachedWindow

	tray.AttachWindow(panelWindow).WindowOffset(5)

	// Override tray click: if detached, toggle the detached window visibility.
	tray.OnClick(func() {
		if svc.IsDetached() {
			if svc.detachedWindow.IsVisible() && svc.detachedWindow.IsFocused() {
				svc.detachedWindow.Hide()
			} else {
				svc.detachedWindow.Show().Focus()
			}
		} else {
			tray.ToggleWindow()
		}
	})

	// Context menu
	menu := app.NewMenu()
	menu.Add("Show Panel").OnClick(func(ctx *application.Context) {
		if svc.IsDetached() {
			svc.detachedWindow.Show().Focus()
		} else {
			tray.ShowWindow()
		}
	})
	menu.Add("Refresh Now").OnClick(func(ctx *application.Context) {
		_ = svc.manager.Reload()
		svc.emitUpdate()
	})
	menu.AddSeparator()
	menu.Add("⭐ Star on GitHub").OnClick(func(ctx *application.Context) {
		_ = browser.OpenURL("https://github.com/illegalstudio/lazyagent")
	})
	menu.Add("Quit lazyagent").OnClick(func(ctx *application.Context) {
		// Wails v3 alpha's macOS shutdown can deadlock after the Cocoa event
		// loop stops: the main goroutine blocks in an InvokeSync main-thread
		// dispatch that the torn-down run loop never services, leaving an
		// orphaned process with a dead, non-responsive tray icon. Start this
		// watchdog BEFORE app.Quit(): on the deadlock path app.Quit() itself
		// never returns (it blocks waiting for [NSApp terminate]), so code
		// placed after it would never run. A clean quit exits the process well
		// under this deadline; otherwise we force termination so the icon
		// always goes away.
		quitWithWatchdog(app)
	})
	tray.SetMenu(menu)

	return app.Run()
}
