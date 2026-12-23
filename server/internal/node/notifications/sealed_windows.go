package notifications

import (
	"encoding/base64"
	"errors"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

var errNothingSealed = errors.New("the line is empty")

func seal(line []byte) ([]byte, error) {
	sealed, err := transformed(line, func(from, to *windows.DataBlob) error {
		return windows.CryptProtectData(from, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, to)
	})
	if err != nil {
		return nil, fmt.Errorf("encrypt a waiting notification: %w", err)
	}
	return base64.StdEncoding.AppendEncode(nil, sealed), nil
}

func unseal(line []byte) ([]byte, error) {
	sealed, err := base64.StdEncoding.AppendDecode(nil, line)
	if err != nil {
		return nil, fmt.Errorf("decode a waiting notification: %w", err)
	}
	opened, err := transformed(sealed, func(from, to *windows.DataBlob) error {
		return windows.CryptUnprotectData(from, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, to)
	})
	if err != nil {
		return nil, fmt.Errorf("decrypt a waiting notification: %w", err)
	}
	return opened, nil
}

func transformed(data []byte, transform func(from, to *windows.DataBlob) error) ([]byte, error) {
	if len(data) == 0 {
		return nil, errNothingSealed
	}
	from := windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}
	var to windows.DataBlob
	if err := transform(&from, &to); err != nil {
		return nil, err
	}
	defer func() { _, _ = windows.LocalFree(windows.Handle(unsafe.Pointer(to.Data))) }()
	return append([]byte(nil), unsafe.Slice(to.Data, to.Size)...), nil
}
