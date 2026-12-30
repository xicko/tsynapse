package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	codexServes    = "app-server"
	codexOption    = "--config"
	codexTrusted   = "trusted"
	codexUntrusted = "untrusted"
	codexNoLevel   = "asked-by-tsynapse"
	codexAsksTrust = 90
	codexOfProject = "project"
)

var (
	errCodexTrusts  = errors.New("its own settings trust this project, which could then run commands that nobody allowed. Take the project out of the config.toml of Codex, or install an older version")
	errCodexIgnores = errors.New("it did not take the setting that keeps a project from running its own commands. Install an older version")
)

type codexDistrust []string

func codexDistrustOf(directory string) (codexDistrust, error) {
	if !utf8.ValidString(directory) {
		return nil, errors.New("the name of the folder is not valid text")
	}
	var folders codexDistrust
	for folder := filepath.Clean(directory); ; folder = filepath.Dir(folder) {
		folders = append(folders, folder)
		if folder == filepath.Dir(folder) {
			return folders, nil
		}
	}
}

func (d codexDistrust) arguments() []string {
	projects := make([]string, 0, len(d))
	for _, folder := range d {
		projects = append(projects, tomlText(folder)+`={trust_level="`+codexUntrusted+`"}`)
	}
	return []string{codexServes, codexOption, "projects={" + strings.Join(projects, ",") + "}"}
}

func (d codexDistrust) settings() map[string]any {
	return d.at(codexUntrusted)
}

func (d codexDistrust) at(level string) map[string]any {
	projects := map[string]any{}
	for _, folder := range d {
		projects[folder] = map[string]string{"trust_level": level}
	}
	return map[string]any{"projects": projects}
}

func (d codexDistrust) question() map[string]any {
	return map[string]any{"cwd": d[0], "includeLayers": true}
}

func (d codexDistrust) proof() map[string]any {
	return map[string]any{"cwd": d[0], "ephemeral": true, "approvalPolicy": "never", "sandbox": "read-only", "config": d.at(codexNoLevel)}
}

func isCodexProof(failure error) bool {
	return failure != nil && strings.Contains(failure.Error(), codexNoLevel)
}

type codexTrust struct {
	Config struct {
		Projects map[string]struct {
			Level string `json:"trust_level"`
		} `json:"projects"`
	} `json:"config"`
	Layers []struct {
		Name struct {
			Type string `json:"type"`
		} `json:"name"`
		Disabled string `json:"disabledReason"`
	} `json:"layers"`
}

func (d codexDistrust) isTaken(told json.RawMessage, repository string) (bool, error) {
	var trust codexTrust
	if err := json.Unmarshal(told, &trust); err != nil {
		return false, fmt.Errorf("read the settings of codex: %w", err)
	}
	for _, layer := range trust.Layers {
		if layer.Name.Type == codexOfProject && layer.Disabled == "" {
			return false, errCodexTrusts
		}
	}
	if trust.Config.Projects[d[0]].Level == codexUntrusted {
		return true, nil
	}
	for folder, project := range trust.Config.Projects {
		isAbout := func(above string) bool { return strings.EqualFold(above, folder) }
		if project.Level == codexTrusted && (isAbout(repository) || slices.ContainsFunc(d, isAbout)) {
			return false, errCodexTrusts
		}
	}
	return false, nil
}

func (c *codexConversation) distrusts(then func()) {
	refuse := func(reason error) { c.run.report.fail(fmt.Sprintf("codex did not start: %s", reason)) }
	distrust, err := codexDistrustOf(c.run.directory)
	if err != nil {
		refuse(err)
		return
	}
	c.distrust = distrust
	c.call(readCodexSettings, distrust.question(), func(told json.RawMessage, failure error) {
		if failure != nil {
			refuse(failure)
			return
		}
		switch isTaken, err := distrust.isTaken(told, c.run.repository); {
		case err != nil:
			refuse(err)
		case isTaken:
			then()
		default:
			c.call("thread/start", distrust.proof(), func(_ json.RawMessage, failure error) {
				if !isCodexProof(failure) {
					refuse(errCodexIgnores)
					return
				}
				then()
			})
		}
	})
}

func (p probe) distrusts() error {
	var told json.RawMessage
	if err := p.call(codexAsksTrust, readCodexSettings, p.distrust.question(), &told); err != nil {
		return fmt.Errorf("ask codex for its settings: %w", err)
	}
	_, err := p.distrust.isTaken(told, "")
	return err
}

func newCodexOptions() *answers[bool] {
	return newAnswers(func(_ bool, failure error) time.Duration {
		if failure != nil {
			return failureLifetime
		}
		return versionLifetime
	})
}

func (e *Executor) codexLacksOption(ctx context.Context, program string) bool {
	ctx, cancel := within(ctx, versionPatience)
	defer cancel()
	lacks, err := e.codexOptions.get(ctx, program, func(ctx context.Context) (bool, error) {
		help, err := outputOf(ctx, program, codexServes, "--help")
		return err == nil && !hasOption(string(help), codexOption), err
	})
	return err == nil && lacks
}

func tomlText(text string) string {
	var quoted strings.Builder
	quoted.WriteByte('"')
	for _, character := range text {
		switch {
		case character == '"' || character == '\\':
			quoted.WriteByte('\\')
			quoted.WriteRune(character)
		case unicode.IsControl(character):
			fmt.Fprintf(&quoted, `\u%04X`, character)
		default:
			quoted.WriteRune(character)
		}
	}
	quoted.WriteByte('"')
	return quoted.String()
}
