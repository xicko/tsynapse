//go:build darwin || linux

package agenttest

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func Seen(mediaType string, content []byte) string {
	return fmt.Sprintf("I see %s %x", mediaType, sha256.Sum256(content))
}

type claudeContent string

func (c *claudeContent) UnmarshalJSON(encoded []byte) error {
	var text string
	if json.Unmarshal(encoded, &text) == nil {
		*c = claudeContent(text)
		return nil
	}
	var parts []struct {
		Type   string `json:"type"`
		Text   string `json:"text"`
		Source struct {
			Type      string `json:"type"`
			MediaType string `json:"media_type"`
			Data      []byte `json:"data"`
		} `json:"source"`
	}
	if err := json.Unmarshal(encoded, &parts); err != nil {
		return err
	}
	var lines []string
	for _, part := range parts {
		switch {
		case part.Type == "text" && part.Text != "":
			lines = append(lines, part.Text)
		case part.Type == "image" && part.Source.Type == "base64" && len(part.Source.Data) > 0:
			lines = append(lines, "say "+Seen(part.Source.MediaType, part.Source.Data))
		default:
			return fmt.Errorf("a message has an unexpected part of type %q", part.Type)
		}
	}
	*c = claudeContent(strings.Join(lines, "\n"))
	return nil
}

type codexInput struct {
	Type string `json:"type"`
	Text string `json:"text"`
	Path string `json:"path"`
}

func scriptIn(inputs []codexInput) string {
	var lines []string
	for _, input := range inputs {
		switch {
		case input.Type == "text":
			lines = append(lines, input.Text)
		case input.Type == "localImage" && filepath.IsAbs(input.Path):
			lines = append(lines, "say "+Seen("localImage", readListed(input.Path)))
		default:
			must(fmt.Errorf("a turn has an unexpected input of type %q", input.Type))
		}
	}
	return strings.Join(lines, "\n")
}

func readListed(path string) []byte {
	folder, name := filepath.Split(path)
	content, err := fs.ReadFile(os.DirFS(folder), name)
	must(err)
	return content
}

func openListed(actor actor, script string) {
	for line := range strings.Lines(script) {
		path, listed := strings.CutPrefix(strings.TrimSpace(line), "- ")
		if !listed || !filepath.IsAbs(path) {
			continue
		}
		input, err := json.Marshal(map[string]string{"file_path": path, "command": "cat " + path})
		must(err)
		actor.use("Read", input)
		content := readListed(path)
		actor.say(fmt.Sprintf("%s has %s", filepath.Base(path), base64.StdEncoding.EncodeToString(content)))
	}
}

func isInside(folder, path string) bool {
	relative, err := filepath.Rel(folder, path)
	return err == nil && filepath.IsLocal(relative)
}

func (c *fakeClaude) reaches(tool string, input json.RawMessage) bool {
	var fields struct {
		Path string `json:"file_path"`
	}
	must(json.Unmarshal(input, &fields))
	if !filepath.IsAbs(fields.Path) {
		return true
	}
	folder, err := os.Getwd()
	must(err)
	if isInside(folder, fields.Path) {
		return true
	}
	resolved, err := filepath.EvalSymlinks(fields.Path)
	if err != nil {
		return false
	}
	for _, rule := range c.settings.Permissions.Allow {
		pattern, matches := strings.CutPrefix(rule, tool+"(/")
		allowed, matchesAll := strings.CutSuffix(pattern, "/**)")
		if matches && matchesAll && isInside(allowed, fields.Path) && isInside(allowed, resolved) {
			return true
		}
	}
	return false
}
