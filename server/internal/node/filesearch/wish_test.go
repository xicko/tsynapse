package filesearch

import (
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestANameIsNearerWhenItSaysMoreOfTheWords(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		query string
		name  string
		want  nearness
	}{
		{"invoice", "invoice", exact},
		{"invoice", "Invoice.pdf", exact},
		{"invoice.pdf", "INVOICE.PDF", exact},
		{"invoice", "invoice march.pdf", begins},
		{"march invoice", "Invoice 2026 March.pdf", contains},
		{"march invoice", "Invoice 2026.pdf", other},
		{"deja vu", "Déjà vu.mp4", exact},
		{"déjà", "De\u0301ja\u0300 vu.mp4", begins},
		{"über", "ÜBER.txt", exact},
		{"bashrc", ".bashrc", contains},
		{"a*b", "axb", other},
		{"100%", "100% sure.txt", begins},
	} {
		wanted, err := wishFor(test.query)
		if err != nil {
			t.Fatal(err)
		}
		if got := wanted.nearnessOf(test.name); got != test.want {
			t.Errorf("%q for %q = %d, want %d", test.name, test.query, got, test.want)
		}
	}
}

func TestAWishNeedsWords(t *testing.T) {
	t.Parallel()
	for _, query := range []string{"", "a", "  a  ", "\n\n\n", "a\x00b", "a\xffb", strings.Repeat("a", 201), "\u0301\u0301"} {
		if _, err := wishFor(query); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%q = %v, want invalid", query, err)
		}
	}
	if wanted, err := wishFor(strings.Repeat("ü", 200)); err != nil || len(wanted.words) != 1 {
		t.Errorf("200 characters = %v", err)
	}
}

func TestWordsReachEachSystemOnlyAsText(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		words     []string
		globs     []string
		spotlight string
		windows   string
	}{
		{[]string{"it's", "50%"}, []string{"it's", "50%"}, `kMDItemFSName == "*it\'s*"cd && kMDItemFSName == "*50%*"cd`, `'%it''s%' AND System.FileName LIKE '%50[%]%'`},
		{[]string{"a_b", "[x]"}, []string{"a_b", `*\[x\]*`}, `kMDItemFSName == "*a_b*"cd && kMDItemFSName == "*[x]*"cd`, `'%a[_]b%' AND System.FileName LIKE '%[[]x]%'`},
		{[]string{"-rf", "a*b?"}, []string{"-rf", `*a\*b\?*`}, `kMDItemFSName == "*-rf*"cd && kMDItemFSName == "*a\*b\?*"cd`, `'%-rf%' AND System.FileName LIKE '%a*b?%'`},
		{[]string{`"x\`}, []string{`*"x\\*`}, `kMDItemFSName == "*\"x\\*"cd`, `'%"x\%'`},
		{[]string{`');--`}, []string{`');--`}, `kMDItemFSName == "*\');--*"cd`, `'%'');--%'`},
	} {
		if got := globsFor(test.words); !slices.Equal(got, test.globs) {
			t.Errorf("the globs for %q are %q", test.words, got)
		}
		if got := spotlightQuery(test.words); got != test.spotlight {
			t.Errorf("Spotlight is asked %s", got)
		}
		want := "SELECT TOP 1000 System.ItemUrl FROM SYSTEMINDEX WHERE scope='file:' AND System.FileName LIKE " + test.windows + " ORDER BY System.DateModified DESC"
		if got := windowsQuery(test.words); got != want {
			t.Errorf("Windows is asked %s, want %s", got, want)
		}
	}
}

func TestAnAddressOfWindowsIsAPath(t *testing.T) {
	t.Parallel()
	for address, want := range map[string]string{
		"file:C:/Users/me/100% [a].txt": `C:\Users\me\100% [a].txt`,
		"file:///D:/photos":             `D:\photos`,
		"file://attic/share/a.txt":      `\\attic\share\a.txt`,
		"mapi://inbox":                  "",
		"file:":                         "",
	} {
		if got, isFile := windowsPath(address); isFile != (want != "") || isFile && got != want {
			t.Errorf("windowsPath(%q) = %q, %v", address, got, isFile)
		}
	}
}
