//go:build !notray && linux

package tray

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/illegalstudio/lazyagent/internal/core"
)

func lookupOnly(names ...string) terminalPathLookup {
	available := make(map[string]bool, len(names))
	for _, name := range names {
		available[name] = true
	}
	return func(name string) (string, error) {
		if available[name] {
			return "/usr/bin/" + name, nil
		}
		return "", errors.New("not found")
	}
}

func TestLinuxTerminalCommandPrefersDesktopDefault(t *testing.T) {
	got := linuxTerminalCommand("terminal", "/tmp/pro j", []string{"codex", "resume", "abc"}, lookupOnly("xdg-terminal-exec", "kitty"))
	want := []string{"/usr/bin/xdg-terminal-exec", "--app-id=lazyagent", "--title=Lazyagent", "--dir=/tmp/pro j", "--", "codex", "resume", "abc"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("linuxTerminalCommand() = %v, want %v", got, want)
	}
}

func TestLinuxTerminalCommandExplicitKitty(t *testing.T) {
	got := linuxTerminalCommand("kitty", "/tmp/proj", []string{"claude", "--resume", "id"}, lookupOnly("xdg-terminal-exec", "kitty"))
	want := []string{"/usr/bin/kitty", "--directory", "/tmp/proj", "claude", "--resume", "id"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("linuxTerminalCommand() = %v, want %v", got, want)
	}
}

func TestLinuxTerminalCommandMissingKittyUsesDesktopDefault(t *testing.T) {
	got := linuxTerminalCommand("kitty", "/tmp/proj", []string{"claude"}, lookupOnly("xdg-terminal-exec"))
	want := []string{"/usr/bin/xdg-terminal-exec", "--app-id=lazyagent", "--title=Lazyagent", "--dir=/tmp/proj", "--", "claude"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("linuxTerminalCommand() = %v, want %v", got, want)
	}
}

func TestLinuxTerminalCommandFallbacks(t *testing.T) {
	argv := []string{"my editor", "a'b"}
	got := linuxTerminalCommand("terminal", "/tmp/pro j", argv, lookupOnly("x-terminal-emulator"))
	want := []string{"/usr/bin/x-terminal-emulator", "-e", "sh", "-lc", "cd '/tmp/pro j' && exec 'my editor' 'a'\\''b'"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("linuxTerminalCommand() = %v, want %v", got, want)
	}

	if got := linuxTerminalCommand("terminal", "/tmp/proj", argv, lookupOnly()); got != nil {
		t.Fatalf("no emulator: got %v, want nil", got)
	}
}

func TestLinuxTerminalResumeLoadsInteractiveShellPath(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash is not installed")
	}

	home := t.TempDir()
	terminalBin := t.TempDir()
	agentBin := t.TempDir()
	cwd := filepath.Join(t.TempDir(), "project's folder")
	if err := os.Mkdir(cwd, 0700); err != nil {
		t.Fatal(err)
	}
	// 模拟桌面环境不包含代理 CLI 的 PATH, 仅通过 .bashrc 添加.
	for path, body := range map[string]string{
		filepath.Join(home, ".bashrc"):                    "export PATH=" + shellQuote(agentBin) + ":/usr/bin:/bin\n",
		filepath.Join(terminalBin, "x-terminal-emulator"): "#!/bin/sh\n[ \"$1\" = -e ] || exit 2\nshift\nexec \"$@\"\n",
		filepath.Join(agentBin, "codex"):                  "#!/bin/sh\nprintf '%s\\n' \"$PWD\" \"$@\"\n",
	} {
		if err := os.WriteFile(path, []byte(body), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("/bin/sh", filepath.Join(terminalBin, "sh")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("PATH", terminalBin)
	t.Setenv("SHELL", bash)

	sessionID := "id with spaces, 'quotes' and $(exit 9)"
	for _, mode := range []core.ResumeMode{core.ResumeNormal, core.ResumeYolo} {
		argv := core.ResumeArgvWithMode("codex", sessionID, mode)
		command := terminalCommand("terminal", cwd, argv)
		cmd := exec.Command(command[0], command[1:]...)
		var stderr strings.Builder
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("mode %d: %v: %s", mode, err, stderr.String())
		}
		want := strings.Join(append([]string{cwd}, argv[1:]...), "\n") + "\n"
		if string(out) != want {
			t.Fatalf("mode %d: got %q, want %q", mode, out, want)
		}
	}
}

func TestLinuxTerminalProcessDropsInheritedGNOMEScreen(t *testing.T) {
	t.Setenv("GNOME_TERMINAL_SCREEN", "/org/gnome/Terminal/screen/closed")
	t.Setenv("GNOME_TERMINAL_SERVICE", ":1.999")
	t.Setenv("GNOME_TERMINAL_SCREEN_OTHER", "keep")
	t.Setenv("DISPLAY", ":0")

	// 保留桌面连接环境, 仅清除可能指向已关闭终端的绑定.
	env := terminalProcess([]string{"x-terminal-emulator"}).Environ()
	for _, entry := range env {
		if strings.HasPrefix(entry, "GNOME_TERMINAL_SCREEN=") || strings.HasPrefix(entry, "GNOME_TERMINAL_SERVICE=") {
			t.Errorf("terminal inherited stale GNOME environment: %q", entry)
		}
	}
	for _, want := range []string{"GNOME_TERMINAL_SCREEN_OTHER=keep", "DISPLAY=:0"} {
		if !slices.Contains(env, want) {
			t.Errorf("terminal environment is missing %q", want)
		}
	}
}
