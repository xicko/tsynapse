package main

import (
	"debug/macho"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const (
	commandMinimumMacOS = 0x24
	commandBuildVersion = 0x32
	platformMacOS       = 1
)

type version uint32

func (v version) String() string {
	text := fmt.Sprintf("%d.%d", v>>16, v>>8&0xff)
	if patch := v & 0xff; patch != 0 {
		text += fmt.Sprintf(".%d", patch)
	}
	return text
}

func parseVersion(text string) (version, error) {
	var major uint16
	var minor uint8
	var rest string
	if fields, _ := fmt.Sscanf(text, "%d.%d%s", &major, &minor, &rest); fields != 2 {
		return 0, fmt.Errorf("%q is not a version such as 12.0", text)
	}
	return version(major)<<16 | version(minor)<<8, nil
}

type program struct {
	processor string
	minimum   version
}

func readPrograms(path string) (programs []program, err error) {
	file, err := os.OpenInRoot(filepath.Dir(path), filepath.Base(path))
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	return parsePrograms(file)
}

func parsePrograms(content io.ReaderAt) ([]program, error) {
	universal, err := macho.NewFatFile(content)
	if errors.Is(err, macho.ErrNotFat) {
		single, err := macho.NewFile(content)
		if err != nil {
			return nil, err
		}
		return describe(single)
	}
	if err != nil {
		return nil, err
	}
	var programs []program
	for _, part := range universal.Arches {
		described, err := describe(part.File)
		if err != nil {
			return nil, err
		}
		programs = append(programs, described...)
	}
	return programs, nil
}

func describe(file *macho.File) ([]program, error) {
	for _, load := range file.Loads {
		raw := load.Raw()
		if len(raw) < 16 {
			continue
		}
		switch file.ByteOrder.Uint32(raw) {
		case commandMinimumMacOS:
			return []program{{processor: file.Cpu.String(), minimum: version(file.ByteOrder.Uint32(raw[8:]))}}, nil
		case commandBuildVersion:
			if platform := file.ByteOrder.Uint32(raw[8:]); platform != platformMacOS {
				return nil, fmt.Errorf("the program is for platform %d, not for macOS", platform)
			}
			return []program{{processor: file.Cpu.String(), minimum: version(file.ByteOrder.Uint32(raw[12:]))}}, nil
		}
	}
	return nil, errors.New("the program does not name the macOS it needs")
}
