package main

import (
	"bufio"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/xicko/tsynapse/server/internal/ownerkey"
)

const (
	ownerKeyDescription = `Usage: sudo tsyn owner-key --allow key

Lets the key of your phone allow a session without checks on this computer. The
app shows the whole command. Without an option it says what is allowed now.

`
	ownerKeyQuestion = `With this key, your phone can let an agent on this computer work without any
check. Each time it needs your fingerprint.

  %s

Does the app on your phone show the same code? Type yes: `
)

var errOtherCode = errors.New("nothing was allowed")

func runOwnerKey(_ context.Context, arguments []string, input io.Reader, output io.Writer) error {
	place, err := ownerkey.ThisComputer()
	if err != nil {
		return err
	}
	return changeOwnerKeys(place, arguments, input, output)
}

func changeOwnerKeys(place ownerkey.Place, arguments []string, input io.Reader, output io.Writer) error {
	options := newOptions("owner-key", output)
	allowed := options.String("allow", "", "the `key` that the app on your phone shows")
	forget := options.Bool("forget", false, "forget every key, so nothing can be allowed any more")
	options.Usage = func() {
		_, _ = io.WriteString(output, ownerKeyDescription)
		options.PrintDefaults()
	}
	if err := parse(options, arguments); err != nil {
		return err
	}
	if *forget {
		return place.ForgetAll()
	}
	if *allowed != "" {
		return allowOwnerKey(place, *allowed, input, output)
	}
	keys, err := place.KeysFor(ownerkey.WithoutChecks)
	if err != nil {
		return err
	}
	for _, key := range keys {
		if _, err := fmt.Fprintln(output, key.Code()); err != nil {
			return err
		}
	}
	return nil
}

func allowOwnerKey(place ownerkey.Place, given string, input io.Reader, output io.Writer) error {
	encoded, err := base64.StdEncoding.DecodeString(given)
	if err != nil {
		return ownerkey.ErrNoKey
	}
	key, err := ownerkey.ParsePublicKey(encoded)
	if err != nil {
		return err
	}
	if err := place.MayChange(); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(output, ownerKeyQuestion, key.Code()); err != nil {
		return err
	}
	answer, err := bufio.NewReader(input).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("read the answer: %w", err)
	}
	if strings.TrimSpace(answer) != "yes" {
		return errOtherCode
	}
	return place.Allow(key, ownerkey.WithoutChecks)
}
