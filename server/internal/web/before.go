package web

import (
	"io/fs"
	"net/http"
	"strings"
	"sync"

	"github.com/xicko/tsynapse/server/internal/identity"
)

type versionBefore struct {
	files *library
	begun sync.Map
}

func newVersionBefore(root fs.FS) *versionBefore {
	if root == nil {
		return nil
	}
	return &versionBefore{files: newLibrary(root)}
}

func (v *versionBefore) has(name string) bool {
	return v != nil && exists(v.files.root, name)
}

func (v *versionBefore) begins(request *http.Request) (tag string, begins bool) {
	if v == nil || request.Method != http.MethodGet || isLoadedAgain(request.Header) {
		return "", false
	}
	caller, isKnown := identity.FromContext(request.Context())
	if !isKnown || caller.DeviceID == "" {
		return "", false
	}
	tag, isHere := v.tagIn(request.Header.Get("If-None-Match"))
	if !isHere {
		return "", false
	}
	_, hasBegun := v.begun.LoadOrStore(caller.DeviceID, struct{}{})
	return tag, !hasBegun
}

func isLoadedAgain(header http.Header) bool {
	return header.Get("Cache-Control") != "" || header.Get("Pragma") != ""
}

func (v *versionBefore) tagIn(asked string) (tag string, isHere bool) {
	if asked == "" {
		return "", false
	}
	for _, suffix := range []string{"", packings[0].suffix, packings[1].suffix} {
		name := entryPage + suffix
		info, err := fs.Stat(v.files.root, name)
		if err != nil {
			continue
		}
		hash, err := v.files.hash(name, info)
		if err == nil && strings.Contains(asked, `"`+hash+`"`) {
			return `"` + hash + `"`, true
		}
	}
	return "", false
}
