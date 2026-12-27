package agent

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/papers"
)

const (
	skillName   = "answer-me-with-html"
	pagesFolder = "pages"
	ownerOnly   = 0o077
)

var (
	errNotAPage      = nodelink.Errorf(nodelink.CodeInvalid, "this is neither an HTML page nor a Markdown document")
	errPageElsewhere = nodelink.Errorf(nodelink.CodeForbidden, "only a page in the folder of the session can be shown, or one of the skill "+skillName)
	errPageGone      = nodelink.Errorf(nodelink.CodeNotFound, "this page is no longer on the computer")
	errPageEmpty     = nodelink.Errorf(nodelink.CodeInvalid, "this page is empty")
	errPageLarge     = nodelink.Errorf(nodelink.CodeInvalid, "a page may have at most %d MB", nodelink.PageLimit>>20)
	errPageText      = nodelink.Errorf(nodelink.CodeInvalid, "a page has to be text in UTF-8")
)

var pageFiles = &showable{
	endings: papers.Endings, atMost: nodelink.PageLimit, check: checkPage,
	other: errNotAPage, elsewhere: errPageElsewhere, gone: errPageGone, large: errPageLarge,
}

func skillPages() []string {
	var folders []string
	if home, err := os.UserHomeDir(); err == nil {
		folders = append(folders, filepath.Join(home, "."+skillName, pagesFolder))
	}
	shared := filepath.Join(os.TempDir(), skillName)
	if user := os.Getuid(); user >= 0 {
		shared += "-" + strconv.Itoa(user)
	}
	if details, err := os.Lstat(shared); err == nil && details.IsDir() && details.Mode()&ownerOnly == 0 {
		folders = append(folders, filepath.Join(shared, pagesFolder))
	}
	return folders
}

func checkPage(content []byte) error {
	switch {
	case len(content) > nodelink.PageLimit:
		return errPageLarge
	case strings.TrimSpace(string(content[:min(len(content), 1024)])) == "":
		return errPageEmpty
	case !utf8.Valid(content):
		return errPageText
	default:
		return nil
	}
}
