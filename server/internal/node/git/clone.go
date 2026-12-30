package git

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
)

var ErrNoAddress = errors.New("this is not the address of a repository")

func SourcesOf(address string) ([]string, error) {
	plain := "https://" + address
	host, path, _ := strings.Cut(address, "/")
	if address == "" || !strings.EqualFold(addressOf(plain), address) || strings.HasPrefix(host, "-") || strings.ContainsAny(address, "@?#%") {
		return nil, ErrNoAddress
	}
	return []string{plain + ".git", "ssh://git@" + host + "/" + path + ".git", plain}, nil
}

func (p Program) Clone(ctx context.Context, above, name string, sources []string) error {
	settings, err := p.settingsOfOwner(ctx, above)
	if err != nil {
		return err
	}
	settings = slices.DeleteFunc(settings, func(one setting) bool { return one.name != sshSetting })
	variables := asVariables(settings)
	source, err := p.firstThatAnswers(ctx, above, sources, variables)
	if err != nil {
		return err
	}
	return refusalOf(p.run(ctx, call{
		folder: above, leaves: true, variables: variables,
		arguments: []string{"clone", "--quiet", "--no-recurse-submodules", "--", source, name},
	}, io.Discard))
}

func (p Program) firstThatAnswers(ctx context.Context, folder string, sources, variables []string) (string, error) {
	var first error
	for _, source := range sources {
		err := p.asks(ctx, folder, source, variables)
		if err == nil {
			return source, nil
		}
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if first == nil {
			first = err
		}
	}
	if first == nil {
		first = ErrNoAddress
	}
	return "", fmt.Errorf("ask for a repository: %w", first)
}

func (p Program) asks(ctx context.Context, folder, source string, variables []string) error {
	patient, cancel := context.WithTimeout(ctx, p.signInPatience)
	defer cancel()
	err := p.run(patient, call{folder: folder, leaves: true, variables: variables, arguments: []string{"ls-remote", "--quiet", "--", source, "HEAD"}}, io.Discard)
	if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
		return ErrLoginWaits
	}
	return refusalOf(err)
}
