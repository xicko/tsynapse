package commandline_test

import (
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/commandline"
)

func TestAPlainCommandMayBeAllowedForGood(t *testing.T) {
	t.Parallel()
	for _, line := range []string{
		"pnpm test",
		"pnpm --filter mobile run lint",
		"go test ./internal/agents/... 2>&1 | tail -20",
		"cd server && go vet ./...",
		"make build >/dev/null 2>&1; make check",
		"cargo build --release",
		"docker compose up -d",
		"docker compose -f compose.dev.yaml logs --tail=50",
		"git status --short && git diff --stat",
		`git commit -m "chore: update the lock file"`,
		`grep -rn "a\|b" src`,
		"grep -rn 'total: $5' src",
		"./gradlew assembleDebug",
	} {
		if judged, refusal := commandline.Judge(line); refusal != "" || judged != line {
			t.Errorf("%q was judged as %q with the refusal %q", line, judged, refusal)
		}
	}
}

func TestOneLineIsTheSameForEveryAgent(t *testing.T) {
	t.Parallel()
	for _, wrapped := range []string{`bash -lc 'pnpm test'`, `/bin/zsh -lc "pnpm test"`, " pnpm test\n"} {
		if judged, refusal := commandline.Judge(wrapped); refusal != "" || judged != "pnpm test" {
			t.Errorf("%q was judged as %q with the refusal %q", wrapped, judged, refusal)
		}
	}
	if _, refusal := commandline.Judge(`bash -lc "bash -lc 'pnpm test'"`); refusal != commandline.RunsAny {
		t.Errorf("a shell in a shell got the refusal %q", refusal)
	}
	if _, refusal := commandline.Judge(`bash -lc 'pnpm test' && bash -lc 'pnpm lint'`); refusal != commandline.RunsAny {
		t.Errorf("two shells got the refusal %q", refusal)
	}
}

func TestNeverForGood(t *testing.T) {
	t.Parallel()
	for refusal, lines := range map[commandline.Refusal][]string{
		commandline.NotFixed: {
			"", "   ", "echo $HOME", `echo "$HOME"`, "echo $(date)", "echo `date`", `echo "$(date)"`, "ls *.go", "ls file?", "ls [ab]",
			"echo {a,b}", "ls ~", "ls ~/x", `ls a\ b`, `echo "a\$b"`, `echo "a\\"`, "echo $'a'", `echo $"a"`, "=ls", "ls =cat",
			"CI=1 pnpm test", "PATH=/tmp:/bin", "pnpm test &", "! pnpm test", "(pnpm test)", "{ pnpm test; }", "time pnpm test",
			"if true; then ls; fi", "for a in b; do ls; done", "f() { ls; }", "[[ -f a ]]", "ls <(ls)", "cat <<< a", "cat <<E\na\nE",
			"pnpm test\npnpm lint", "pnpm test # fine", "pnpm test |& tail", "echo a > b", "echo a >> b", "echo a >| b", "echo a 2> b",
			"cat < a", "pnpm test {n}>/dev/null", "export A=b", "alias ls=rm", "unset PATH", "set -e", "printf -v PATH a",
			"cd /tmp/x && make", "cd .. && make", "cd a/../../b && make", "cd && make", "cd - && make", `cd 'C:\x' && make`,
			"pnpm test\u200b", "pnpm \u202etest", "pnpm t\u0435st", "pnpm test\x1b[0m", "'pnpm", "pnpm test " + strings.Repeat("a", 500),
		},
		commandline.RunsAny: {
			"bash x.sh", "sh -x -c ls", `'C:\bin\bash.exe' x`, "/usr/bin/python3 -c 1", "python3.12 x.py", "node24 x.js", "Python.exe x.py", "sudo ls", `"sudo" ls`,
			"su'do' ls", "npx eslint", "pnpm dlx eslint", "pnpm exec eslint", "npm exec eslint", "npm x eslint", "yarn create app",
			"go run example.com/x@latest", "go test -exec x ./...", "go build -toolexec=x", "env ls", "ls | xargs ls", "timeout 5 ls",
			"find . -exec ls", "find . -execdir ls", "fd a -x ls", "eval ls", ". ./x", "source x", "command ls", "ssh a ls",
			"docker run a", "docker compose exec a ls", "kubectl exec a", "awk 1", "sed -n 1p a", "git -c a.b=c status", "git -ca.b=c status",
			"git grep -O a", "git grep -Oless a", "git fetch --upload-pack=x", "git log --ext-diff", "tsyn heavy", "vim -c a", "psql a",
		},
		commandline.MayDelete: {
			"rm a", "/bin/rm a", "RM a", "pnpm test && rm a", "pnpm test | tee a", "mv a b", "cp a b", "kill 1", "find . -delete",
			"find . -fprint a", "git clean", "git reset", "git branch", "git checkout a", "git stash", "git config a b", "git diff --output=a",
			"git pull --force", "git fetch -f", "git", "docker system prune", "docker compose down", "kubectl delete a", "terraform destroy",
			"pnpm run clean", "./gradlew cleanBuild", "make clean-all", "npm uninstall a", "x --force", "x --force-with-lease",
		},
		commandline.SendsOut: {
			"git push", "gh pr view", "curl a", "scp a b", "npm publish", "pnpm run deploy", "docker push a", "docker login", "make deploy_all", "make release",
		},
	} {
		for _, line := range lines {
			if _, given := commandline.Judge(line); given != refusal {
				t.Errorf("%q got the refusal %q instead of %q", line, given, refusal)
			}
		}
	}
}

func FuzzJudge(f *testing.F) {
	for _, seed := range []string{"pnpm test", `bash -lc 'a "b" && c'`, "a > b", "a $(b)"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		line, refusal := commandline.Judge(text)
		if refusal != "" {
			return
		}
		if again, refusal := commandline.Judge(line); refusal != "" || again != line {
			t.Errorf("%q was fine, but its own line %q is judged as %q with %q", text, line, again, refusal)
		}
		if strings.ContainsAny(line, "\n\r\x00") {
			t.Errorf("%q has several lines", line)
		}
	})
}
