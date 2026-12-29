package explorer

import "os"

const keepsMarks = false

func missingMarks(_, _ *os.File) error {
	return nil
}

func marksOutside(*os.File) error {
	return nil
}

func keepMarks(_, _ *os.File) error {
	return nil
}

func keepRules(_, _ *os.File) error {
	return nil
}

func forbids(*os.File) bool {
	return true
}

func clone(*os.File, *os.Root, string) (*os.File, bool) {
	return nil, false
}

func withoutTwins(_ *os.Root, _ *os.File, names []string) []string {
	return names
}
