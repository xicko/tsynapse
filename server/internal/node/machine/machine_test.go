package machine

import (
	"testing"
	"testing/fstest"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestParseHardware(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		output string
		kind   nodelink.MachineKind
		model  string
	}{
		"apple chip": {`{"SPHardwareDataType":[{"chip_type":"Apple M9","machine_model":"Mac99,1","machine_name":"Mac mini"}]}`, nodelink.KindDesktop, "Mac mini M9"},
		"laptop":     {`{"SPHardwareDataType":[{"chip_type":"Apple M8 Pro","machine_name":"MacBook Pro"}]}`, nodelink.KindLaptop, "MacBook Pro M8 Pro"},
		"intel":      {`{"SPHardwareDataType":[{"cpu_type":"Quad-Core Intel Core i7","machine_name":"MacBook Pro"}]}`, nodelink.KindLaptop, "MacBook Pro"},
		"nothing":    {`{"SPHardwareDataType":[]}`, nodelink.KindUnknown, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			kind, model, err := parseHardware([]byte(test.output))
			if err != nil || kind != test.kind || model != test.model {
				t.Fatalf("got %q, %q, %v", kind, model, err)
			}
		})
	}
	if _, _, err := parseHardware([]byte("hdiutil: no")); err == nil {
		t.Fatal("text that is not JSON was accepted")
	}
}

func files(contents map[string]string) fstest.MapFS {
	system := fstest.MapFS{}
	for name, content := range contents {
		system[name] = &fstest.MapFile{Data: []byte(content)}
	}
	return system
}

func TestReadLinux(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		files map[string]string
		want  nodelink.Machine
	}{
		"a laptop": {
			map[string]string{
				board + "chassis_type": "10\n", board + "sys_vendor": "Dell Inc.\n", board + "product_name": "Example 13\n",
				"etc/os-release":   "NAME=\"Ubuntu\"\nPRETTY_NAME=\"Ubuntu 26.04 LTS\"\n",
				"etc/machine-info": "PRETTY_HOSTNAME='Work laptop'\n",
			},
			nodelink.Machine{Kind: nodelink.KindLaptop, Model: "Dell Example 13", System: "Ubuntu 26.04 LTS", ChosenName: "Work laptop"},
		},
		"a computer from parts": {
			map[string]string{
				board + "chassis_type": "3\n", board + "sys_vendor": "To Be Filled By O.E.M.\n", board + "product_name": "System Product Name\n",
				"etc/os-release": "PRETTY_NAME=Arch\n",
			},
			nodelink.Machine{Kind: nodelink.KindDesktop, System: "Arch"},
		},
		"a server for rent": {
			map[string]string{
				board + "chassis_type": "1\n", board + "sys_vendor": "Example\n", board + "product_name": "Cloud Server\n",
				"etc/os-release": "PRETTY_NAME=\"Debian GNU/Linux 13 (trixie)\"\n",
			},
			nodelink.Machine{Kind: nodelink.KindServer, Model: "Example Cloud Server", System: "Debian GNU/Linux 13 (trixie)"},
		},
		"a small board": {
			map[string]string{"proc/device-tree/model": "Raspberry Pi 5 Model B Rev 1.0\x00"},
			nodelink.Machine{Kind: nodelink.KindUnknown, Model: "Raspberry Pi 5 Model B Rev 1.0", System: "Linux"},
		},
		"a maker with the name in another place": {
			map[string]string{
				board + "chassis_type": "10\n", board + "sys_vendor": "LENOVO\n",
				board + "product_name": "20AA000AUS\n", board + "product_version": "ThinkPad Example 1\n",
			},
			nodelink.Machine{Kind: nodelink.KindLaptop, Model: "Lenovo ThinkPad Example 1", System: "Linux"},
		},
		"nothing to read": {nil, nodelink.Machine{Kind: nodelink.KindUnknown, System: "Linux"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := readLinux(files(test.files)); got != test.want {
				t.Fatalf("got %+v, want %+v", got, test.want)
			}
		})
	}
}

func TestWindowsFacts(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		facts windowsFacts
		want  nodelink.Machine
	}{
		"a desktop": {
			windowsFacts{maker: "ASUSTeK COMPUTER INC.", product: "EXAMPLE TOWER", version: "System Version", build: 26100, edition: 1, release: "24H2", role: 1},
			nodelink.Machine{Kind: nodelink.KindDesktop, Model: "ASUS EXAMPLE TOWER", System: "Windows 11 24H2"},
		},
		"a laptop": {
			windowsFacts{maker: "LENOVO", product: "82AA", version: "Legion Example 2", build: 19045, edition: 1, release: "22H2", role: 2},
			nodelink.Machine{Kind: nodelink.KindLaptop, Model: "Lenovo Legion Example 2", System: "Windows 10 22H2"},
		},
		"a server": {
			windowsFacts{maker: "HP", product: "HP Example Server", build: 20348, edition: 3, release: "21H2", role: 4},
			nodelink.Machine{Kind: nodelink.KindServer, Model: "HP Example Server", System: "Windows Server 21H2"},
		},
		"nothing to read": {windowsFacts{}, nodelink.Machine{Kind: nodelink.KindUnknown, System: "Windows"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := test.facts.machine(); got != test.want {
				t.Fatalf("got %+v, want %+v", got, test.want)
			}
		})
	}
}

func TestReadThisComputer(t *testing.T) {
	t.Parallel()
	if found := Read(t.Context()); found.System == "" || found.Kind == "" {
		t.Fatalf("got %+v", found)
	}
}
