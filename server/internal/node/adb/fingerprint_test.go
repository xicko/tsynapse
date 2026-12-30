package adb

import "testing"

func TestTheFingerprintIsTheOneThatAndroidShows(t *testing.T) {
	t.Parallel()
	const want = "BB:74:7B:3D:F3:13:0F:E1:CA:4A:FA:93:FB:7D:97:C9"
	for name, publicKey := range map[string]string{
		"with a name":    "QUJDREVGRw== someone@desk\n",
		"without a name": "QUJDREVGRw==",
	} {
		if got, err := fingerprintOf(publicKey); err != nil || got != want {
			t.Errorf("%s: fingerprint = %q, %v, want %q", name, got, err, want)
		}
	}
	if got, err := fingerprintOf("not a key"); err == nil {
		t.Errorf("a broken key has the fingerprint %q", got)
	}
}
