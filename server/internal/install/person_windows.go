package install

import (
	"errors"
	"os"
)

type console struct {
	*os.File
	screen *os.File
}

func (c console) Write(text []byte) (int, error) { return c.screen.Write(text) }

func (c console) Close() error { return errors.Join(c.File.Close(), c.screen.Close()) }

func openKeyboard() (person, bool) {
	keyboard, err := os.OpenFile("CONIN$", os.O_RDWR, 0)
	if err != nil {
		return nil, false
	}
	screen, err := os.OpenFile("CONOUT$", os.O_RDWR, 0)
	if err != nil {
		_ = keyboard.Close()
		return nil, false
	}
	return console{File: keyboard, screen: screen}, true
}
