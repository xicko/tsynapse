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
	ownerKeyMeaning = `With a key, a phone can let an agent on this computer work without any check. Each
time it needs a fingerprint.

The user %s runs tsynapse here. If it is another one, stop and name it with --user.

From now on these keys count:

`
	ownerKeyChanged = `%w. A key that somebody else put there must not count, so nothing was allowed.
Go on in this order:
  1. sudo tsyn owner-key --forget
  2. Let only root change the file's folder and every folder above it.
  3. sudo tsyn owner-key --forget, in case a key came in between.
Then allow your key again`
	ownerKeyQuestion = `
Does the app on your phone show the code of this key, and do you know all others?
If not, "--forget" forgets every key. Type yes: `

	acceptRiskOption = "accept-risk"
)

var (
	errOtherCode = errors.New("nothing was allowed")
	errOpenRoot  = errors.New("an agent could allow a key of its own on this computer, so nothing was allowed")
)

type account interface {
	Name() string
	See(path string) (ownerkey.Found, error)
	WaysToRoot() ([]string, error)
}

type ownerKeys struct {
	place     ownerkey.Place
	accountOf func(name string) (account, error)
}

type allowing struct {
	key         string
	user        string
	acceptsRisk bool
}

func runOwnerKey(_ context.Context, arguments []string, input io.Reader, output io.Writer) error {
	place, err := ownerkey.ThisComputer()
	if err != nil {
		return err
	}
	accountOf := func(name string) (account, error) { return ownerkey.AccountNamed(name) }
	return ownerKeys{place: place, accountOf: accountOf}.change(arguments, input, output)
}

func (k ownerKeys) change(arguments []string, input io.Reader, output io.Writer) error {
	var wanted allowing
	options := newOptions("owner-key", output)
	options.StringVar(&wanted.key, "allow", "", "the `key` that the app on your phone shows")
	options.StringVar(&wanted.user, "user", "", "the `name` of the user that runs tsynapse here. Without it, the one that called sudo")
	options.BoolVar(&wanted.acceptsRisk, acceptRiskOption, false, "allow the key although programs of that user can become root without a password")
	forget := options.Bool("forget", false, "forget every key, so nothing can be allowed any more")
	options.Usage = func() {
		_, _ = io.WriteString(output, ownerKeyDescription)
		options.PrintDefaults()
	}
	if err := parse(options, arguments); err != nil {
		return err
	}
	if *forget {
		return k.place.ForgetAll()
	}
	if wanted.key != "" {
		return k.allow(wanted, input, output)
	}
	keys, err := k.place.KeysFor(ownerkey.WithoutChecks)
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

func (k ownerKeys) allow(wanted allowing, input io.Reader, output io.Writer) error {
	encoded, err := base64.StdEncoding.DecodeString(wanted.key)
	if err != nil {
		return ownerkey.ErrNoKey
	}
	key, err := ownerkey.ParsePublicKey(encoded)
	if err != nil {
		return err
	}
	if err := k.place.MayChange(); err != nil {
		return err
	}
	node, err := k.accountOf(wanted.user)
	if err != nil {
		return err
	}
	if err := checkRoot(node, wanted.acceptsRisk); err != nil {
		return err
	}
	k.place.Look = node.See
	before, err := k.place.AllowedBefore(ownerkey.WithoutChecks)
	if errors.Is(err, ownerkey.ErrWritable) {
		return fmt.Errorf(ownerKeyChanged, err)
	}
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(output, ownerKeyMeaning+"%s"+ownerKeyQuestion, node.Name(), codesOf(key, before)); err != nil {
		return err
	}
	answer, err := bufio.NewReader(input).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("read the answer: %w", err)
	}
	if strings.TrimSpace(answer) != "yes" {
		return errOtherCode
	}
	return k.place.Allow(key, ownerkey.WithoutChecks)
}

func checkRoot(node account, acceptsRisk bool) error {
	if acceptsRisk {
		return nil
	}
	ways, err := node.WaysToRoot()
	if err != nil {
		return err
	}
	if len(ways) == 0 {
		return nil
	}
	return fmt.Errorf("%w:\n  %s\nChange that first. --%s goes past it", errOpenRoot, strings.Join(ways, "\n  "), acceptRiskOption)
}

func codesOf(asked ownerkey.PublicKey, before []ownerkey.PublicKey) string {
	lines := []string{"  " + asked.Code() + "  this key\n"}
	for _, key := range before {
		if key.Code() != asked.Code() {
			lines = append(lines, "  "+key.Code()+"  allowed before\n")
		}
	}
	return strings.Join(lines, "")
}
