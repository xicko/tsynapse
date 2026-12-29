package main

import (
	"bufio"
	"cmp"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/xicko/tsynapse/server/internal/ownerkey"
)

const (
	ownerKeyDescription = `Usage: sudo tsyn owner-key --allow key [--for steps]

Lets the key of your phone allow a session without checks on this computer. With
"--for steps", an agent here needs that key for each dangerous step, such as sudo or
a deletion outside of its folder. The app shows the whole command. Without an option
it says what is allowed now.

`
	ownerKeyForSteps = `From now on each dangerous step of an agent on this computer needs a fingerprint on
a phone with an allowed key: sudo, a deletion outside of its folder, a forced push
and others. This guards against mistakes. It does not stop an agent that wants to
get around it.

Codex works in "edit" here instead of "auto". This ends the protection:
  sudo tsyn owner-key --forget --for steps

`
	ownerKeyForEverything = `With a key, a phone can let an agent on this computer work without any check. Each
time it needs a fingerprint.

`
	ownerKeyMeaning = `The user %s runs tsynapse here. If it is another one, stop and name it with --user.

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

	everythingPurpose = "everything"
	stepsPurpose      = "steps"
)

type ownerKeyPurpose struct {
	action  string
	meaning string
}

var ownerKeyPurposes = map[string]ownerKeyPurpose{
	everythingPurpose: {ownerkey.WithoutChecks, ownerKeyForEverything},
	stepsPurpose:      {ownerkey.DangerousStep, ownerKeyForSteps},
}

var (
	errOtherCode = errors.New("nothing was allowed")
	errPurpose   = errors.New("--for takes \"everything\" or \"steps\"")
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
	purpose     string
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
	options.BoolVar(&wanted.acceptsRisk, acceptRiskOption, false, "allow the key even if programs of that user can become root without a password")
	options.StringVar(&wanted.purpose, "for", "", "what the key allows, `everything` (a session without checks) or steps (each dangerous step)")
	forget := options.Bool("forget", false, "forget every key, so nothing can be allowed any more. With --for, only for that purpose")
	options.Usage = func() {
		_, _ = io.WriteString(output, ownerKeyDescription)
		options.PrintDefaults()
	}
	if err := parse(options, arguments); err != nil {
		return err
	}
	if *forget && wanted.purpose == "" {
		return k.place.ForgetAll()
	}
	purpose, isKnown := ownerKeyPurposes[cmp.Or(wanted.purpose, everythingPurpose)]
	switch {
	case !isKnown:
		return errPurpose
	case *forget:
		return k.place.Forget(purpose.action)
	case wanted.key != "":
		return k.allow(wanted, purpose, input, output)
	}
	keys, err := k.place.KeysFor(purpose.action)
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

func (k ownerKeys) allow(wanted allowing, purpose ownerKeyPurpose, input io.Reader, output io.Writer) error {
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
	before, err := k.place.AllowedBefore(purpose.action)
	if errors.Is(err, ownerkey.ErrWritable) {
		return fmt.Errorf(ownerKeyChanged, err)
	}
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(output, purpose.meaning+ownerKeyMeaning+"%s"+ownerKeyQuestion, node.Name(), codesOf(key, before)); err != nil {
		return err
	}
	answer, err := bufio.NewReader(input).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("read the answer: %w", err)
	}
	if strings.TrimSpace(answer) != "yes" {
		return errOtherCode
	}
	return k.place.Allow(key, purpose.action)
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
