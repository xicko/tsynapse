package nodelink

import "regexp"

const (
	MethodPackages    = "terminal.packages"
	MethodPackageFile = "terminal.package_file"
)

const (
	MostPackages       = 2000
	LongestPackageName = 128
)

type PackageManager string

const (
	ManagerHomebrew PackageManager = "homebrew"
	ManagerAppStore PackageManager = "app_store"
	ManagerWinget   PackageManager = "winget"
	ManagerAPT      PackageManager = "apt"
	ManagerNone     PackageManager = "none"
)

type PackageKind string

const (
	PackageFormula PackageKind = "formula"
	PackageCask    PackageKind = "cask"
	PackageStore   PackageKind = "store"
)

type Package struct {
	Name   string      `json:"name"`
	Kind   PackageKind `json:"kind,omitempty"`
	Number string      `json:"number,omitempty"`
}

type PackageList struct {
	Manager  PackageManager `json:"manager"`
	Packages []Package      `json:"packages"`
	Problem  string         `json:"problem,omitempty"`
}

type PackageLists struct {
	Lists []PackageList `json:"lists"`
}

type PackageCommand struct {
	Command string `json:"command"`
}

var (
	homebrewName   = regexp.MustCompile(`^([A-Za-z0-9][\w-]*/[A-Za-z0-9][\w.-]*/)?[A-Za-z0-9][\w.+@-]*$`)
	debianName     = regexp.MustCompile(`^[a-z0-9][a-z0-9+.-]+$`)
	wingetName     = regexp.MustCompile(`^[^.\s\\/:*?"<>|\x00-\x1f]{1,32}(\.[^.\s\\/:*?"<>|\x00-\x1f]{1,32}){1,7}$`)
	microsoftStore = regexp.MustCompile(`^[A-Z0-9]{10,16}$`)
	shownName      = regexp.MustCompile(`^[^\\/\x00-\x1f\x7f]+$`)
	storeNumber    = regexp.MustCompile(`^[1-9][0-9]{0,14}$`)

	packageNames = map[PackageManager]map[PackageKind]*regexp.Regexp{
		ManagerHomebrew: {PackageFormula: homebrewName, PackageCask: homebrewName},
		ManagerAppStore: {"": shownName},
		ManagerWinget:   {"": wingetName, PackageStore: microsoftStore},
		ManagerAPT:      {"": debianName},
		ManagerNone:     {"": shownName},
	}
)

func (m PackageManager) IsKnown() bool {
	return packageNames[m] != nil
}

func (p Package) IsOnlyAName(manager PackageManager) bool {
	shape, isKnown := packageNames[manager][p.Kind]
	if !isKnown || len(p.Name) > LongestPackageName || !shape.MatchString(p.Name) {
		return false
	}
	return p.Number == "" || manager == ManagerAppStore && storeNumber.MatchString(p.Number)
}
