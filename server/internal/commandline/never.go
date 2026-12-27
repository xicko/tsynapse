package commandline

import (
	"path"
	"slices"
	"strings"
	"unicode"

	"github.com/xicko/tsynapse/server/internal/secrecy"
)

type list []string

func names(text string) list {
	return strings.Fields(text)
}

func (l list) has(word string) bool {
	return slices.Contains(l, word)
}

func (l list) hasShortened(flag string) bool {
	isLong := strings.HasPrefix(flag, "--") && len(flag) > len("--")
	return l.has(flag) || isLong && slices.ContainsFunc(l, func(whole string) bool { return strings.HasPrefix(whole, flag) })
}

var (
	endings = []string{".exe", ".cmd", ".bat", ".com"}

	settings = names(`
		alias unalias set unset shopt setopt unsetopt enable hash bind read mapfile readarray getopts umask ulimit export
		declare typeset local readonly let trap pushd popd chdir`)

	runners = names(`
		sh bash zsh dash ksh mksh fish csh tcsh ash nu elvish xonsh busybox toybox pwsh powershell cmd wsl
		sudo sudoedit doas su pkexec runuser runas gosu gsudo
		python pythonw pypy ipython node nodejs deno bun ts-node tsx perl ruby irb php lua luajit r rscript julia osascript
		groovy scala kotlin jshell java tclsh wish expect awk gawk mawk nawk sed gsed ed ex vi vim nvim emacs nano less more most man
		sqlite3 psql mysql mariadb mongosh mongo redis-cli duckdb gdb lldb screen tmux script
		npx bunx pnpx uvx pipx uv poetry pipenv conda mamba nix nix-shell nix-env
		eval source . exec command builtin env xargs nohup setsid nice ionice chrt taskset stdbuf timeout gtimeout time watch entr
		parallel flock strace ltrace dtrace unshare nsenter chroot systemd-run at batch crontab start open xdg-open direnv dotenv
		caffeinate xvfb-run watchexec nodemon onchange chokidar concurrently hyperfine valgrind rlwrap unbuffer bwrap firejail
		dotenvx doppler op ssh mosh ansible vagrant tsyn claude codex gemini aider opencode`)

	shells = names(`sh bash zsh dash ksh fish csh tcsh pwsh powershell`)

	removers = names(`
		rm rmdir unlink shred srm trash trash-put gio del erase rd mv move cp copy xcopy robocopy dd truncate tee install ln patch
		tar unzip 7z cpio chmod chown chgrp chattr icacls setfacl mkfs fdisk parted diskutil wipefs format dropdb
		kill pkill killall taskkill shutdown reboot halt poweroff systemctl launchctl service`)

	senders = names(`
		curl wget http https xh httpie scp sftp ftp lftp rsync rclone nc ncat netcat socat telnet gh glab hub mail mailx sendmail mutt
		aws gcloud gsutil az doctl flyctl fly vercel netlify wrangler heroku s3cmd`)

	runningWords  = names(`exec execdir ok okdir toolexec vettool eval dlx shell pager editor preprocessor`)
	removingWords = names(`
		delete deletes deleted del remove removes rm rmi rmdir clean cleans cleaned cleanup clear prune purge destroy drop wipe erase
		reset restore uninstall unlink overwrite truncate force kill stop down shutdown terminate gc undeploy rollback nuke trash apply
		evict revoke discard flush obliterate empty fprint fls fprintf`)
	sendingWords  = names(`push publish deploy upload send release submit login`)
	plainFlags    = names(`--release --no-push`)
	enteringFlags = names(`-C --dir --directory --cwd --chdir --prefix --working-directory --project-dir --root --manifest-path --file --makefile --justfile`)
	writingSorted = names(`--output --compress-program`)

	secretWords = names(`password passwd passphrase secret secrets token tokens apikey credential credentials bearer`)

	readers         = names(`ls cat head tail wc grep rg cut tr nl stat du df pwd echo basename dirname realpath cmp diff cd`)
	runningReaders  = names(`--pre --hostname-bin`)
	containerReads  = names(`ps images logs version info inspect config`)
	containerScopes = names(`compose container image`)

	containers = names(`docker podman nerdctl kubectl oc helm docker-compose`)
	managers   = names(`npm pnpm yarn`)
	finders    = names(`fd fdfind`)

	gitReads = names(`
		status diff log show blame add commit fetch pull rev-parse ls-files describe shortlog grep merge-base cat-file
		range-diff whatchanged version`)
	gitRemovingFlags = names(`-f --output --force --delete --prune`)
	gitRunningFlags  = names(`-c -O --config-env --exec-path --ext-diff --textconv --open-files-in-pager --upload-pack --git-dir --work-tree`)
)

func whyNever(command []string) Refusal {
	program, arguments := programOf(command[0]), command[1:]
	switch {
	case program == "" || settings.has(program):
		return NotFixed
	case program == "cd":
		return whyNotEnter(arguments)
	case program == "printf" && slices.Contains(arguments, "-v"):
		return NotFixed
	case runners.has(program):
		return RunsAny
	case removers.has(program):
		return MayDelete
	case senders.has(program):
		return SendsOut
	case program == "git":
		return whyNeverGit(arguments)
	case containers.has(program):
		return whyNeverContainers(arguments)
	case managers.has(program) && slices.ContainsFunc(arguments, list{"x", "create", "init", "explore"}.has):
		return RunsAny
	case finders.has(program) && slices.ContainsFunc(arguments, list{"-x", "-X"}.has):
		return RunsAny
	case program == "rg" && slices.ContainsFunc(arguments, startsReader):
		return RunsAny
	case program == "sort" && slices.ContainsFunc(arguments, writesSorted):
		return MayDelete
	case program == "go" && slices.Contains(arguments, "run") && strings.Contains(strings.Join(arguments, " "), "@"):
		return RunsAny
	}
	if !readers.has(program) && slices.ContainsFunc(arguments, namesShell) {
		return RunsAny
	}
	if refusal := whyNeverWords(arguments); refusal != "" {
		return refusal
	}
	return whyNotElsewhere(arguments)
}

func namesShell(argument string) bool {
	first, _, _ := strings.Cut(strings.TrimSpace(argument), " ")
	return shells.has(programOf(first))
}

func whyNotElsewhere(arguments []string) Refusal {
	for index, argument := range arguments {
		flag, place, isJoined := strings.Cut(argument, "=")
		switch {
		case strings.HasPrefix(argument, "-C") && len(argument) > len("-C"):
			place = argument[len("-C"):]
		case !enteringFlags.hasShortened(flag):
			continue
		case !isJoined && index+1 < len(arguments):
			place = arguments[index+1]
		}
		if leavesFolder(place) {
			return NotFixed
		}
	}
	return ""
}

func startsReader(argument string) bool {
	flag, _, _ := strings.Cut(argument, "=")
	return runningReaders.has(flag)
}

func writesSorted(argument string) bool {
	flag, _, _ := strings.Cut(argument, "=")
	return strings.HasPrefix(argument, "-o") || writingSorted.hasShortened(flag)
}

func mayChange(command []string) bool {
	return !isSystem(command[0], readers)
}

func whyNeverContainers(arguments []string) Refusal {
	if refusal := whyNeverWords(arguments); refusal != "" {
		return refusal
	}
	isScope := func(argument string) bool { return containerScopes.has(argument) }
	arguments = slices.DeleteFunc(slices.Clone(arguments), isScope)
	if len(arguments) == 0 || !containerReads.has(arguments[0]) {
		return RunsAny
	}
	return ""
}

func programOf(word string) string {
	name := strings.ToLower(path.Base(strings.ReplaceAll(word, `\`, "/")))
	for _, ending := range endings {
		name = strings.TrimSuffix(name, ending)
	}
	if name == "." {
		return name
	}
	if versionless := strings.TrimRight(name, "0123456789.-"); runners.has(versionless) {
		return versionless
	}
	return name
}

func whyNotEnter(arguments []string) Refusal {
	if len(arguments) != 1 || strings.HasPrefix(arguments[0], "-") || leavesFolder(arguments[0]) {
		return NotFixed
	}
	return ""
}

func leavesFolder(place string) bool {
	place = strings.ReplaceAll(place, `\`, "/")
	return path.IsAbs(place) || strings.Contains(place, ":") || slices.Contains(strings.Split(place, "/"), "..")
}

func whyNeverGit(arguments []string) Refusal {
	for _, argument := range arguments {
		flag, _, _ := strings.Cut(argument, "=")
		if gitRunningFlags.hasShortened(flag) || strings.HasPrefix(flag, "-O") || strings.HasPrefix(flag, "-c") {
			return RunsAny
		}
		if gitRemovingFlags.hasShortened(flag) {
			return MayDelete
		}
	}
	if refusal := whyNeverWords(arguments); refusal != "" {
		return refusal
	}
	if len(arguments) == 0 || !gitReads.has(arguments[0]) {
		return MayDelete
	}
	return ""
}

func whyNeverWords(arguments []string) Refusal {
	for _, argument := range arguments {
		if plainFlags.has(argument) {
			continue
		}
		words := wordsIn(argument)
		switch {
		case slices.ContainsFunc(words, secretWords.has), secrecy.Guess(argument) == secrecy.Key:
			return HoldsSecret
		case slices.ContainsFunc(words, runningWords.has):
			return RunsAny
		case slices.ContainsFunc(words, removingWords.has):
			return MayDelete
		case slices.ContainsFunc(words, sendingWords.has):
			return SendsOut
		}
	}
	return ""
}

func wordsIn(argument string) []string {
	var spaced strings.Builder
	isSmall := false
	for _, letter := range argument {
		if unicode.IsUpper(letter) && isSmall {
			spaced.WriteByte(' ')
		}
		isSmall = unicode.IsLower(letter)
		spaced.WriteRune(unicode.ToLower(letter))
	}
	return strings.FieldsFunc(spaced.String(), func(letter rune) bool { return !unicode.IsLetter(letter) })
}
