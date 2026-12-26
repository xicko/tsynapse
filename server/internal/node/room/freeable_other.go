//go:build !darwin

package room

import "context"

func freeable(context.Context, string) (int64, bool) {
	return 0, false
}
