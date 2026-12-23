package main

import (
	"bytes"
	"debug/macho"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func command(words ...uint32) []byte {
	encoded := []byte{}
	for _, word := range append([]uint32{words[0], uint32(4 * (len(words) + 1))}, words[1:]...) {
		encoded = binary.LittleEndian.AppendUint32(encoded, word)
	}
	return encoded
}

func builtFor(platform, major, minor uint32) []byte {
	return command(commandBuildVersion, platform, major<<16|minor<<8, 15<<16, 0)
}

func single(processor macho.Cpu, commands ...[]byte) []byte {
	loads := bytes.Join(commands, nil)
	encoded := []byte{}
	for _, word := range []uint32{macho.Magic64, uint32(processor), 0, uint32(macho.TypeExec), uint32(len(commands)), uint32(len(loads)), 0, 0} {
		encoded = binary.LittleEndian.AppendUint32(encoded, word)
	}
	return append(encoded, loads...)
}

func universal(intel, apple []byte) []byte {
	const first, second = 4096, 8192
	encoded := []byte{}
	for _, word := range []uint32{
		macho.MagicFat, 2,
		uint32(macho.CpuAmd64), 3, first, uint32(len(intel)), 12,
		uint32(macho.CpuArm64), 0, second, uint32(len(apple)), 12,
	} {
		encoded = binary.BigEndian.AppendUint32(encoded, word)
	}
	file := make([]byte, second+len(apple))
	copy(file, encoded)
	copy(file[first:], intel)
	copy(file[second:], apple)
	return file
}

func TestAProgramThatNeedsANewerSystemIsRefused(t *testing.T) {
	t.Parallel()
	monterey, ventura := builtFor(platformMacOS, 12, 0), builtFor(platformMacOS, 13, 0)
	unrelated := command(0x1b, 1, 2, 3, 4)
	for name, test := range map[string]struct {
		content []byte
		refusal string
	}{
		"exactly the limit":            {single(macho.CpuArm64, unrelated, monterey), ""},
		"an older one":                 {single(macho.CpuAmd64, builtFor(platformMacOS, 10, 15)), ""},
		"the old way to name it":       {single(macho.CpuAmd64, command(commandMinimumMacOS, 12<<16, 15<<16)), ""},
		"the old way and too new":      {single(macho.CpuAmd64, command(commandMinimumMacOS, 13<<16, 15<<16)), "needs macOS 13.0, the limit is 12.0"},
		"the next system":              {single(macho.CpuArm64, unrelated, ventura), "CpuArm64 needs macOS 13.0, the limit is 12.0"},
		"a later update of the limit":  {single(macho.CpuArm64, builtFor(platformMacOS, 12, 3)), "needs macOS 12.3"},
		"both processors":              {universal(single(macho.CpuAmd64, monterey), single(macho.CpuArm64, monterey)), ""},
		"one of two processors":        {universal(single(macho.CpuAmd64, monterey), single(macho.CpuArm64, ventura)), "CpuArm64 needs macOS 13.0"},
		"a program for another system": {single(macho.CpuArm64, builtFor(2, 12, 0)), "platform 2"},
		"a program without a version":  {single(macho.CpuArm64, unrelated), "does not name"},
		"a file that is no program":    {[]byte("#!/bin/sh\n"), "invalid magic number"},
		"an empty file":                {nil, "reading magic number"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "program")
			if err := os.WriteFile(path, test.content, 0o600); err != nil {
				t.Fatal(err)
			}
			err := check("12.0", []string{path}, &bytes.Buffer{})
			if (err == nil) != (test.refusal == "") || (err != nil && !strings.Contains(err.Error(), test.refusal)) {
				t.Fatalf("check() = %v, want %q", err, test.refusal)
			}
		})
	}
}

func TestEveryProgramIsLookedAt(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	write := func(name string, major uint32) string {
		path := filepath.Join(folder, name)
		if err := os.WriteFile(path, single(macho.CpuArm64, builtFor(platformMacOS, major, 0)), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	var output bytes.Buffer
	err := check("12.0", []string{write("new", 14), filepath.Join(folder, "missing"), write("old", 12), write("newer", 15)}, &output)
	for _, wanted := range []string{"new for CpuArm64 needs macOS 14.0", "missing", "newer for CpuArm64 needs macOS 15.0"} {
		if err == nil || !strings.Contains(err.Error(), wanted) {
			t.Errorf("check() = %v, want %q in it", err, wanted)
		}
	}
	if want := "old for CpuArm64 runs on macOS 12.0 and newer\n"; !strings.HasSuffix(output.String(), want) {
		t.Errorf("the output is %q, want %q", output.String(), want)
	}
}

func TestTheLimitMustBeAVersion(t *testing.T) {
	t.Parallel()
	for _, text := range []string{"", "12", "twelve", "12.0.1", "12.x", "-1.0"} {
		if limit, err := parseVersion(text); err == nil {
			t.Errorf("%q was read as %s", text, limit)
		}
	}
}
