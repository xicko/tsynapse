package comeback

import "testing"

func TestWhatBelongsToWindowsIsNotMissed(t *testing.T) {
	t.Parallel()
	for program, want := range map[string]bool{
		`C:\Windows\System32\svchost.exe -k netsvcs`: true,
		`"C:\WINDOWS\servicing\a.exe"`:               true,
		`%SystemRoot%\system32\b.exe`:                true,
		`\SystemRoot\System32\c.sys`:                 true,
		`"C:\Program Files\Database\bin\db.exe"`:     false,
		`C:\WindowsTools\d.exe`:                      false,
	} {
		if got := isPartOfWindows(program, `C:\Windows`); got != want {
			t.Errorf("%s is a part of Windows: %v", program, got)
		}
	}
}

func TestThisComputerNamesItsServicesAndItsStart(t *testing.T) {
	t.Parallel()
	if _, err := (&services{counts: map[string]bool{}}).list(t.Context()); err != nil {
		t.Error(err)
	}
	if start, err := startOfComputer(); err != nil || start == "" {
		t.Errorf("the start is %q, %v", start, err)
	}
}
