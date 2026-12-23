//go:build darwin || linux

package agent

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

const (
	npmShim = "@ECHO off\r\nGOTO start\r\n:find_dp0\r\nSET dp0=%~dp0\r\nEXIT /b\r\n:start\r\nSETLOCAL\r\nCALL :find_dp0\r\n\r\n" +
		"IF EXIST \"%dp0%\\node.exe\" (\r\n  SET \"_prog=%dp0%\\node.exe\"\r\n) ELSE (\r\n  SET \"_prog=node\"\r\n  SET PATHEXT=%PATHEXT:;.JS;=;%\r\n)\r\n\r\n" +
		"endLocal & goto #_undefined_# 2>NUL || title %COMSPEC% & \"%_prog%\"  \"%dp0%\\node_modules\\@openai\\codex\\bin\\codex.js\" %*\r\n"
	npmProgramShim = "@ECHO off\r\nSETLOCAL\r\nCALL :find_dp0\r\n\"%dp0%\\node_modules\\@anthropic-ai\\claude-code\\bin\\claude.exe\"   %*\r\n"
	pnpmShim       = "@SETLOCAL\r\n@IF EXIST \"%~dp0\\node.exe\" (\r\n  \"%~dp0\\node.exe\"  \"%~dp0\\global\\5\\codex.js\" %*\r\n) ELSE (\r\n  node  \"%~dp0\\global\\5\\codex.js\" %*\r\n)\r\n"
)

func TestTheProgramBehindAWindowsShimIsStartedDirectly(t *testing.T) {
	bin := t.TempDir()
	node := placeProgram(t, filepath.Join(bin, "node"), "24.0.0")
	t.Setenv("PATH", bin)
	for name, test := range map[string]struct {
		script  string
		program string
		leading string
	}{
		"npm with a script":  {script: npmShim, program: node, leading: "node_modules/@openai/codex/bin/codex.js"},
		"npm with a program": {script: npmProgramShim, program: "node_modules/@anthropic-ai/claude-code/bin/claude.exe"},
		"pnpm":               {script: pnpmShim, program: node, leading: "global/5/codex.js"},
		"something else":     {script: "@echo off\r\ncall other.cmd %*\r\n"},
		"another shim":       {script: "\"%~dp0\\other.cmd\" %*\r\n"},
	} {
		t.Run(name, func(t *testing.T) {
			folder := t.TempDir()
			shim := filepath.Join(folder, "agent.cmd")
			if err := os.WriteFile(shim, []byte(test.script), 0o600); err != nil {
				t.Fatal(err)
			}
			program, leading, err := behindShim(shim)
			if test.program == "" {
				if err == nil {
					t.Fatalf("an unknown script starts %q", program)
				}
				return
			}
			want := test.program
			if !filepath.IsAbs(want) {
				want = filepath.Join(folder, want)
			}
			var wantLeading []string
			if test.leading != "" {
				wantLeading = []string{filepath.Join(folder, test.leading)}
			}
			if err != nil || program != want || !slices.Equal(leading, wantLeading) {
				t.Fatalf("the shim starts %q %q, %v", program, leading, err)
			}
		})
	}
	if program, leading, err := behindShim("/usr/bin/agent"); err != nil || program != "/usr/bin/agent" || leading != nil {
		t.Fatalf("a program that is no shim starts %q %q, %v", program, leading, err)
	}
}
