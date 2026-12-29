//go:build !darwin && !linux

package ownerkey

func (Account) See(string) (Found, error) { return Found{}, ErrNoPlace }

func (Account) WaysToRoot() ([]string, error) { return nil, ErrNoPlace }
