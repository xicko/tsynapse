package vitals

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

type watched struct {
	files  fs.FS
	opened map[string]bool
}

func (w watched) Open(name string) (fs.File, error) {
	w.opened[name] = true
	return w.files.Open(name)
}

func TestOnlyTheSensorsOfTheProcessorAreRead(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		files map[string]string
		want  []stat
	}{
		"a computer with a graphics card and disks": {
			files: map[string]string{
				"hwmon/hwmon0/name": "amdgpu", "hwmon/hwmon0/temp1_input": "80000",
				"hwmon/hwmon1/name": "drivetemp", "hwmon/hwmon1/temp1_input": "41000",
				"hwmon/hwmon2/name": "coretemp", "hwmon/hwmon2/temp1_input": "58000", "hwmon/hwmon2/temp1_label": "Package id 0\n", "hwmon/hwmon2/temp1_crit": "100000",
				"thermal/thermal_zone0/type": "x86_pkg_temp", "thermal/thermal_zone0/temp": "59000",
			},
			want: []stat{{SensorKey: "coretemp_package_id_0", Temperature: 58, Critical: 100}},
		},
		"a small board": {
			files: map[string]string{
				"thermal/thermal_zone0/type": "gpu-thermal", "thermal/thermal_zone0/temp": "50000",
				"thermal/thermal_zone1/type": "cpu-thermal\n", "thermal/thermal_zone1/temp": "48300\n",
			},
			want: []stat{{SensorKey: "cpu-thermal_thermal_zone1", Temperature: 48.3}},
		},
		"two zones with one name": {
			files: map[string]string{"hwmon/hwmon0/name": "acpitz", "hwmon/hwmon0/temp1_input": "27800", "hwmon/hwmon0/temp2_input": "29800"},
			want:  []stat{{SensorKey: "acpitz_temp1", Temperature: 27.8}, {SensorKey: "acpitz_temp2", Temperature: 29.8}},
		},
		"a sensor that refuses": {files: map[string]string{"hwmon/hwmon0/name": "k10temp", "hwmon/hwmon0/temp1_input": ""}},
		"no sensors":            {},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			files := fstest.MapFS{}
			for path, content := range test.files {
				files[path] = &fstest.MapFile{Data: []byte(content)}
			}
			classes := watched{files: files, opened: map[string]bool{}}
			found, err := sensorsBelow(classes)
			if err != nil || len(found) != len(test.want) {
				t.Fatalf("it finds %+v, %v", found, err)
			}
			for place, want := range test.want {
				if found[place] != want {
					t.Errorf("it finds %+v and not %+v", found[place], want)
				}
			}
			for path := range classes.opened {
				if chip, isInput := strings.CutSuffix(path, "/temp1_input"); isInput && !isNamed(test.files[chip+"/name"]) {
					t.Errorf("it reads %s of %s", path, test.files[chip+"/name"])
				}
			}
		})
	}
}
