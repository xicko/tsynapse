package nodelink

import (
	"strings"
	"testing"
)

func TestOnlyNamesOfProgramsAreNames(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		manager PackageManager
		entry   Package
		isName  bool
	}{
		{ManagerHomebrew, Package{Name: "openjdk@17", Kind: PackageFormula}, true},
		{ManagerHomebrew, Package{Name: "gtk+3", Kind: PackageFormula}, true},
		{ManagerHomebrew, Package{Name: "acme/tools/plan-b", Kind: PackageCask}, true},
		{ManagerHomebrew, Package{Name: "https://ada:secret@git.example.com/tools", Kind: PackageFormula}, false},
		{ManagerHomebrew, Package{Name: "ada:secret@git.example.com/tools", Kind: PackageFormula}, false},
		{ManagerHomebrew, Package{Name: "/Users/ada/tool", Kind: PackageFormula}, false},
		{ManagerHomebrew, Package{Name: "../tool", Kind: PackageFormula}, false},
		{ManagerHomebrew, Package{Name: "tool\"; system(\"x", Kind: PackageFormula}, false},
		{ManagerHomebrew, Package{Name: "-tool", Kind: PackageFormula}, false},
		{ManagerHomebrew, Package{Name: "tool"}, false},
		{ManagerWinget, Package{Name: "Git.Git"}, true},
		{ManagerWinget, Package{Name: "Notepad++.Notepad++"}, true},
		{ManagerWinget, Package{Name: "9NBLGGH4NNS1", Kind: PackageStore}, true},
		{ManagerWinget, Package{Name: `C:\Users\ada\tool.exe`}, false},
		{ManagerWinget, Package{Name: "Git"}, false},
		{ManagerAPT, Package{Name: "g++"}, true},
		{ManagerAPT, Package{Name: "./tool.deb"}, false},
		{ManagerAPT, Package{Name: "tool=1.2"}, false},
		{ManagerAPT, Package{Name: "tool\nother"}, false},
		{ManagerAppStore, Package{Name: "Plan & Draw", Number: "497799835"}, true},
		{ManagerAppStore, Package{Name: "Plan & Draw", Number: "1; id"}, false},
		{ManagerAppStore, Package{Name: "/Applications/Plan"}, false},
		{ManagerAPT, Package{Name: "tool", Number: "1"}, false},
		{ManagerAPT, Package{Name: strings.Repeat("a", LongestPackageName+1)}, false},
		{"npm", Package{Name: "tool"}, false},
	} {
		if test.entry.IsOnlyAName(test.manager) != test.isName {
			t.Errorf("%s %+v is taken as a name: %v", test.manager, test.entry, !test.isName)
		}
	}
}
