package notifications

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
)

const digestSize = 6

type digests map[[digestSize]byte]bool

func readKnown(known string) digests {
	held := digests{}
	packed, err := base64.RawURLEncoding.DecodeString(known)
	if err != nil {
		return held
	}
	for ; len(packed) >= digestSize; packed = packed[digestSize:] {
		held[[digestSize]byte(packed)] = true
	}
	return held
}

func (p *NotificationPage) leaveOut(known string) error {
	held := readKnown(known)
	var packed []byte
	changed := make([]Notification, 0, len(p.Items))
	for _, item := range p.Items {
		content, err := json.Marshal(item)
		if err != nil {
			return fmt.Errorf("compare a notification with the one before: %w", err)
		}
		sum := sha256.Sum256(content)
		digest := [digestSize]byte(sum[:])
		packed = append(packed, digest[:]...)
		if !held[digest] {
			changed = append(changed, item)
		}
		if known != "" {
			p.Order = append(p.Order, item.ID)
		}
	}
	p.Items, p.Known = changed, base64.RawURLEncoding.EncodeToString(packed)
	return nil
}
