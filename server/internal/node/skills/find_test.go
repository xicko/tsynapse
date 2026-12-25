package skills

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

type house struct {
	t      *testing.T
	home   string
	places Places
}

func newHouse(t *testing.T) *house {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return &house{t: t, home: home, places: PlacesIn(home)}
}

func (h *house) write(path, content string, mode os.FileMode) {
	h.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		h.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		h.t.Fatal(err)
	}
}

func (h *house) skill(id string, fields ...string) string {
	h.t.Helper()
	return h.skillAt(filepath.Join(h.places.Own, id), fields...)
}

func (h *house) skillAt(folder string, fields ...string) string {
	h.t.Helper()
	if len(fields) == 0 {
		fields = []string{"description: Does something"}
	}
	h.write(filepath.Join(folder, fileName), "---\n"+strings.Join(fields, "\n")+"\n---\n", 0o600)
	return folder
}

func (h *house) link(target, path string) {
	h.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		h.t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		h.t.Skipf("no links here: %v", err)
	}
}

func (h *house) find() Found {
	h.t.Helper()
	found, err := Find(h.t.Context(), h.places)
	if err != nil {
		h.t.Fatal(err)
	}
	return found
}

func (h *house) choose(off ...string) map[string]Choice {
	h.t.Helper()
	choices := map[string]Choice{}
	for _, choice := range h.find().Choose(off) {
		choices[choice.ID] = choice
	}
	return choices
}

func TestTheSkillsOfTheOwner(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	h.skill("tidy", "name: tidy", "description: Tidies up")
	h.write(filepath.Join(h.places.Own, "tidy", "notes", "more.md"), "12345", 0o700)
	h.skill("builder", "description: Builds", "hooks:", "  Stop: [a]")
	h.write(filepath.Join(h.places.Own, "builder", "scripts", "go.py"), "", 0o600)
	h.skill("starter")
	h.write(filepath.Join(h.places.Own, "starter", "run"), "", 0o700)
	h.link(h.skillAt(filepath.Join(h.home, "elsewhere", "far")), filepath.Join(h.places.Own, "near"))
	h.write(filepath.Join(h.places.Own, "README.md"), "no skill", 0o600)
	h.write(filepath.Join(h.places.Own, "empty", "other.md"), "no skill", 0o600)
	h.skill(".hidden")
	h.link(filepath.Join(h.home, "gone"), filepath.Join(h.places.Own, "dangling"))

	choices := h.choose()
	if ids := slices.Sorted(maps.Keys(choices)); !slices.Equal(ids, []string{"builder", "near", "starter", "tidy"}) {
		t.Fatalf("the skills are %q", ids)
	}
	for id, choice := range choices {
		if !choice.On || choice.Reason != "" || choice.IsPartial || choice.Tokens <= 0 || choice.Bytes <= 0 {
			t.Errorf("%s is %+v", id, choice)
		}
	}
	tidy, builder, near := choices["tidy"], choices["builder"], choices["near"]
	if tidy.Name != "tidy" || tidy.About != "Tidies up" || tidy.Scripts || tidy.Hooks {
		t.Errorf("tidy is %+v", tidy)
	}
	if !builder.Scripts || !builder.Hooks || !choices["starter"].Scripts {
		t.Errorf("builder is %+v, starter is %+v", builder, choices["starter"])
	}
	if near.Name != "far" || near.folder != filepath.Join(h.home, "elsewhere", "far") {
		t.Errorf("near is %+v", near)
	}
}

func TestSkillsThatNoSessionGets(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	h.skill("silent", "name: silent")
	h.skill("mine", "description: Only for me", "disable-model-invocation: true")
	h.skill("long", "name: "+strings.Repeat("a", nameLimit+1), "description: a")
	h.skill("path", "name: ../other", "description: a")
	h.skill("odd", "name: \"a\\u202Eb\"", "description: a")
	h.skill("box")
	h.skillAt(filepath.Join(h.places.Own, "box", "inside", "another"))
	h.skill("quiet")
	h.skillAt(filepath.Join(h.places.Own, "quiet", ".old", "another"))
	h.write(filepath.Join(h.places.Own, "broken", fileName), "no front matter", 0o600)
	h.write(filepath.Join(h.places.Own, "endless", fileName), "---\ndescription: a\n"+strings.Repeat("x: y\n", fileLimit)+"---\n", 0o600)
	h.link(filepath.Join(h.skillAt(filepath.Join(h.home, "elsewhere")), fileName), filepath.Join(h.places.Own, "pointer", fileName))
	h.skill("copy", "name: known", "description: a")
	h.skillAt(filepath.Join(h.home, ".codex", "skills", ".system", "known"))
	h.skill("shared")
	h.skillAt(filepath.Join(h.home, ".agents", "skills", "deep", "shared"))
	for id, want := range map[string]Reason{
		"silent": NoDescription, "mine": OwnerOnly, "long": BadName, "path": BadName, "odd": BadName, "box": Nested, "quiet": "",
		"broken": Unreadable, "endless": Unreadable, "pointer": Unreadable, "copy": Taken, "shared": Taken,
	} {
		choice, isFound := h.choose()[id]
		if !isFound || choice.Reason != want || choice.On != (want == "") {
			t.Errorf("%s is left out for %q and on is %v, want %q", id, choice.Reason, choice.On, want)
		}
	}
}

func TestOneNameGoesToTheFirstSkillThatIsOn(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	h.skill("a", "name: same", "description: a")
	h.skill("b", "name: same", "description: b")
	if choices := h.choose(); !choices["a"].On || choices["b"].Reason != Taken {
		t.Fatalf("the choices are %+v", choices)
	}
	if choices := h.choose("a", "unknown"); choices["a"].On || choices["a"].Reason != "" || !choices["b"].On {
		t.Fatalf("without the first the choices are %+v", choices)
	}
}

func TestThereAreLimitsToTheSearch(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	if found := h.find(); len(found.Skills) != 0 || !found.Complete {
		t.Fatalf("without a folder there is %+v", found)
	}
	for number := range mostSkills + 1 {
		h.skill(fmt.Sprintf("skill-%04d", number))
	}
	for number := range skillEntries {
		h.write(filepath.Join(h.places.Own, "skill-0000", fmt.Sprintf("part-%04d", number)), "", 0o600)
	}
	found := h.find()
	if len(found.Skills) != mostSkills || found.Complete || !found.Skills[0].IsPartial || found.Skills[1].IsPartial {
		t.Fatalf("%d skills are found, complete is %v, the first is %+v", len(found.Skills), found.Complete, found.Skills[0])
	}
	stopped, stop := context.WithCancel(t.Context())
	stop()
	if _, err := Find(stopped, h.places); err == nil {
		t.Fatal("a stopped search gave an answer")
	}
}

func TestALinkInACircleEnds(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	folder := h.skill("round")
	h.link(folder, filepath.Join(folder, "again"))
	if choice := h.choose()["round"]; choice.Reason != Nested || !choice.IsPartial {
		t.Fatalf("the skill is %+v", choice)
	}
}

func TestAFolderThatCannotBeListed(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	h.write(h.places.Own, "a file", 0o600)
	if _, err := Find(t.Context(), h.places); err == nil {
		t.Fatal("a file was listed as a folder")
	}
}

func TestTheUsualPlacesFollowTheSettings(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("CODEX_HOME", "not/a/full/path")
	places, err := UsualPlaces()
	if err != nil || places.Own != PlacesIn(home).Own || !slices.Equal(places.Known[:2], PlacesIn(home).Known) {
		t.Fatalf("the places are %+v, %v", places, err)
	}
	if hasShared := slices.Contains(places.Known, "/etc/codex/skills"); hasShared == (runtime.GOOS == "windows") {
		t.Fatalf("the places are %+v", places)
	}
	claude, codex := filepath.Join(home, "one"), filepath.Join(home, "two")
	t.Setenv("CLAUDE_CONFIG_DIR", claude)
	t.Setenv("CODEX_HOME", codex)
	places, err = UsualPlaces()
	if err != nil || places.Own != filepath.Join(claude, "skills") || places.Known[0] != filepath.Join(codex, "skills") {
		t.Fatalf("the places are %+v, %v", places, err)
	}
}
