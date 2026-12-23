package main

import (
	"errors"
	"fmt"
	"io"
	"os"
)

const usage = "usage: macos-minimum <newest allowed version> <program>...\n"

func main() {
	if len(os.Args) < 3 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if err := check(os.Args[1], os.Args[2:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "macos-minimum:", err)
		os.Exit(1)
	}
}

func check(newest string, paths []string, output io.Writer) error {
	limit, err := parseVersion(newest)
	if err != nil {
		return err
	}
	var problems []error
	for _, path := range paths {
		programs, err := readPrograms(path)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", path, err))
			continue
		}
		for _, program := range programs {
			if program.minimum > limit {
				problems = append(problems, fmt.Errorf("%s for %s needs macOS %s, the limit is %s", path, program.processor, program.minimum, limit))
				continue
			}
			if _, err := fmt.Fprintf(output, "%s for %s runs on macOS %s and newer\n", path, program.processor, program.minimum); err != nil {
				return err
			}
		}
	}
	return errors.Join(problems...)
}
