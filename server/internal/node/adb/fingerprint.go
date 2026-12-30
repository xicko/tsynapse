package adb

import (
	"crypto/md5"
	"encoding/base64"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const stateAsking = "unauthorized"

func (e *Executor) withFingerprint(devices []nodelink.ADBDevice) []nodelink.ADBDevice {
	for index := range devices {
		if devices[index].State != stateAsking {
			continue
		}
		fingerprint, err := e.fingerprint()
		if err != nil {
			e.logger.Debug("read the ADB key of this computer", "error", err)
			return devices
		}
		devices[index].Fingerprint = fingerprint
	}
	return devices
}

func ownFingerprint() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	key, err := fs.ReadFile(os.DirFS(home), ".android/adbkey.pub")
	if err != nil {
		return "", err
	}
	return fingerprintOf(string(key))
}

func fingerprintOf(publicKey string) (string, error) {
	encoded, _, _ := strings.Cut(strings.TrimSpace(publicKey), " ")
	key, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("decode the ADB key: %w", err)
	}
	sum := md5.Sum(key)
	return strings.ReplaceAll(fmt.Sprintf("% X", sum[:]), " ", ":"), nil
}
