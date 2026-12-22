package config

import "testing"

func TestLoadHub(t *testing.T) {
	cases := map[string]struct {
		environment map[string]string
		valid       bool
	}{
		"production on a tailnet address": {
			map[string]string{"TSYN_LISTEN": "100.64.0.1:7420", "TSYN_ALLOWED_LOGINS": "me@example.com"}, true,
		},
		"development on loopback":   {map[string]string{"TSYN_ENV": "development"}, true},
		"production without logins": {map[string]string{}, false},
		"every interface": {
			map[string]string{"TSYN_LISTEN": "0.0.0.0:7420", "TSYN_ALLOWED_LOGINS": "me@example.com"}, false,
		},
		"development off loopback": {
			map[string]string{"TSYN_ENV": "development", "TSYN_LISTEN": "100.64.0.1:7420"}, false,
		},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			t.Setenv("TSYN_DATABASE_URL", "postgres://localhost/tsynapse")
			for key, value := range testCase.environment {
				t.Setenv(key, value)
			}
			_, err := LoadHub()
			if (err == nil) != testCase.valid {
				t.Fatalf("LoadHub() error = %v, want valid = %v", err, testCase.valid)
			}
		})
	}
}
