package agent

import (
	"archive/zip"
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const manifestOfApp = "AndroidManifest.xml"

var (
	errBadPath     = nodelink.Errorf(nodelink.CodeInvalid, "the path is not valid")
	errNoFile      = nodelink.Errorf(nodelink.CodeNotFound, "there is no file at this path on your computer")
	errFileOutside = nodelink.Errorf(nodelink.CodeForbidden, "this file is outside the folders where agents may work. Copy it into the folder of your session")
	errNotABuild   = nodelink.Errorf(nodelink.CodeInvalid, "this file is not an APK. Build an APK, not a bundle (.aab) and no set of APKs")
	errBuildTooBig = nodelink.Errorf(nodelink.CodeInvalid, "this APK is larger than %d MB. Build it only for the processor of the phone", nodelink.LargestBuild>>20)
)

func (e *Executor) readBuild(ctx context.Context, body json.RawMessage, stream *nodelink.Stream) (any, error) {
	var request nodelink.AgentBuildAsk
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, errBadPath
	}
	build, size, err := e.buildOf(request.SessionID, request.Run, request.File)
	if err != nil {
		return nil, err
	}
	defer func() { _ = build.Close() }()
	return nil, nodelink.SendBuild(ctx, stream, build, size)
}

func (e *Executor) buildOf(sessionID string, run int64, file string) (*os.File, int64, error) {
	if file == "" {
		return nil, 0, errBadPath
	}
	running := e.find(sessionID)
	if running == nil || running.run != run {
		return nil, 0, errNotRunning
	}
	return openBuild(slices.Concat(e.allowed(), []string{running.directory}), running.directory, file)
}

func openBuild(folders []string, directory, file string) (*os.File, int64, error) {
	build, err := openAllowed(folders, directory, file)
	if err != nil {
		return nil, 0, err
	}
	size, err := checkBuild(build)
	if err != nil {
		_ = build.Close()
		return nil, 0, err
	}
	return build, size, nil
}

func openAllowed(folders []string, directory, file string) (*os.File, error) {
	if !filepath.IsAbs(file) {
		file = filepath.Join(directory, file)
	}
	resolved, err := filepath.EvalSymlinks(file)
	if err != nil {
		return nil, errNoFile
	}
	within := slices.IndexFunc(folders, func(folder string) bool { return contains(folder, resolved) })
	if within < 0 {
		return nil, errFileOutside
	}
	opened, err := openWithin(folders[within], resolved)
	if err != nil {
		return nil, errNoFile
	}
	return opened, nil
}

func openWithin(folder, file string) (*os.File, error) {
	relative, err := filepath.Rel(folder, file)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	details, err := root.Stat(relative)
	if err != nil {
		return nil, err
	}
	if !details.Mode().IsRegular() {
		return nil, fs.ErrInvalid
	}
	return root.Open(relative)
}

func checkBuild(build *os.File) (int64, error) {
	details, err := build.Stat()
	switch {
	case err != nil:
		return 0, errNoFile
	case details.Size() > nodelink.LargestBuild:
		return 0, errBuildTooBig
	}
	packed, err := zip.NewReader(build, details.Size())
	if err != nil || !slices.ContainsFunc(packed.File, func(part *zip.File) bool { return part.Name == manifestOfApp }) {
		return 0, errNotABuild
	}
	return details.Size(), nil
}
