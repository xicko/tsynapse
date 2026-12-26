package agent

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	claudePictureLimit  = 7_500_000
	claudePicturesLimit = 20_000_000

	filesHeading       = "Files that came with this message:"
	answerFilesHeading = "Files that came with this answer:"
	filesMissing       = "Pictures or files came with this answer, but they did not reach this computer. Say so."
	patternSigns       = `*?[]!#\`
)

var shownPictures = []string{"image/gif", "image/jpeg", "image/png", "image/webp"}

type claudePart struct {
	Type   string        `json:"type"`
	Text   string        `json:"text,omitempty"`
	Source *claudeSource `json:"source,omitempty"`
}

type claudeSource struct {
	Type      string `json:"type"`
	MediaType string `json:"media_type"`
	Data      string `json:"data"`
}

func (p prompt) withFiles(files []attached) string {
	return withList(joined(p.preface, p.text), filesHeading, files)
}

func withList(text, heading string, files []attached) string {
	if len(files) == 0 {
		return text
	}
	lines := []string{heading}
	for _, file := range files {
		lines = append(lines, "- "+file.path)
	}
	list := strings.Join(lines, "\n")
	if strings.TrimSpace(text) == "" {
		return list
	}
	return text + "\n\n" + list
}

func claudeContent(said prompt) (any, error) {
	if len(said.attached) == 0 {
		return said.withFiles(nil), nil
	}
	var parts []claudePart
	var files []attached
	total := int64(0)
	for _, file := range said.attached {
		if !slices.Contains(shownPictures, file.mediaType) || file.size > claudePictureLimit || total+file.size > claudePicturesLimit {
			files = append(files, file)
			continue
		}
		total += file.size
		content, err := os.ReadFile(file.path)
		if err != nil {
			return nil, fmt.Errorf("read a picture for the agent: %w", withoutPath(err))
		}
		parts = append(parts, claudePart{Type: "image", Source: &claudeSource{
			Type: "base64", MediaType: file.mediaType, Data: base64.StdEncoding.EncodeToString(content),
		}})
	}
	if text := said.withFiles(files); strings.TrimSpace(text) != "" {
		parts = append(parts, claudePart{Type: "text", Text: text})
	}
	return parts, nil
}

func codexInputs(said prompt) []map[string]string {
	var pictures []map[string]string
	var files []attached
	for _, file := range said.attached {
		if slices.Contains(shownPictures, file.mediaType) {
			pictures = append(pictures, map[string]string{"type": "localImage", "path": file.path})
			continue
		}
		files = append(files, file)
	}
	text := said.withFiles(files)
	if text == "" && len(pictures) > 0 {
		return pictures
	}
	return append([]map[string]string{{"type": "text", "text": text}}, pictures...)
}

func (r run) claudePermissions() map[string]any {
	var allowed []string
	if rule := claudeReadRule(r.attachments); rule != "" {
		allowed = append(allowed, rule)
	}
	if r.crew != nil {
		allowed = append(allowed, claudeCrewRule)
	}
	permissions := map[string]any{"disableBypassPermissionsMode": "disable"}
	if len(allowed) > 0 {
		permissions["allow"] = allowed
	}
	return permissions
}

func claudeReadRule(folder string) string {
	place := filepath.ToSlash(folder)
	if place == "" || strings.ContainsAny(place, patternSigns) {
		return ""
	}
	if drive, rest, found := strings.Cut(place, ":"); found && len(drive) == 1 {
		place = "/" + strings.ToLower(drive) + rest
	}
	if !strings.HasPrefix(place, "/") || strings.HasPrefix(place, "//") {
		return ""
	}
	return "Read(/" + place + "/**)"
}
