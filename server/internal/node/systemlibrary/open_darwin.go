package systemlibrary

import (
	"fmt"

	"github.com/ebitengine/purego"
)

func Open(path string, functions map[string]any) error {
	library, err := purego.Dlopen(path, purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err != nil {
		return fmt.Errorf("open a library of the system: %w", err)
	}
	for name, function := range functions {
		symbol, err := purego.Dlsym(library, name)
		if err != nil {
			return fmt.Errorf("find %s: %w", name, err)
		}
		purego.RegisterFunc(function, symbol)
	}
	return nil
}
