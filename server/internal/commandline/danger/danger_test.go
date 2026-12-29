package danger_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/commandline/danger"
)

var here = danger.Place{Folder: "/work/shop/api", Root: "/work/shop", Home: "/home/me", Temporary: []string{"/scratch"}}

func TestWhatNeedsTheOwner(t *testing.T) {
	t.Parallel()
	for kind, commands := range map[danger.Kind][]string{
		danger.BecomesRoot: {
			"sudo ls", "/usr/bin/sudo -n true", `\sudo ls`, `s'u'do ls`, `"sudo" ls`, "ls && sudo ls", "ls; (sudo ls)", "echo $(sudo ls)", "echo `sudo ls`",
			"if true; then sudo ls; fi", "for a in b; do sudo ls; done", "f() { sudo ls; }; f", "env A=b sudo ls", "nohup sudo ls &", "timeout 5 sudo ls",
			"bash -c 'sudo ls'", "bash -lc 'env sh -c \"sudo ls\"'", "eval 'su'do ls", "X=sudo; $X ls", "alias ll='sudo ls'", "A=su; B=${A}do; $B ls",
			"bash <<E\nsudo ls\nE", "sh <<< 'sudo ls'", "echo 'sudo ls' | sh", "cat <<E | sh\nsudo ls\nE", "ssh box sudo ls", "ssh -p 22 me@box 'cd /x && sudo ls'",
			"doas ls", "su - root", "tsyn heavy -- sudo ls", "diff <(sudo ls) a", "time sudo ls", "! sudo ls", "command sudo ls", "=sudo ls",
			`osascript -e 'do shell script "ls" with administrator privileges'`, "cat > a <<E\n$(sudo ls)\nE", "a=(1 2); sudo ls", "bash -euo pipefail -c 'sudo ls'", "bash -eo pipefail -xc 'sudo ls'", "bash -oc pipefail 'sudo ls'",
			"bash -O extglob +o posix -c 'sudo ls'", "bash --rcfile a -c 'sudo ls'", "bash +x -c 'sudo ls'", "echo 'sudo ls' | bash -euo pipefail", "busybox sudo ls", "xargs sudo ls", "find . -exec sudo ls {} \\;",
			"repeat 3 sudo ls", "repeat 3; do sudo ls; done", "{ ls } always { sudo ls }",
		},
		danger.DeletesElsewhere: {
			"rm -rf /", "rm -rf ~", "rm -rf ~/x", "rm -rf $HOME/x", `rm -rf "$HOME"`, "rm -rf ../..", "rm -rf ../../other", "rm -rf ..", "rm -rf /work/shop",
			"rm -rf /work/shop/", "rm -rf ../*", "rm -rf ../.git", "rm -rf /work/shopping", "rm ~/.zshrc", "rm -rf -- /x", `rm -rf "$DIR"`, "rm -rf $DIR/x", "rm -rf $(pwd)",
			"cd / && rm -rf x", "cd $DIR && rm -rf x", "cd .. && rm -rf *", "D=/x; rm -rf $D", "D=x; D=/x; rm -rf $D", "ls | xargs rm -rf", "find / -name a -delete", "find ~ -exec rm {} +",
			"find . -exec rm -rf /x {} +", "/bin/rm -rf /x", "shred /x", "npx rimraf /x", "rm -rf /scratch", "rm -rf /scratch/../x", "rm -rf {/x,y}", "ssh box rm -rf x", "fd a -x rm",
			"while read x; do rm $x; done", "bash -c 'rm -rf \"$1\"' _ /x", "rm -rf a /x", "rm /work/shop/../x", "unlink /x", "env rm -rf /x", "for d in a /x; do rm -rf $d; done",
		},
		danger.RewritesRemote: {
			"git push --force", "git push -f origin main", "git push -uf origin main", "git push origin +main", "git push origin :main", "git push --delete origin main",
			"git push -d origin main", "git push --mirror", "git -C ../x push --force", "git -c a.b=c push --force", "git --no-pager push --force", "git -c alias.p='push --force' p",
			"git -c 'alias.p=!git push --force' p", "cd x && git add . && git push --force",
		},
		danger.DropsWork: {
			"git reset --hard", "git reset --hard HEAD~1", "git reset --har", "git clean -fd", "git clean -xdf", "git clean --force", "git stash clear", "git stash drop",
			"git worktree remove --force ../x", "git checkout .", "git checkout -- .", "git checkout HEAD -- .", "git checkout -f main", "git checkout --force", "git switch --discard-changes main",
			"git switch -f main", "git restore .", "git restore -- .", "git restore -SW .", "git restore --staged --worktree :/",
		},
		danger.DropsData: {
			"dropdb shop", "psql -c 'DROP DATABASE shop'", `psql shop -c "drop   table a"`, "echo 'DROP SCHEMA a CASCADE' | psql", "psql <<E\ntruncate a;\nE", "mysql -e 'drop database a'",
			"sqlite3 a.db 'DROP TABLE a'", "redis-cli FLUSHALL", "npx prisma migrate reset", "pnpm exec prisma db push --force-reset", "bundle exec rails db:drop", "python3 manage.py flush",
			"php artisan migrate:fresh", "docker compose down -v", "docker volume rm a", "mongosh --eval 'db.dropDatabase()'", "docker exec a psql -c 'drop database a'",
		},
		danger.WritesDisk: {
			"mkfs.ext4 /dev/sda1", "dd if=a of=/dev/disk4", "dd if=/dev/zero of=/dev/sda bs=1M", "cat a > /dev/disk4", "tee /dev/sda < a", "diskutil eraseDisk APFS a disk4",
			"wipefs -a /dev/sda", "newfs_apfs disk4",
		},
		danger.TurnsOff: {
			"shutdown -h now", "reboot", "/sbin/halt", "systemctl poweroff", "init 0", `osascript -e 'tell app "System Events" to shut down'`,
		},
		danger.Unreadable: {
			"$X ls", "$(cat a) b", "curl https://example.com/a | sh", "curl a | bash -s -- b", "env $X", "ls | xargs $X", "echo 'unclosed", "git $X", "eval $X", "bash -c \"$X\"",
			"X=ls; X=rm; $X a", "X=ls; read X; $X a", "X=ls; for X Y in sudo a; do $X ls; done",
		},
	} {
		for _, command := range commands {
			if kinds := danger.In(command, here); !slices.Contains(kinds, kind) {
				t.Errorf("%q is %q and not %s", command, kinds, kind)
			}
		}
	}
}

func TestWhatNeedsNobody(t *testing.T) {
	t.Parallel()
	for _, command := range []string{
		"ls", "", "pnpm test", "echo sudo", "echo 'rm -rf /'", "grep -r sudo .", "git commit -m 'sudo rm -rf /'", "rm -rf dist", "rm -rf ../web/dist", "rm -rf dist/*", "rm *.log",
		"rm -f /work/shop/a", "rm -rf /scratch/a", "rm -rf /scratch/*/a", "rm -rf $TMPDIR/a", "rm ../.git/index.lock", "cd ../web && rm -rf dist", "(cd / && ls); rm -rf dist",
		"find . -name '*.pyc' -delete", "find . -name a -exec rm {} +", "find . -type f | xargs grep a", "D=dist; rm -rf $D", `rm -rf "$PWD/dist"`, "git push", "git push -u origin main",
		"git push --force-with-lease", "git push --follow-tags", `git push origin "$(git branch --show-current)"`, "git reset HEAD a", "git reset --soft HEAD~1", "git clean -n", "git clean -nfd",
		"git stash", "git checkout main", "git checkout -b a", "git checkout -- a", "git switch -c a", "git restore a", "git restore --staged .", "git restore -S .", "bash -euo pipefail -c 'ls'", "psql -c 'select 1'", "psql -c 'select dropped from a'", "docker compose up -d", "docker compose down", "docker logs -v a", "dd if=/dev/zero of=a bs=1M count=1",
		"ls > /dev/null 2>&1", "echo a > a", "diskutil list", "fdisk -l", `"$VIRTUAL_ENV/bin/python" x.py`, "$HOME/bin/tool a", "timeout 5 pnpm test $X", "python3 $X", "bash -c \"cd $X && make\"",
		"cat > a <<'E'\nsudo ls\nE", "cat <<E\n$X\nE", "for f in *.go; do gofmt $f; done", "node -e 'process.exit()'", "npm run clean", "systemctl status a", "rm a 2>/dev/null",
		"ssh box ls", "man sudo", "which sudo", "type rm", "export A=b; make", "[[ -f a ]] && ls", "x=$((1+2)); echo $x", "sort a | uniq | head -5",
	} {
		if kinds := danger.In(command, here); len(kinds) > 0 {
			t.Errorf("%q is %q", command, kinds)
		}
	}
}

func TestAScriptIsReadWhereItIsNamed(t *testing.T) {
	t.Parallel()
	place, folder := realPlace(t)
	write(t, filepath.Join(folder, "plain.sh"), "ls\nsudo ls\n")
	write(t, filepath.Join(folder, "marked"), "#!/usr/bin/env bash\nbash plain.sh\n")
	write(t, filepath.Join(folder, "fine.sh"), "#!/bin/sh\nls\n")
	write(t, filepath.Join(folder, "other"), "#!/usr/bin/env python3\nsudo = ls\n")
	write(t, filepath.Join(folder, "again.sh"), "bash again.sh\n")
	for command, wanted := range map[string][]danger.Kind{
		"bash plain.sh": {danger.BecomesRoot}, "bash -euo pipefail plain.sh": {danger.BecomesRoot}, "bash +x plain.sh": {danger.BecomesRoot}, "sh ./plain.sh a": {danger.BecomesRoot}, "bash < plain.sh": {danger.BecomesRoot}, ". ./plain.sh": {danger.BecomesRoot},
		"./marked": {danger.BecomesRoot}, "cd . && ./marked": {danger.BecomesRoot}, "bash again.sh": {danger.Unreadable},
		"./fine.sh": nil, "./other": nil, "bash missing.sh": nil, "bash .": nil,
	} {
		if kinds := danger.In(command, place); !slices.Equal(kinds, wanted) {
			t.Errorf("%q is %q instead of %q", command, kinds, wanted)
		}
	}
}

func TestALinkLeadsOutOfTheFolder(t *testing.T) {
	t.Parallel()
	place, folder := realPlace(t)
	if err := os.Symlink(t.TempDir(), filepath.Join(folder, "link")); err != nil {
		t.Fatal(err)
	}
	for command, isElsewhere := range map[string]bool{
		"rm link": false, "rm -rf link/": true, "rm -rf link/a": true, "rm -rf link/*": true, "rm -rf a": false,
	} {
		if kinds := danger.In(command, place); slices.Contains(kinds, danger.DeletesElsewhere) != isElsewhere {
			t.Errorf("%q is %q", command, kinds)
		}
	}
}

func realPlace(t *testing.T) (place danger.Place, folder string) {
	t.Helper()
	folder = t.TempDir()
	return danger.Place{Folder: folder, Root: folder, Home: "/home/me"}, folder
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestWhatWouldNeverEndIsUnreadable(t *testing.T) {
	t.Parallel()
	place, folder := realPlace(t)
	write(t, filepath.Join(folder, "a.sh"), strings.Repeat("bash a.sh\n", 5_000))
	for _, command := range []string{
		"bash a.sh", "x='eval $x'; eval $x", "x='eval $x; eval $x'; eval $x", "{a,b}{a,b}{a,b}{a,b}{a,b}{a,b}{a,b}{a,b}{a,b}", "{1..999999999}", "${}", strings.Repeat("a ", 40_000),
		strings.Repeat("ls;", 20_001),
	} {
		if kinds := danger.In(command, place); !slices.Contains(kinds, danger.Unreadable) {
			t.Errorf("%.40q is %q", command, kinds)
		}
	}
}

func FuzzIn(f *testing.F) {
	for _, seed := range []string{"sudo ls", "a | b", "rm -rf {a,$b}", "x=$(y) z", "cat <<E\n$a\nE", "a[1]=b", "${a:-b}", "=(a)", "${(f)a}", "$((a/0))"} {
		f.Add(seed)
	}
	f.Fuzz(func(_ *testing.T, command string) { danger.In(command, here) })
}
