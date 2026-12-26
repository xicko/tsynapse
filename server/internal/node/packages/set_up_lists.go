package packages

import (
	"cmp"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	wingetSchema   = "https://aka.ms/winget-packages.schema.2.0.json"
	windowsExpands = "\"%$`"
)

var (
	needsNoQuotes = regexp.MustCompile(`^[\w/.-]+$`)

	errWindowsPath = nodelink.Errorf(nodelink.CodeUnavailable, "the settings folder on this computer has a sign in its name that a shell would change")
)

func aptList(names []nodelink.Package) list {
	var content strings.Builder
	for _, entry := range names {
		content.WriteString(entry.Name + "\n")
	}
	return list{name: "apt.txt", content: content.String(), command: func(path string) (string, error) {
		return "sudo apt-get update && sudo xargs -o -a " + quoteForUnix(path) + " -n 1 apt-get install -y", nil
	}}
}

func brewfile(brew string, formulae, apps []nodelink.Package) (list, error) {
	var content strings.Builder
	for _, entry := range formulae {
		word := "brew"
		if entry.Kind == nodelink.PackageCask {
			word = "cask"
		}
		trusted := ""
		if strings.Contains(entry.Name, "/") {
			trusted = ", trusted: true"
		}
		fmt.Fprintf(&content, "%s \"%s\"%s\n", word, entry.Name, trusted)
	}
	for _, app := range apps {
		if app.Number == "" {
			return list{}, nodelink.Errorf(nodelink.CodeInvalid, "an app of the App Store has no number")
		}
		fmt.Fprintf(&content, "mas \"%s\", id: %s\n", plainWords(app.Name), app.Number)
	}
	return list{name: "Brewfile", content: content.String(), command: func(path string) (string, error) {
		return quoteForUnix(brew) + " bundle install --no-upgrade --file=" + quoteForUnix(path), nil
	}}, nil
}

func plainWords(name string) string {
	words := strings.Join(strings.FieldsFunc(name, func(letter rune) bool {
		return !unicode.IsLetter(letter) && !unicode.IsDigit(letter)
	}), " ")
	return cmp.Or(words, "App")
}

type wingetImport struct {
	Schema  string         `json:"$schema"`
	Sources []wingetSource `json:"Sources"`
}

type wingetSource struct {
	Packages      []wingetPackage `json:"Packages"`
	SourceDetails wingetDetails   `json:"SourceDetails"`
}

type wingetPackage struct {
	PackageIdentifier string `json:"PackageIdentifier"`
}

type wingetDetails struct {
	Argument   string `json:"Argument"`
	Identifier string `json:"Identifier"`
	Name       string `json:"Name"`
	Type       string `json:"Type"`
}

var wingetSources = []struct {
	kind    nodelink.PackageKind
	details wingetDetails
}{
	{"", wingetDetails{
		Argument:   "https://cdn.winget.microsoft.com/cache",
		Identifier: "Microsoft.Winget.Source_8wekyb3d8bbwe",
		Name:       communitySource,
		Type:       "Microsoft.PreIndexed.Package",
	}},
	{nodelink.PackageStore, wingetDetails{
		Argument:   "https://storeedgefd.dsx.mp.microsoft.com/v9.0",
		Identifier: "StoreEdgeFD",
		Name:       storeSource,
		Type:       "Microsoft.Rest",
	}},
}

func wingetFile(names []nodelink.Package) (list, error) {
	file := wingetImport{Schema: wingetSchema}
	for _, source := range wingetSources {
		wanted := []wingetPackage{}
		for _, entry := range names {
			if entry.Kind == source.kind {
				wanted = append(wanted, wingetPackage{PackageIdentifier: entry.Name})
			}
		}
		if len(wanted) > 0 {
			file.Sources = append(file.Sources, wingetSource{Packages: wanted, SourceDetails: source.details})
		}
	}
	content, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return list{}, fmt.Errorf("encode the list for winget: %w", err)
	}
	return list{name: "winget.json", content: string(content) + "\n", command: func(path string) (string, error) {
		if strings.ContainsAny(path, windowsExpands) {
			return "", errWindowsPath
		}
		return `winget import --ignore-unavailable --no-upgrade -i "` + path + `"`, nil
	}}, nil
}

func quoteForUnix(path string) string {
	if needsNoQuotes.MatchString(path) {
		return path
	}
	return "'" + strings.ReplaceAll(path, "'", `'\''`) + "'"
}
