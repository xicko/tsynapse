package push

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/xicko/tsynapse/server/internal/config"
)

const largestKeyFile = 64 << 10

func findCredentials(settings config.Hub) (string, error) {
	if settings.FCMCredentialsFile != "" || settings.CredentialsDir == "" {
		return settings.FCMCredentialsFile, nil
	}
	entries, err := os.ReadDir(settings.CredentialsDir)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("look for a key file: %w", err)
	}
	var found []string
	for _, entry := range entries {
		path := filepath.Join(settings.CredentialsDir, entry.Name())
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".json") && isServiceAccount(path) {
			found = append(found, path)
		}
	}
	if len(found) > 1 {
		return "", fmt.Errorf("%s hold keys, so name one in TSYN_FCM_CREDENTIALS_FILE", strings.Join(found, " and "))
	}
	return strings.Join(found, ""), nil
}

func isServiceAccount(path string) bool {
	file, err := os.Open(filepath.Clean(path))
	if err != nil {
		return false
	}
	defer func() { _ = file.Close() }()
	var key struct {
		Type    string `json:"type"`
		Project string `json:"project_id"`
	}
	err = json.NewDecoder(io.LimitReader(file, largestKeyFile)).Decode(&key)
	return err == nil && key.Type == "service_account" && key.Project != ""
}
