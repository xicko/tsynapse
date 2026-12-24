//go:build darwin || linux

package agenttest

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func runCommand(text string) {
	command := exec.CommandContext(context.Background(), "/bin/sh", "-c", text)
	command.Stderr = os.Stderr
	must(command.Run())
}

func (c *Computer) Repository(name string, files map[string]string) string {
	c.t.Helper()
	folder := c.Folder(name)
	c.Git(folder, "init", "-q", "-b", "main")
	for path, content := range files {
		Write(c.t, filepath.Join(folder, filepath.FromSlash(path)), content)
	}
	c.Git(folder, "add", "-A")
	c.Git(folder, "commit", "-q", "--allow-empty", "-m", "first")
	return folder
}

func (c *Computer) Git(folder string, arguments ...string) string {
	c.t.Helper()
	path, err := exec.LookPath("git")
	if err != nil {
		c.t.Skip("Git is not installed")
	}
	command := exec.CommandContext(c.t.Context(), path, arguments...)
	command.Dir = folder
	command.Env = []string{
		"HOME=" + c.Home, "PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=Someone", "GIT_AUTHOR_EMAIL=someone@example.com",
		"GIT_COMMITTER_NAME=Someone", "GIT_COMMITTER_EMAIL=someone@example.com",
	}
	output, err := command.CombinedOutput()
	if err != nil {
		c.t.Fatalf("git %v: %v\n%s", arguments, err, output)
	}
	return string(output)
}

func Write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
