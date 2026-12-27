package secrecy

import "testing"

func TestNamesOfFilesWithSecrets(t *testing.T) {
	t.Parallel()
	for name, wanted := range map[string]bool{
		".env": true, "api/.env.local": true, "Production.ENV": true, "keys/id_ed25519": true, "id_ecdsa_sk": true, "server.pem": true, "app.keystore": true,
		"client_secret_1.json": true, ".env.example": false, "env.ts": false, "id_ed25519.pub": false, "secrets.go": false, "keyboard.ts": false,
	} {
		if got := IsSecretFile(name); got != wanted {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestKeysInsideFiles(t *testing.T) {
	t.Parallel()
	for text, wanted := range map[string]bool{
		"first\n-----BEGIN RSA PRIVATE KEY-----\n":           true,
		"const token = \"ghp_" + letters + "\"":              true,
		"key: AKIA" + "ABCDEFGHIJKLMNOP":                     true,
		"sk-ant-" + letters:                                  true,
		".sk-fading-circle-wrapper { color: red }":           false,
		"password = readFromKeychain(account)":               false,
		"-----BEGIN CERTIFICATE-----\n":                      false,
		"the names begin with ghp_ and are followed by more": false,
	} {
		if got := HasKey([]byte(text)); got != wanted {
			t.Errorf("%q: %v", text, got)
		}
	}
}

const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
