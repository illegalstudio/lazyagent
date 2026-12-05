//go:build !notray

package tray

import (
	"os/exec"
	"runtime"
	"slices"
	"strings"
)

func terminalProcess(argv []string) *exec.Cmd {
	cmd := exec.Command(argv[0], argv[1:]...)
	if runtime.GOOS == "linux" {
		// 新窗口不应绑定到启动 Lazyagent 的 GNOME Terminal 窗口, 它可能已关闭.
		cmd.Env = slices.DeleteFunc(cmd.Environ(), func(entry string) bool {
			return strings.HasPrefix(entry, "GNOME_TERMINAL_SCREEN=") ||
				strings.HasPrefix(entry, "GNOME_TERMINAL_SERVICE=")
		})
	}
	return cmd
}

// quotedJoin shell-quotes every argv element and joins them with spaces.
func quotedJoin(argv []string) string {
	parts := make([]string, len(argv))
	for i, a := range argv {
		parts[i] = shellQuote(a)
	}
	return strings.Join(parts, " ")
}
