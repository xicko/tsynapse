package danger

import (
	"slices"
	"strings"
)

func (r *reader) git(arguments []field) {
	for len(arguments) > 0 && arguments[0].isFlag() {
		if arguments[0].text == "-c" && len(arguments) > 1 {
			r.gitAlias(arguments[1].text)
		}
		if valuesOfGit.has(arguments[0].text) && len(arguments) > 1 {
			arguments = arguments[1:]
		}
		arguments = arguments[1:]
	}
	if len(arguments) == 0 {
		return
	}
	if arguments[0].isOpen {
		r.found.add(Unreadable)
		return
	}
	options := textsOf(arguments[1:])
	switch arguments[0].text {
	case "push":
		if slices.ContainsFunc(options, rewrites) {
			r.found.add(RewritesRemote)
		}
	case "reset":
		r.dropsWork(slices.ContainsFunc(options, long("--hard", 4)))
	case "checkout":
		r.dropsWork(slices.ContainsFunc(options, forces) || slices.ContainsFunc(options, allInGit.has))
	case "switch":
		r.dropsWork(slices.ContainsFunc(options, forces) || slices.ContainsFunc(options, long("--discard-changes", 4)))
	case "restore":
		isOnlyStaged := slices.ContainsFunc(options, isOneOf('S', "--staged")) && !slices.ContainsFunc(options, isOneOf('W', "--worktree"))
		r.dropsWork(!isOnlyStaged && slices.ContainsFunc(options, allInGit.has))
	case "clean":
		isTrial := slices.ContainsFunc(options, func(option string) bool { return hasLetter(option, 'n') || long("--dry-run", 4)(option) })
		r.dropsWork(!isTrial && slices.ContainsFunc(options, forces))
	case "stash":
		r.dropsWork(slices.Contains(options, "clear") || slices.Contains(options, "drop"))
	case "worktree":
		r.dropsWork(slices.Contains(options, "remove") && slices.ContainsFunc(options, forces))
	}
}

func (r *reader) gitAlias(setting string) {
	name, value, _ := strings.Cut(setting, "=")
	if !strings.HasPrefix(strings.ToLower(name), "alias.") {
		return
	}
	if command, isShell := strings.CutPrefix(value, "!"); isShell {
		r.inside().text(command)
		return
	}
	r.inside().text("git " + value)
}

func (r *reader) dropsWork(isSo bool) {
	if isSo {
		r.found.add(DropsWork)
	}
}

func rewrites(option string) bool {
	isRef := strings.HasPrefix(option, "+") || strings.HasPrefix(option, ":") && len(option) > 1
	return isRef || forces(option) || hasLetter(option, 'd') || long("--delete", 4)(option) || long("--mirror", 3)(option) || long("--prune", 5)(option)
}

func forces(option string) bool {
	return option == "--force" || hasLetter(option, 'f')
}

func hasLetter(option string, letter rune) bool {
	return strings.HasPrefix(option, "-") && !strings.HasPrefix(option, "--") && strings.ContainsRune(option, letter)
}

func isOneOf(letter rune, name string) func(option string) bool {
	return func(option string) bool { return hasLetter(option, letter) || long(name, 5)(option) }
}

func long(name string, shortest int) func(option string) bool {
	return func(option string) bool { return len(option) >= shortest && strings.HasPrefix(name, option) }
}
