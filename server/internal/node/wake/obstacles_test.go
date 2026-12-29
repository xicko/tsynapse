package wake

import (
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestOnlyWhatACommandRepairsIsAnObstacle(t *testing.T) {
	t.Parallel()
	const (
		listens = `reg add HKLM\` + networkCardsKey + `\0007 /v *WakeOnMagicPacket /t REG_SZ /d 1 /f`
		standby = `reg add HKLM\` + networkCardsKey + `\0007 /v *ModernStandbyWoLMagicPacket /t REG_SZ /d 1 /f`
		wakes   = "powercfg /deviceenablewake " + exampleModel
		starts  = `reg add HKLM\` + fastStartupKey + ` /v HiberbootEnabled /t REG_DWORD /d 0 /f`
	)
	for name, test := range map[string]struct {
		change func(found *recordedWindows)
		want   []string
	}{
		"everything is right": {func(*recordedWindows) {}, nil},
		"everything is wrong": {func(found *recordedWindows) {
			found.texts[networkCardsKey+`\0007\*WakeOnMagicPacket`] = "0"
			found.numbers[fastStartupKey+`\HiberbootEnabled`] = 1
			found.allowed = nil
		}, []string{listens, wakes, starts}},
		"Modern Standby": {func(found *recordedWindows) { found.capabilities[modernStandby] = 1 }, []string{standby}},
		"a policy turns Fast Startup on": {func(found *recordedWindows) {
			found.numbers[startupPolicyKey+`\HiberbootEnabled`] = 1
		}, nil},
		"nothing can be read": {func(found *recordedWindows) { *found = recordedWindows{} }, nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			system := windowsAtWork()
			test.change(&system)
			var got []string
			for _, obstacle := range windowsObstacles(system, card{name: "Ethernet", model: exampleModel, id: exampleID, medium: nodelink.MediumWired}) {
				got = append(got, strings.Join(obstacle.Repair, " "))
			}
			if strings.Join(got, "\n") != strings.Join(test.want, "\n") {
				t.Errorf("it would run %q, not %q", got, test.want)
			}
		})
	}
}
