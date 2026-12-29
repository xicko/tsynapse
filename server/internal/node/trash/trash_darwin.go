package trash

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/printed"
)

const (
	atOnce = 100
	script = `
ObjC.import('Foundation');
function run() {
  const given = $.NSFileHandle.fileHandleWithStandardInput.readDataToEndOfFile;
  const paths = JSON.parse($.NSString.alloc.initWithDataEncoding(given, $.NSUTF8StringEncoding).js);
  const files = $.NSFileManager.defaultManager;
  return JSON.stringify(paths.map((path) => {
    const kept = $();
    const problem = $();
    if (files.trashItemAtURLResultingItemURLError($.NSURL.fileURLWithPath(path), kept, problem)) return { kept: ObjC.unwrap(kept.path) };
    return { problem: ObjC.unwrap(problem.localizedDescription) || 'it did not work', code: Number(problem.code) };
  }));
}`

	noTrashHere = 3328
)

func Put(ctx context.Context, paths []string, check func(path string) error, tell func(path string, thrown Thrown, err error)) {
	for some := range slices.Chunk(paths, atOnce) {
		if ctx.Err() != nil {
			return
		}
		some = slices.DeleteFunc(slices.Clone(some), func(path string) bool {
			err := check(path)
			if err != nil {
				tell(path, Thrown{}, err)
			}
			return err != nil
		})
		if len(some) == 0 {
			continue
		}
		answers, err := ask(context.WithoutCancel(ctx), some)
		for index, path := range some {
			switch {
			case err != nil:
				tell(path, Thrown{}, err)
			case answers[index].Kept != "":
				tell(path, Thrown{From: path, Kept: answers[index].Kept}, nil)
			case answers[index].Code == noTrashHere:
				tell(path, Thrown{}, ErrNone)
			case strings.Contains(path, "/.Trash/") || filepath.Base(path) == ".Trash":
				tell(path, Thrown{}, ErrInTrash)
			default:
				tell(path, Thrown{}, errors.New(answers[index].Problem))
			}
		}
	}
}

type answer struct {
	Kept    string `json:"kept"`
	Problem string `json:"problem"`
	Code    int    `json:"code"`
}

func ask(ctx context.Context, paths []string) ([]answer, error) {
	given, err := json.Marshal(paths)
	if err != nil {
		return nil, err
	}
	command := exec.CommandContext(ctx, "/usr/bin/osascript", "-l", "JavaScript", "-e", script)
	command.Stdin = bytes.NewReader(given)
	told, err := printed.Answer(command)
	if err != nil {
		return nil, err
	}
	var answers []answer
	if err := json.Unmarshal(told, &answers); err != nil {
		return nil, err
	}
	if len(answers) != len(paths) {
		return nil, errors.New("osascript does not answer for every file")
	}
	return answers, nil
}
