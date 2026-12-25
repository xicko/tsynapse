package agent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func attachedFile(t *testing.T, name, mediaType, content string) attached {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return attached{id: name, path: path, mediaType: mediaType, size: int64(len(content))}
}

func encoded(t *testing.T, value any) string {
	t.Helper()
	result, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(result)
}

func TestClaudeGetsPicturesBeforeTheText(t *testing.T) {
	t.Parallel()
	shot, notes := attachedFile(t, "shot.png", "image/png", "picture"), attachedFile(t, "notes.txt", "text/plain", "notes")
	picture := `{"type":"image","source":{"type":"base64","media_type":"image/png","data":"cGljdHVyZQ=="}}`
	large := shot
	large.size = claudePictureLimit + 1
	for _, test := range []struct {
		said prompt
		want string
	}{
		{prompt{text: "look"}, `"look"`},
		{prompt{text: "look", attached: []attached{shot}}, `[` + picture + `,{"type":"text","text":"look"}]`},
		{prompt{attached: []attached{shot}}, `[` + picture + `]`},
		{prompt{text: "look", attached: []attached{notes, shot}}, `[` + picture + `,{"type":"text","text":"look\n\nFiles that came with this message:\n- ` + notes.path + `"}]`},
		{prompt{text: " ", attached: []attached{notes}}, `[{"type":"text","text":"Files that came with this message:\n- ` + notes.path + `"}]`},
		{prompt{text: "look", attached: []attached{large}}, `[{"type":"text","text":"look\n\nFiles that came with this message:\n- ` + large.path + `"}]`},
	} {
		content, err := claudeContent(test.said)
		if err != nil {
			t.Fatal(err)
		}
		if got := encoded(t, content); got != test.want {
			t.Errorf("got %s, want %s", got, test.want)
		}
	}
}

func TestClaudeGetsOnlySoManyPicturesAtOnce(t *testing.T) {
	t.Parallel()
	var pictures []attached
	for range 4 {
		shot := attachedFile(t, "shot.png", "image/png", "picture")
		shot.size = 7_000_000
		pictures = append(pictures, shot)
	}
	content, err := claudeContent(prompt{text: "look", attached: pictures})
	if err != nil {
		t.Fatal(err)
	}
	parts, _ := content.([]claudePart)
	if len(parts) != 3 || !strings.HasSuffix(parts[2].Text, "- "+pictures[2].path+"\n- "+pictures[3].path) {
		t.Fatalf("got %d parts, the last is %q", len(parts), parts[len(parts)-1].Text)
	}
}

func TestAPictureThatIsGoneIsNoMessage(t *testing.T) {
	t.Parallel()
	gone := attached{path: filepath.Join(t.TempDir(), "private.png"), mediaType: "image/png", size: 1}
	if _, err := claudeContent(prompt{text: "look", attached: []attached{gone}}); err == nil || strings.Contains(err.Error(), "private") {
		t.Fatalf("claudeContent() = %v", err)
	}
}

func TestCodexGetsPicturesByPath(t *testing.T) {
	t.Parallel()
	shot, notes := attached{path: "/state/shot.png", mediaType: "image/png"}, attached{path: "/state/page.html", mediaType: "text/plain"}
	for _, test := range []struct {
		said prompt
		want string
	}{
		{prompt{text: "look"}, `[{"text":"look","type":"text"}]`},
		{prompt{attached: []attached{shot}}, `[{"path":"/state/shot.png","type":"localImage"}]`},
		{prompt{text: "look", attached: []attached{shot, notes}}, `[{"text":"look\n\nFiles that came with this message:\n- /state/page.html","type":"text"},{"path":"/state/shot.png","type":"localImage"}]`},
	} {
		if got := encoded(t, codexInputs(test.said)); got != test.want {
			t.Errorf("got %s, want %s", got, test.want)
		}
	}
}

func TestClaudeMayReadOneFolderAndNothingElse(t *testing.T) {
	t.Parallel()
	for folder, want := range map[string]string{
		"/home/me/.config/tsyn/attachments/one":               "Read(//home/me/.config/tsyn/attachments/one/**)",
		"/Users/me/Application Support (old)/attachments/one": "Read(//Users/me/Application Support (old)/attachments/one/**)",
		"C:/Users/me/tsyn/attachments/one":                    "Read(//c/Users/me/tsyn/attachments/one/**)",
		"/home/m*/attachments/one":                            "",
		"/home/[me]/attachments/one":                          "",
		"/home/me!/attachments/one":                           "",
		"//server/share/attachments/one":                      "",
		"relative/one":                                        "",
		"":                                                    "",
	} {
		if got := claudeReadRule(folder); got != want {
			t.Errorf("claudeReadRule(%q) = %q, want %q", folder, got, want)
		}
	}
	permissions := run{attachments: "/state/attachments/one"}.claudePermissions()
	if allowed, _ := permissions["allow"].([]string); !slices.Equal(allowed, []string{"Read(//state/attachments/one/**)"}) || permissions["disableBypassPermissionsMode"] != "disable" {
		t.Fatalf("the permissions are %v", permissions)
	}
}
