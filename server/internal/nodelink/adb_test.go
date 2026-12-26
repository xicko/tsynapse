package nodelink

import "testing"

func TestOnlyAServerAndANumberNameAPhoneOnACable(t *testing.T) {
	t.Parallel()
	want := Cable{Server: "K7Q2M9XWABCD", Transport: "7"}
	if cable, isOnCable := CableIn(OnCable(want.String())); !isOnCable || cable != want {
		t.Fatalf("the cable is %+v, %v", cable, isOnCable)
	}
	for _, serial := range []string{"", "7", "100.64.0.7:5555", "0123456789ABCDEF", "cable:", "cable:7", "cable:-7", "cable:K7-", "cable:K7--7", "cable:K7-7 -a", "cable:K7-7:5555", "xcable:K7-7"} {
		if cable, isOnCable := CableIn(serial); isOnCable || cable != (Cable{}) {
			t.Errorf("%q names the cable %+v", serial, cable)
		}
	}
}
