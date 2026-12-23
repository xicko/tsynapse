package chance

import (
	"crypto/rand"
	"math/big"
	"time"
)

func UpTo(most time.Duration) time.Duration {
	if most <= 0 {
		return 0
	}
	drawn, err := rand.Int(rand.Reader, big.NewInt(int64(most)+1))
	if err != nil {
		return 0
	}
	return time.Duration(drawn.Int64())
}
