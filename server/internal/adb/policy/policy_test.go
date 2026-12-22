package policy

import (
	"strings"
	"testing"
)

func TestCommandsThatRunOnTheDeviceAreAllowed(t *testing.T) {
	t.Parallel()
	for _, arguments := range [][]string{
		{"shell"},
		{"shell", "input", "keyevent", "3"},
		{"shell", "echo", "kill-server", "-s", "push"},
		{"logcat", "-d"},
		{"exec-out", "cat", "/sdcard/note.txt"},
		{"uninstall", "com.example.app"},
		{"reboot"},
		{"get-state"},
	} {
		name, err := Check(arguments)
		if err != nil || name != arguments[0] {
			t.Errorf("Check(%q) = %q, %v", arguments, name, err)
		}
	}
}

func TestCommandsThatTouchTheNodeAreRefused(t *testing.T) {
	t.Parallel()
	for _, arguments := range [][]string{
		{"kill-server"},
		{"start-server"},
		{"connect", "100.64.0.9:5555"},
		{"disconnect"},
		{"tcpip", "5555"},
		{"usb"},
		{"forward", "tcp:1", "tcp:2"},
		{"reverse", "tcp:1", "tcp:2"},
		{"pair", "100.64.0.9:4000", "123456"},
		{"push", "/etc/passwd", "/sdcard"},
		{"pull", "/sdcard/x", "/home/me/.ssh/authorized_keys"},
		{"install", "/tmp/app.apk"},
		{"sync"},
		{"sideload", "/tmp/update.zip"},
		{"backup", "-f", "/tmp/backup.ab"},
		{"restore", "/tmp/backup.ab"},
		{"bugreport", "/tmp/report.zip"},
		{"keygen", "/tmp/key"},
		{"ppp", "tcp:1", "defaultroute"},
		{"reconnect", "offline"},
		{"emu", "kill"},
		{"wait-for-device", "kill-server"},
	} {
		if name, err := Check(arguments); err == nil || name != arguments[0] {
			t.Errorf("Check(%q) = %q, %v, want a refusal that names the command", arguments, name, err)
		}
	}
}

func TestOptionsAndUnknownCommandsAreRefusedWithoutRepeatingThem(t *testing.T) {
	t.Parallel()
	for _, arguments := range [][]string{
		{"-s", "other", "shell"},
		{"-H", "example.com", "shell"},
		{"-P", "5038", "shell"},
		{"-L", "tcp:localhost:5038", "shell"},
		{"-a", "server"},
		{"-Hexample.com", "shell"},
		{"-t", "1", "shell"},
		{"-d", "shell"},
		{"-e", "shell"},
		{"--one-device", "x", "shell"},
		{"wait-for-usb-device", "kill-server"},
		{"wait-for-any-disconnect", "kill-server"},
		{"hunter2"},
		{"SHELL"},
		{" shell"},
		{""},
	} {
		name, err := Check(arguments)
		if err == nil || name != "" {
			t.Errorf("Check(%q) = %q, %v, want a refusal without a name", arguments, name, err)
			continue
		}
		if arguments[0] == "hunter2" && strings.Contains(err.Error(), arguments[0]) {
			t.Errorf("the refusal repeats the argument: %v", err)
		}
	}
}

func TestArgumentsThatCannotBeRunAreRefused(t *testing.T) {
	t.Parallel()
	for name, arguments := range map[string][]string{
		"nothing":   nil,
		"zero byte": {"shell", "echo a\x00b"},
		"too long":  {"shell", strings.Repeat("a", maxArgumentBytes)},
	} {
		if _, err := Check(arguments); err == nil {
			t.Errorf("%s: Check() succeeded", name)
		}
	}
	if _, err := Check([]string{"shell", strings.Repeat("a", maxArgumentBytes-len("shell"))}); err != nil {
		t.Errorf("Check() at the limit = %v", err)
	}
}
