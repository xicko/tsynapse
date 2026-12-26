package backup

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/backup/store"
)

type Content struct {
	ID        uuid.UUID `json:"id"`
	Size      int64     `json:"size"`
	SHA256    string    `json:"sha256"`
	IsPreview bool      `json:"preview,omitempty"`
}

func describe(row store.ListContentsRow) Content {
	return Content{ID: row.ID, Size: row.ReceivedBytes, SHA256: hex.EncodeToString(row.Sha256), IsPreview: row.IsPreview}
}

func (a *archiveWriter) addContents(encoded []byte) error {
	return a.addBytes(contentsName, encoded)
}

func readContents(described manifest, input io.Reader) ([]Content, error) {
	encoded, err := io.ReadAll(io.LimitReader(input, largestList))
	if err != nil {
		return nil, unreadable(err)
	}
	if digestOf(encoded) != described.Contents {
		return nil, fmt.Errorf("%w: its list of files is not what was saved", ErrDamaged)
	}
	var contents []Content
	if err := json.Unmarshal(encoded, &contents); err != nil {
		return nil, fmt.Errorf("%w: its list of files cannot be read", ErrDamaged)
	}
	for _, content := range contents {
		if !IsChecksum(content.SHA256) || content.Size < 0 {
			return nil, fmt.Errorf("%w: its list of files is not valid", ErrDamaged)
		}
	}
	return contents, nil
}

func IsChecksum(text string) bool {
	decoded, err := hex.DecodeString(text)
	return err == nil && len(decoded) == sha256.Size && hex.EncodeToString(decoded) == text
}

func digestOf(content []byte) string {
	digest := sha256.Sum256(content)
	return hex.EncodeToString(digest[:])
}
