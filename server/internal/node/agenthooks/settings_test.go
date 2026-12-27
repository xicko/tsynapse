package agenthooks

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func programAt(t *testing.T, place string) string {
	t.Helper()
	program := filepath.Join(t.TempDir(), place, "tsyn")
	if err := os.MkdirAll(filepath.Dir(program), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(program, nil, 0o700); err != nil {
		t.Fatal(err)
	}
	return program
}

func settingsWith(t *testing.T, content string) Settings {
	t.Helper()
	settings := Settings{Path: filepath.Join(t.TempDir(), ".claude", "settings.json"), kind: ofClaude}
	if content != "" {
		if err := os.MkdirAll(filepath.Dir(settings.Path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(settings.Path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return settings
}

func (s Settings) content(t *testing.T) string {
	t.Helper()
	content, err := os.ReadFile(s.Path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestTheSettingsOfTheOwnerStayAsTheyAre(t *testing.T) {
	t.Parallel()
	for name, before := range map[string]string{
		"nothing":        "",
		"an empty file":  "{}\n",
		"other settings": "{\n    \"theme\": \"dark\",\n    \"env\": {\"A\": \"1\"}\n}\n",
		"hooks of others": `{
  "hooks": {
    "Notification": [{"matcher": "idle_prompt", "hooks": [{"type": "command", "command": "say hi"}]}],
    "PreToolUse": [{"hooks": [{"type": "command", "command": "guard"}]}]
  },
  "theme": "dark"
}
`,
		"a comment": "{\n  // mine\n  \"theme\": \"dark\"\n}\n",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			settings, program := settingsWith(t, before), programAt(t, "my programs")
			for range 2 {
				if err := settings.Set(program); err != nil {
					t.Fatal(err)
				}
			}
			if isSet, err := settings.AreSet(); err != nil || !isSet {
				t.Fatalf("AreSet() = %t, %v:\n%s", isSet, err, settings.content(t))
			}
			if count := strings.Count(settings.content(t), Command); count != len(ofClaude.events) {
				t.Fatalf("%d calls are written, want %d:\n%s", count, len(ofClaude.events), settings.content(t))
			}
			if err := settings.Set("/another/tsyn"); err != nil {
				t.Fatal(err)
			}
			if isSet, err := settings.AreSet(); err != nil || isSet || strings.Contains(settings.content(t), program) {
				t.Fatalf("a program that is not there counts, %t, %v:\n%s", isSet, err, settings.content(t))
			}
			if err := settings.Remove(); err != nil {
				t.Fatal(err)
			}
			if after := settings.content(t); strings.TrimSpace(after) != strings.TrimSpace(orEmpty(before)) {
				t.Fatalf("it was\n%s\nand is\n%s", before, after)
			}
		})
	}
}

func TestOnlyHooksOfAProgramThatIsGoneAreRepaired(t *testing.T) {
	t.Parallel()
	settings, mine, other := settingsWith(t, "{}\n"), programAt(t, "mine"), programAt(t, "other")
	calls := func(want string) {
		t.Helper()
		if err := settings.Repair(mine); err != nil {
			t.Fatal(err)
		}
		if read, err := settings.read(); err != nil || read.calls() != want {
			t.Fatalf("%q is called, want %q: %v", read.calls(), want, err)
		}
	}
	calls("")
	if err := settings.Set(other); err != nil {
		t.Fatal(err)
	}
	calls(other)
	if err := os.Remove(other); err != nil {
		t.Fatal(err)
	}
	calls(mine)
}

func TestATidyFileStaysTidy(t *testing.T) {
	t.Parallel()
	program := programAt(t, "mine")
	settings := settingsWith(t, "{\n  \"theme\": \"dark\"\n}\n")
	if err := settings.Set(program); err != nil {
		t.Fatal(err)
	}
	const wanted = "{\n  \"theme\": \"dark\",\n  \"hooks\": {\n    \"Notification\": [\n      {\n"
	if content := settings.content(t); !strings.HasPrefix(content, wanted) {
		t.Fatalf("it became\n%s", content)
	}
}

func orEmpty(content string) string {
	if content == "" {
		return "{}"
	}
	return content
}

func TestSettingsThatCannotBeReadAreLeftAlone(t *testing.T) {
	t.Parallel()
	program := programAt(t, "mine")
	for _, before := range []string{"{", "[]", `{"hooks": []}`, `{"hooks": {"Stop": "say hi"}}`} {
		settings := settingsWith(t, before)
		if err := settings.Set(program); err == nil || settings.content(t) != before {
			t.Errorf("Set() = %v, and %q became %q", err, before, settings.content(t))
		}
		if err := settings.Remove(); err == nil {
			t.Errorf("Remove() read %q", before)
		}
	}
}

func TestALinkToTheSettingsStaysALink(t *testing.T) {
	t.Parallel()
	program := programAt(t, "mine")
	settings := settingsWith(t, "{}\n")
	real := filepath.Join(t.TempDir(), "claude.json")
	if err := os.Rename(settings.Path, real); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, settings.Path); err != nil {
		t.Skip(err)
	}
	if err := settings.Set(program); err != nil {
		t.Fatal(err)
	}
	if about, err := os.Lstat(settings.Path); err != nil || about.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the link became a file: %v, %v", about, err)
	}
	about, err := os.Stat(real)
	if err != nil || about.Mode().Perm() != 0o644 {
		t.Fatalf("the rights of the file changed: %v, %v", about, err)
	}
}

func TestCodexSaysWhetherItWasAllowed(t *testing.T) {
	folder := t.TempDir()
	t.Setenv("CODEX_HOME", folder)
	settings, program := Of(Codex, "/home/me"), programAt(t, "my programs")
	before := "{\n  \"hooks\": {\n    \"Stop\": [\n      {\n        \"hooks\": [\n          {\n            \"type\": \"command\",\n            \"command\": \"say hi\"\n          }\n        ]\n      }\n    ]\n  }\n}\n"
	if err := os.WriteFile(settings.Path, []byte(before), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := settings.Set(program); err != nil || !settings.AreOn() || !settings.NeedsYes() {
		t.Fatalf("Set() = %v, on: %t, needs a yes: %t\n%s", err, settings.AreOn(), settings.NeedsYes(), settings.content(t))
	}
	_, stops, _ := strings.Cut(settings.content(t), `"Stop"`)
	if others, _, isThere := strings.Cut(stops, Command); !isThere || !strings.Contains(others, "say hi") {
		t.Fatalf("the hook of the owner lost its place, and with it its yes:\n%s", settings.content(t))
	}
	state := "[hooks.state.\"" + settings.Path + ":permission_request:0:0\"]\ntrusted_hash = \"sha256:1\"\n"
	if err := os.WriteFile(filepath.Join(folder, "config.toml"), []byte(state), 0o600); err != nil {
		t.Fatal(err)
	}
	if settings.NeedsYes() {
		t.Fatal("it still wants a yes")
	}
	if err := settings.Remove(); err != nil || settings.content(t) != before {
		t.Fatalf("Remove() = %v and leaves\n%s", err, settings.content(t))
	}
	if err := settings.Set(`/tmp/$(id)/tsyn`); err == nil {
		t.Fatal("a shell would run a part of the place")
	}
}

func TestAnAgentThatCameLaterIsNamed(t *testing.T) {
	home, program := t.TempDir(), programAt(t, "mine")
	t.Setenv("CODEX_HOME", "")
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	if err := In(home, Claude).Set(program); err != nil {
		t.Fatal(err)
	}
	both := In(home, Claude, Codex)
	if seen := both.Look(); !seen.On || !slices.Equal(seen.Silent, []string{Codex}) || seen.AsksFirst {
		t.Fatalf("with Codex installed later it says %+v", seen)
	}
	if err := both.Set(program); err != nil {
		t.Fatal(err)
	}
	if seen := both.Look(); !seen.On || len(seen.Silent) != 0 || !seen.AsksFirst {
		t.Fatalf("after another yes it says %+v", seen)
	}
	if err := both.Remove(); err != nil {
		t.Fatal(err)
	}
	if seen := both.Look(); seen.On || len(seen.Silent) != 2 {
		t.Fatalf("turned off it says %+v", seen)
	}
}
