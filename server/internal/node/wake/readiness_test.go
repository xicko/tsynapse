package wake

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const desktopMac = `AC Power:
 Sleep On Power Button 1
 autorestart          0
 powernap             1
 networkoversleep     0
 disksleep            10
 sleep                0 (sleep prevented by Example, caffeinate)
 womp                 1
`

const portableMac = `Battery Power:
 Sleep On Power Button 1
 lowpowermode         0
 womp                 0
 tcpkeepalive         1
AC Power:
 Sleep On Power Button 1
 lowpowermode         0
 womp                 1
 tcpkeepalive         1
`

func wordsOf(checks []nodelink.WakeCheck) string {
	var words []string
	for _, check := range checks {
		words = append(words, strings.TrimSpace(string(check.Name)+" "+string(check.State)+" "+check.Card))
	}
	return strings.Join(words, ", ")
}

func TestWhatAMacAllows(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct{ settings, want string }{
		"a desktop Mac":                {desktopMac, "network-access ok"},
		"turned off":                   {strings.Replace(desktopMac, "womp                 1", "womp                 0", 1), "network-access missing"},
		"a MacBook":                    {portableMac, "network-access ok, battery limited"},
		"a MacBook that always wakes":  {strings.Replace(portableMac, "womp                 0", "womp                 1", 1), "network-access ok, battery ok"},
		"only the battery says so":     {strings.Replace(portableMac, "womp                 1", "", 1), "network-access unknown, battery limited"},
		"a Mac that does not know it":  {strings.Replace(desktopMac, "womp                 1", "", 1), "network-access unknown"},
		"another value":                {strings.Replace(desktopMac, "womp                 1", "womp                 on", 1), "network-access unknown"},
		"no answer":                    {"", "network-access unknown"},
		"an answer in another format":  {"pmset: something else\n womp 1\n", "network-access unknown"},
		"lines of Windows change none": {strings.ReplaceAll(desktopMac, "\n", "\r\n"), "network-access ok"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := wordsOf(macChecks(test.settings)); got != test.want {
				t.Fatalf("checks = %q, want %q", got, test.want)
			}
		})
	}
}

func TestWhatLinuxAllows(t *testing.T) {
	t.Parallel()
	wired := &card{name: "enp3s0", medium: nodelink.MediumWired}
	for name, test := range map[string]struct {
		files map[string]string
		wired *card
		want  string
	}{
		"turned on":              {map[string]string{"device/power/wakeup": "enabled"}, wired, "magic-packet ok enp3s0"},
		"turned off":             {map[string]string{"device/power/wakeup": "disabled"}, wired, "magic-packet missing enp3s0"},
		"it cannot wake":         {map[string]string{"device/power/wakeup": ""}, wired, "magic-packet unknown enp3s0"},
		"a card without a word":  {map[string]string{"ifindex": "2"}, wired, "magic-packet unknown enp3s0"},
		"only a wireless card":   {map[string]string{"device/power/wakeup": "enabled"}, nil, ""},
		"a word nobody knows":    {map[string]string{"device/power/wakeup": "sometimes"}, wired, "magic-packet unknown enp3s0"},
		"no folder for the card": {nil, wired, "magic-packet unknown enp3s0"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			class := networkClass(map[string]map[string]string{"enp3s0": test.files})
			if got := wordsOf(linuxChecks(class, test.wired)); got != test.want {
				t.Fatalf("checks = %q, want %q", got, test.want)
			}
		})
	}
	if got := wordsOf(linuxChecks(fstest.MapFS{}, wired)); got != "magic-packet unknown enp3s0" {
		t.Fatalf("without sysfs: %q", got)
	}
}

type recordedWindows struct {
	texts        map[string]string
	numbers      map[string]uint64
	capabilities []byte
	mayBeAllowed []string
	allowed      []string
}

func (w recordedWindows) Subkeys(path string) []string {
	var names []string
	for value := range w.texts {
		below, found := strings.CutPrefix(value, path+`\`)
		if name, _, _ := strings.Cut(below, `\`); found && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

func (w recordedWindows) Text(path, name string) (string, bool) {
	text, found := w.texts[path+`\`+name]
	return text, found
}

func (w recordedWindows) Number(path, name string) (uint64, bool) {
	number, found := w.numbers[path+`\`+name]
	return number, found
}

func (w recordedWindows) PowerCapabilities() []byte { return w.capabilities }

func (w recordedWindows) DevicesThatWake(allowed bool) []string {
	if allowed {
		return w.allowed
	}
	return w.mayBeAllowed
}

const (
	exampleID    = "{0E1A7E11-0000-4000-8000-00005E005301}"
	exampleModel = "Example Gigabit Network Connection #2"
)

func windowsAtWork() recordedWindows {
	capabilities := make([]byte, 76)
	capabilities[hibernationFile] = 1
	return recordedWindows{
		texts: map[string]string{
			networkCardsKey + `\0000\NetCfgInstanceId`:             "{0E1A7E11-0000-4000-8000-00005E0053AA}",
			networkCardsKey + `\0000\*WakeOnMagicPacket`:           "0",
			networkCardsKey + `\0007\NetCfgInstanceId`:             strings.ToLower(exampleID),
			networkCardsKey + `\0007\*WakeOnMagicPacket`:           "1",
			networkCardsKey + `\0007\*ModernStandbyWoLMagicPacket`: "0",
			networkCardsKey + `\Properties\Example`:                "",
		},
		numbers:      map[string]uint64{fastStartupKey + `\HiberbootEnabled`: 0},
		capabilities: capabilities,
		mayBeAllowed: []string{"Example Keyboard", exampleModel, "Example Gigabit Network Connection"},
		allowed:      []string{"Example Keyboard", exampleModel},
	}
}

func TestWhatWindowsAllows(t *testing.T) {
	t.Parallel()
	const right = "magic-packet ok Ethernet, may-wake ok Ethernet, fast-startup ok"
	wired := card{name: "Ethernet", model: exampleModel, id: exampleID, medium: nodelink.MediumWired}
	for name, test := range map[string]struct {
		change func(found *recordedWindows, wired *card)
		want   string
	}{
		"everything is right": {func(*recordedWindows, *card) {}, right},
		"Fast Startup is on": {func(found *recordedWindows, _ *card) {
			found.numbers[fastStartupKey+`\HiberbootEnabled`] = 1
		}, "magic-packet ok Ethernet, may-wake ok Ethernet, fast-startup missing"},
		"Fast Startup needs hibernation": {func(found *recordedWindows, _ *card) {
			found.numbers[fastStartupKey+`\HiberbootEnabled`] = 1
			found.capabilities[hibernationFile] = 0
		}, right},
		"a policy turns Fast Startup on": {func(found *recordedWindows, _ *card) {
			found.numbers[startupPolicyKey+`\HiberbootEnabled`] = 1
		}, "magic-packet ok Ethernet, may-wake ok Ethernet, fast-startup missing"},
		"nothing about Fast Startup": {func(found *recordedWindows, _ *card) {
			clear(found.numbers)
		}, "magic-packet ok Ethernet, may-wake ok Ethernet, fast-startup unknown"},
		"the card ignores the packet": {func(found *recordedWindows, _ *card) {
			found.texts[networkCardsKey+`\0007\*WakeOnMagicPacket`] = "0"
		}, "magic-packet missing Ethernet, may-wake ok Ethernet, fast-startup ok"},
		"the driver has no such setting": {func(found *recordedWindows, _ *card) {
			delete(found.texts, networkCardsKey+`\0007\*WakeOnMagicPacket`)
		}, "magic-packet unknown Ethernet, may-wake ok Ethernet, fast-startup ok"},
		"Modern Standby has a setting of its own": {func(found *recordedWindows, _ *card) {
			found.capabilities[modernStandby] = 1
		}, "magic-packet missing Ethernet, may-wake ok Ethernet, fast-startup ok"},
		"the card may not wake the computer": {func(found *recordedWindows, _ *card) {
			found.allowed = []string{"Example Keyboard", "Example Gigabit Network Connection"}
		}, "magic-packet ok Ethernet, may-wake missing Ethernet, fast-startup ok"},
		"the card has another name in that list": {func(found *recordedWindows, _ *card) {
			found.allowed, found.mayBeAllowed = []string{"Example Keyboard"}, []string{"Example Keyboard"}
		}, "magic-packet ok Ethernet, may-wake unknown Ethernet, fast-startup ok"},
		"nobody may read that list": {func(found *recordedWindows, _ *card) {
			found.mayBeAllowed, found.allowed = nil, nil
		}, "magic-packet ok Ethernet, may-wake unknown Ethernet, fast-startup ok"},
		"nothing may wake the computer": {func(found *recordedWindows, _ *card) {
			found.allowed = nil
		}, "magic-packet ok Ethernet, may-wake missing Ethernet, fast-startup ok"},
		"two cards of the same model": {func(found *recordedWindows, _ *card) {
			found.mayBeAllowed = append(found.mayBeAllowed, exampleModel+" (001)")
		}, "magic-packet ok Ethernet, may-wake unknown Ethernet, fast-startup ok"},
		"Windows does not say what it can do": {func(found *recordedWindows, _ *card) {
			found.capabilities = nil
		}, "magic-packet unknown Ethernet, may-wake ok Ethernet, fast-startup unknown"},
		"the card is not in the registry": {func(_ *recordedWindows, wired *card) {
			wired.id = "{0E1A7E11-0000-4000-8000-00005E0053BB}"
		}, "magic-packet unknown Ethernet, may-wake ok Ethernet, fast-startup ok"},
		"nothing can be read": {func(found *recordedWindows, wired *card) {
			*found, wired.id, wired.model = recordedWindows{}, "", ""
		}, "magic-packet unknown Ethernet, may-wake unknown Ethernet, fast-startup unknown"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			system, own := windowsAtWork(), wired
			test.change(&system, &own)
			if got := wordsOf(windowsChecks(system, &own)); got != test.want {
				t.Fatalf("checks = %q, want %q", got, test.want)
			}
		})
	}
	if got := wordsOf(windowsChecks(windowsAtWork(), nil)); got != "fast-startup ok" {
		t.Fatalf("without a cable: %q", got)
	}
}

func TestTheCableComesFirst(t *testing.T) {
	t.Parallel()
	router := localNetwork{router: hardwareAddress(t, "00:00:5e:00:53:ff")}
	unrouted := card{name: "Ethernet 2", medium: nodelink.MediumWired, networks: []localNetwork{{}}}
	wired := card{name: "Ethernet", medium: nodelink.MediumWired, networks: []localNetwork{router}}
	wireless := card{name: "Wi-Fi", medium: nodelink.MediumWireless, networks: []localNetwork{router}}
	for name, test := range map[string]struct {
		cards  []card
		system string
		asked  string
		want   string
	}{
		"a cable":                  {[]card{wireless, unrouted, wired}, "darwin", "Ethernet", "cable ok Ethernet"},
		"a cable without a router": {[]card{unrouted, wireless}, "linux", "Ethernet 2", "cable ok Ethernet 2"},
		"only Wi-Fi":               {[]card{wireless}, "windows", "", "cable missing Wi-Fi"},
		"a Mac on Wi-Fi":           {[]card{wireless}, "darwin", "", "cable limited Wi-Fi"},
		"a card of unknown kind":   {[]card{{name: "tty", medium: nodelink.MediumUnknown, networks: []localNetwork{router}}}, "darwin", "", "cable unknown"},
		"no network":               {nil, "darwin", "", "cable unknown"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			asked := ""
			executor := &Executor{system: test.system, read: func(_ context.Context, wired *card) []nodelink.WakeCheck {
				if wired != nil {
					asked = wired.name
				}
				return nil
			}}
			if got := wordsOf(executor.readiness(t.Context(), test.cards).Checks); got != test.want || asked != test.asked {
				t.Fatalf("checks = %q for %q, want %q for %q", got, asked, test.want, test.asked)
			}
		})
	}
}

func TestReadinessIsToldAtTheStartAndSeldom(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		cards, hub := &changingCards{found: oneCard(t, "192.0.2.17/24")}, &hubOfReports{}
		startReporting(t, cards, hub)
		want := []string{"cable ok eth0"}
		if got := hub.takeReadiness(nil); !slices.Equal(got, want) {
			t.Fatalf("at the start: %q", got)
		}
		time.Sleep(readInterval - time.Second)
		synctest.Wait()
		if got := hub.takeReadiness(errors.New("the hub is busy")); len(got) != 0 {
			t.Fatalf("too often: %q", got)
		}
		time.Sleep(2 * time.Second)
		synctest.Wait()
		if got := hub.takeReadiness(nil); !slices.Equal(got, want) {
			t.Fatalf("the next time: %q", got)
		}
		time.Sleep(retryInterval)
		synctest.Wait()
		if got := hub.takeReadiness(nodelink.Errorf(nodelink.CodeUnknownMethod, "no such method")); !slices.Equal(got, want) {
			t.Fatalf("after a failure: %q", got)
		}
		time.Sleep(readInterval)
		synctest.Wait()
		if got := hub.takeReadiness(nil); !slices.Equal(got, want) {
			t.Fatalf("the last one: %q", got)
		}
		hub.take(nil)
		time.Sleep(2 * time.Hour)
		synctest.Wait()
		if got := hub.takeReadiness(nil); len(got) != 0 {
			t.Fatalf("an old hub is still told: %q", got)
		}
		if got := hub.take(nil); len(got) == 0 {
			t.Fatal("an old hub hears no more about the cards")
		}
	})
}
