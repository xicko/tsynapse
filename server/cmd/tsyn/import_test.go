package main

import (
	"context"
	"errors"
	"io"
	"maps"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const hidden = "hidden-word"

func setHub(t *testing.T) {
	t.Helper()
	t.Setenv("TSYN_ENV", "development")
	t.Setenv("TSYN_DATABASE_URL", "postgres://tsynapse:"+hidden+"@127.0.0.1:1/none?connect_timeout=1")
	t.Setenv("TZ", "UTC")
}

func TestTheImportExplainsItself(t *testing.T) {
	output := &strings.Builder{}
	if err := run(t.Context(), []string{"import-tsync", "--help"}, strings.NewReader(""), output); err != nil {
		t.Fatal(err)
	}
	for _, wanted := range []string{"--apply", "--storage", "--time-zone", "--device", "TSYN_IMPORT_MONGO_URI"} {
		if !strings.Contains(output.String(), wanted) {
			t.Errorf("the help does not name %s", wanted)
		}
	}
	output.Reset()
	if err := run(t.Context(), nil, strings.NewReader(""), output); err != nil || !strings.Contains(output.String(), "import-tsync") {
		t.Errorf("the usage does not name the import: %v", err)
	}
}

func TestTheImportRefusesWrongFlags(t *testing.T) {
	for name, test := range map[string]struct {
		arguments []string
		reason    string
	}{
		"an address as an argument": {[]string{"mongodb://me:" + hidden + "@127.0.0.1/tsync"}, "takes only flags"},
		"an address after a flag":   {[]string{"--apply", "mongodb://me:" + hidden + "@127.0.0.1/tsync"}, "takes only flags"},
		"an unknown flag":           {[]string{"--force"}, "not defined: -force"},
		"half a device":             {[]string{"--device", "1234="}, "expected two ids"},
		"the other half":            {[]string{"--device", "=nA"}, "expected two ids"},
		"a device without =":        {[]string{"--device", "1234"}, "expected two ids"},
		"a device named twice":      {[]string{"--device", "1=nA", "--device", "1=nB"}, "named twice"},
		"an unknown zone":           {[]string{"--time-zone", "Mars/Base"}, "not a time zone"},
		"the zone Local":            {[]string{"--time-zone", "Local"}, "time zone of this computer"},
	} {
		t.Run(name, func(t *testing.T) {
			setHub(t)
			t.Setenv("TSYN_IMPORT_MONGO_URI", "mongodb://me:"+hidden+"@127.0.0.1:1/tsync")
			err := run(t.Context(), append([]string{"import-tsync"}, test.arguments...), strings.NewReader(""), io.Discard)
			if err == nil || !strings.Contains(err.Error(), test.reason) {
				t.Fatalf("run() = %v, want an error with %q", err, test.reason)
			}
			if strings.Contains(err.Error(), hidden) {
				t.Fatalf("the error shows the password: %v", err)
			}
		})
	}
}

func TestTheFlagsOfTheImport(t *testing.T) {
	bare, err := parseImportFlags(nil)
	if err != nil || bare.apply || bare.storage != defaultStorage || bare.zone != "" || len(bare.devices) != 0 {
		t.Errorf("parseImportFlags() without flags = %+v, %v", bare, err)
	}
	chosen, err := parseImportFlags([]string{"--apply", "--storage", "folder", "--time-zone=Asia/Tokyo", "--device", "1=nA", "--device", "2=nA"})
	if err != nil || !chosen.apply || chosen.storage != "folder" || chosen.zone != "Asia/Tokyo" || !maps.Equal(chosen.devices, map[string]string{"1": "nA", "2": "nA"}) {
		t.Errorf("parseImportFlags() = %+v, %v", chosen, err)
	}
}

func TestTheAddressDoesNotStayInTheEnvironment(t *testing.T) {
	setHub(t)
	t.Setenv("TSYN_IMPORT_MONGO_URI", "mongodb://me:"+hidden+"@127.0.0.1:1/tsync")
	t.Setenv("TSYN_IMPORT_SUPABASE_URL", "https://sample.example")
	t.Setenv("TSYN_IMPORT_SUPABASE_SECRET_KEY", hidden)
	err := run(t.Context(), []string{"import-tsync"}, strings.NewReader(""), io.Discard)
	if err == nil || strings.Contains(err.Error(), hidden) {
		t.Fatalf("run() = %v, want an error without the password", err)
	}
	for _, name := range []string{"TSYN_IMPORT_MONGO_URI", "TSYN_IMPORT_SUPABASE_SECRET_KEY", "TSYN_DATABASE_URL"} {
		if _, found := os.LookupEnv(name); found {
			t.Errorf("%s stayed in the environment", name)
		}
	}
}

func TestWhereTheAddressComesFrom(t *testing.T) {
	if got, err := addressOfTsync(" mongodb://env ", strings.NewReader("mongodb://input\n")); got != "mongodb://env" || err != nil {
		t.Errorf("addressOfTsync() = %q, %v", got, err)
	}
	for _, input := range []string{"mongodb://input\n", " mongodb://input \r\nmore", "mongodb://input"} {
		if got, err := addressOfTsync("", strings.NewReader(input)); got != "mongodb://input" || err != nil {
			t.Errorf("addressOfTsync(%q) = %q, %v", input, got, err)
		}
	}
	for _, input := range []string{"", "\n", "  \nmongodb://second"} {
		if _, err := addressOfTsync("", strings.NewReader(input)); !errors.Is(err, errNoAddress) {
			t.Errorf("addressOfTsync(%q) = %v, want %v", input, err, errNoAddress)
		}
	}
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	if _, err := writer.WriteString("mongodb://piped\n"); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if got, err := addressOfTsync("", reader); got != "mongodb://piped" || err != nil {
		t.Errorf("addressOfTsync(pipe) = %q, %v", got, err)
	}
	keyboard, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer keyboard.Close()
	if _, err := addressOfTsync("", keyboard); !errors.Is(err, errTyped) {
		t.Errorf("addressOfTsync(device) = %v, want %v", err, errTyped)
	}
}

func TestTheZoneOfTsync(t *testing.T) {
	folder := t.TempDir()
	zones := filepath.Join(folder, "zoneinfo", "Europe")
	if err := os.MkdirAll(zones, 0o700); err != nil {
		t.Fatal(err)
	}
	copied := filepath.Join(folder, "copied")
	for _, path := range []string{filepath.Join(zones, "London"), copied} {
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(folder, "localtime")
	if err := os.Symlink(filepath.Join(zones, "London"), link); err != nil {
		t.Fatal(err)
	}
	for name, test := range map[string]struct{ chosen, environment, link, want string }{
		"the flag":                  {"Asia/Tokyo", "UTC", link, "Asia/Tokyo"},
		"the environment":           {"", "America/New_York", link, "America/New_York"},
		"a colon in it":             {"", ":UTC", link, "UTC"},
		"the computer":              {"", "", link, "Europe/London"},
		"a copy without a name":     {"", "", copied, ""},
		"no information":            {"", "", filepath.Join(folder, "none"), ""},
		"a zone that is not one":    {"", "Mars/Base", link, ""},
		"a zone that says nothing":  {"Local", "", link, ""},
		"a way out of the database": {"../../etc/passwd", "", link, ""},
	} {
		t.Run(name, func(t *testing.T) {
			zone, err := zoneOfTsync(test.chosen, test.environment, test.link)
			if (err == nil) != (test.want != "") || err == nil && zone.String() != test.want {
				t.Fatalf("zoneOfTsync() = %v, %v, want %q", zone, err, test.want)
			}
		})
	}
}

func TestSupabaseNeedsBothSettings(t *testing.T) {
	for _, secrets := range []importSecrets{{SupabaseURL: "https://sample.example"}, {SupabaseKey: hidden}} {
		if _, err := contentsOf(importFlags{}, secrets); !errors.Is(err, errHalfKey) {
			t.Errorf("contentsOf() = %v, want %v", err, errHalfKey)
		}
	}
	contents, err := contentsOf(importFlags{storage: "x"}, importSecrets{})
	if err != nil || contents.Supabase != nil {
		t.Errorf("contentsOf() = %v, %v, want no Supabase", contents, err)
	}
	contents, err = contentsOf(importFlags{storage: "x"}, importSecrets{SupabaseURL: "https://sample.example", SupabaseKey: hidden})
	if err != nil || contents.Supabase == nil {
		t.Errorf("contentsOf() = %v, %v, want Supabase", contents, err)
	}
	if _, err := contentsOf(importFlags{}, importSecrets{SupabaseURL: "http://sample.example", SupabaseKey: hidden}); err == nil {
		t.Error("the key would travel without encryption")
	}
}

func TestAStoppedCommandEnds(t *testing.T) {
	setHub(t)
	silent, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer silent.Close()
	t.Setenv("TSYN_DATABASE_URL", "postgres://"+silent.Addr().String()+"/none?sslmode=disable")
	t.Setenv("TSYN_IMPORT_MONGO_URI", "mongodb://127.0.0.1:1/tsync")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	ended := make(chan error, 1)
	go func() { ended <- run(ctx, []string{"import-tsync"}, strings.NewReader(""), io.Discard) }()
	waiting, err := silent.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer waiting.Close()
	select {
	case err := <-ended:
		t.Fatalf("the import did not wait for the database: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	cancel()
	select {
	case err := <-ended:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("run() = %v, want a cancellation", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the import goes on after it was stopped")
	}
}

func TestProgressIsNotShownAllTheTime(t *testing.T) {
	now := time.Now()
	output := &strings.Builder{}
	show := progressTo(output, func() time.Time { return now })
	show("files", 1)
	now = now.Add(progressInterval)
	show("files", 2)
	show("files", 3)
	if output.String() != "files: 2 so far\n" {
		t.Errorf("the progress is %q", output)
	}
}
