package trash

import (
	"context"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"time"
)

const binFolder = `\$Recycle.Bin`

func Put(ctx context.Context, paths []string, check func(path string) error, tell func(path string, thrown Thrown, err error)) {
	each(ctx, paths, check, tell, func(path string) (Thrown, error) {
		account, err := user.Current()
		if err != nil {
			return Thrown{}, err
		}
		all := filepath.VolumeName(path) + binFolder
		if strings.HasPrefix(strings.ToLower(path+`\`), strings.ToLower(all+`\`)) {
			return Thrown{}, ErrInTrash
		}
		entry, err := os.Lstat(path)
		if err != nil {
			return Thrown{}, err
		}
		if there, err := os.Lstat(all); err != nil || !there.IsDir() {
			return Thrown{}, ErrNone
		}
		bin := filepath.Join(all, account.Uid)
		if err := os.MkdirAll(bin, privateFolder); err != nil {
			return Thrown{}, err
		}
		return throwIntoBin(path, bin, entry.Size(), time.Now())
	})
}
