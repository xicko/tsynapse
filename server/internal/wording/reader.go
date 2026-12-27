package wording

import "context"

type readerKey struct{}

func ForReader(ctx context.Context, spoken Language) context.Context {
	return context.WithValue(ctx, readerKey{}, spoken)
}

func OfReader(ctx context.Context) Language {
	spoken, _ := ctx.Value(readerKey{}).(Language)
	return spoken
}
