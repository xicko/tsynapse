package nodelink

import "testing"

func TestOnlyANumberNamesAPhoneOnACable(t *testing.T) {
	t.Parallel()
	if transport, isOnCable := CableIn(OnCable("7")); !isOnCable || transport != "7" {
		t.Fatalf("the cable is %q, %v", transport, isOnCable)
	}
	for _, serial := range []string{"", "7", "100.64.0.7:5555", "0123456789ABCDEF", "cable:", "cable:-1", "cable:7 -a", "cable:7:5555", "xcable:7"} {
		if transport, isOnCable := CableIn(serial); isOnCable || transport != "" {
			t.Errorf("%q names the cable %q", serial, transport)
		}
	}
}
