package trash

import (
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

const (
	atOnce = 100
	script = `
ObjC.import('Foundation');
function run(paths) {
  const files = $.NSFileManager.defaultManager;
  return JSON.stringify(paths.map((path) => {
    const kept = Ref();
    const problem = Ref();
    if (files.trashItemAtURLResultingItemURLError($.NSURL.fileURLWithPath(path), kept, problem)) return { kept: ObjC.unwrap(kept[0].path) };
    return { problem: ObjC.unwrap(problem[0].localizedDescription) || 'it did not work', code: Number(problem[0].code) };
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
	told, err := exec.CommandContext(ctx, "/usr/bin/osascript", append([]string{"-l", "JavaScript", "-e", script}, paths...)...).Output()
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
