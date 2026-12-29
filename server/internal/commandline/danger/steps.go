package danger

import (
	"slices"
	"strings"
)

const manyValues = "xargs"

func (r *reader) judge(command []field, given input) {
	if len(command) == 0 {
		return
	}
	program, arguments := command[0].program(), command[1:]
	if strings.Contains(program, openName) {
		r.found.add(Unreadable)
		return
	}
	if r.knownStep(program, arguments) {
		return
	}
	switch {
	case becomingRoot.has(program):
		r.found.add(BecomesRoot)
	case powers.has(program):
		r.found.add(TurnsOff)
	case isFormatter(program), disks.has(program) && !slices.Contains(textsOf(arguments), "-l"):
		r.found.add(WritesDisk)
	case removers.has(program):
		r.remove(arguments)
	case shells.has(program):
		r.shell(arguments, given)
	case databases.has(program):
		r.database(arguments, given)
	case program == "eval":
		r.text(strings.Join(textsOf(arguments), " "))
	case program == "source", program == ".":
		r.source(arguments)
	case program == "ssh":
		r.elsewhere(arguments)
	case program == "alias", program == "trap":
		r.kept(arguments)
	default:
		r.other(command, given)
	}
}

func (r *reader) other(command []field, given input) {
	program, arguments := command[0].program(), command[1:]
	switch {
	case program == "cd", program == "pushd":
		r.enter(arguments)
	case program == "git":
		r.git(arguments)
	case program == "find", program == "gfind":
		r.find(arguments, given)
	case program == "fd", program == "fdfind":
		r.eachFound(arguments, given)
	case program == manyValues, program == "gxargs", program == "parallel":
		r.runs(append(slices.Clone(arguments), field{text: openValue, isOpen: true}), given, true)
	case strictRunners.has(program):
		r.runs(arguments, given, true)
	case runners.has(program):
		r.runs(arguments, given, false)
	case program == "dd", program == "tee":
		r.writes(arguments)
	case program == "osascript":
		r.script(textsOf(arguments), given)
	case program == "systemctl", program == "init", program == "telinit":
		r.power(arguments)
	case documents.has(program):
		r.documents(arguments, given)
	case containers.has(program):
		r.contained(arguments, given)
	case strings.Contains(command[0].text, "/"):
		r.program(command[0])
	}
}

func isFormatter(program string) bool {
	return strings.HasPrefix(program, "mkfs") || strings.HasPrefix(program, "newfs")
}

func isKnown(program string) bool {
	isStep := slices.ContainsFunc(steps, func(known step) bool { return known.program == program })
	return isStep || isFormatter(program) || slices.ContainsFunc([]list{
		becomingRoot, powers, disks, removers, shells, databases, documents, strictRunners, runners, others,
	}, func(known list) bool { return known.has(program) })
}

func (r *reader) knownStep(program string, arguments []field) bool {
	words := make(list, 0, len(arguments))
	for _, argument := range arguments {
		words = append(words, strings.ToLower(argument.text))
	}
	isFound := false
	for _, known := range steps {
		if known.program == program && !slices.ContainsFunc(known.words, func(word string) bool { return !words.has(word) }) {
			r.found.add(known.kind)
			isFound = true
		}
	}
	return isFound
}

func (r *reader) runs(arguments []field, given input, isStrict bool) {
	isFirst := true
	for index, argument := range arguments {
		if !argument.isOpen && isKnown(argument.program()) {
			r.judge(arguments[index:], given)
			return
		}
		if strings.Contains(argument.text, " ") && isKnown(field{text: firstWord(argument.text)}.program()) {
			r.text(argument.text)
			return
		}
		isSetting := argument.isFlag() || strings.Contains(argument.text, "=") || startsWithDigit(argument.text)
		if isSetting {
			continue
		}
		if isFirst && isStrict && strings.Contains(argument.program(), openName) {
			r.found.add(Unreadable)
			return
		}
		isFirst = false
	}
}

func firstWord(text string) string {
	first, _, _ := strings.Cut(strings.TrimSpace(text), " ")
	return first
}

func startsWithDigit(text string) bool {
	return text != "" && text[0] >= '0' && text[0] <= '9'
}

func (r *reader) shell(arguments []field, given input) {
	takesCommand, readsInput := false, false
	for index := 0; index < len(arguments) && !readsInput; index++ {
		argument := arguments[index]
		switch {
		case argument.isFlag(), strings.HasPrefix(argument.text, "+"):
			takesCommand = takesCommand || hasLetter(argument.text, 'c')
			readsInput = !takesCommand && argument.text == "-s"
			isShort := !strings.HasPrefix(argument.text, "--")
			if valuesOfShell.has(argument.text) || isShort && strings.ContainsAny(argument.text, "oO") {
				index++
			}
		case takesCommand:
			r.inside().text(argument.text)
			return
		default:
			if text, isScript := r.scriptAt(argument); isScript {
				r.inside().text(text)
			}
			return
		}
	}
	if takesCommand {
		return
	}
	if !given.isGiven {
		return
	}
	if !given.isKnown {
		r.found.add(Unreadable)
		return
	}
	r.inside().text(given.text)
}

func (r *reader) kept(arguments []field) {
	for _, argument := range arguments {
		text := argument.text
		if _, value, isAlias := strings.Cut(text, "="); isAlias {
			text = value
		}
		if isKnown(field{text: firstWord(text)}.program()) {
			r.inside().text(text)
		}
	}
}

func (r *reader) elsewhere(arguments []field) {
	isHost := true
	for index := 0; index < len(arguments); index++ {
		switch {
		case valuesOfSSH.has(arguments[index].text):
			index++
		case arguments[index].isFlag():
		case isHost:
			isHost = false
		default:
			there := r.inside()
			there.place, there.folder, there.values = Place{}, "", nil
			there.text(strings.Join(textsOf(arguments[index:]), " "))
			return
		}
	}
}

func (r *reader) database(arguments []field, given input) {
	texts := textsOf(arguments)
	if given.isKnown {
		texts = append(texts, given.text)
	}
	for _, text := range texts {
		words := strings.FieldsFunc(strings.ToLower(text), func(letter rune) bool { return !isLetter(letter) })
		for index, word := range words {
			isDrop := word == "drop" && index+1 < len(words) && dropped.has(words[index+1])
			if isDrop || word == "truncate" {
				r.found.add(DropsData)
			}
		}
	}
}

func isLetter(letter rune) bool {
	return letter == '_' || letter >= 'a' && letter <= 'z'
}

func (r *reader) contained(arguments []field, given input) {
	at := slices.IndexFunc(arguments, func(argument field) bool { return argument.text == "exec" || argument.text == "run" })
	if at < 0 {
		return
	}
	there := r.inside()
	there.found = &findings{patience: r.found.patience}
	there.runs(arguments[at+1:], given, false)
	r.found.patience = there.found.patience
	if slices.Contains(there.found.kinds, DropsData) {
		r.found.add(DropsData)
	}
}

func (r *reader) documents(arguments []field, given input) {
	if strings.Contains(strings.Join(append(textsOf(arguments), given.text), " "), "dropDatabase") {
		r.found.add(DropsData)
	}
}

func (r *reader) script(texts []string, given input) {
	text := strings.ToLower(strings.Join(append(texts, given.text), " "))
	if strings.Contains(text, "administrator privileges") {
		r.found.add(BecomesRoot)
	}
	if strings.Contains(text, "shut down") || strings.Contains(text, "restart") {
		r.found.add(TurnsOff)
	}
	if _, inner, isShell := strings.Cut(text, "do shell script "); isShell {
		r.inside().text(strings.Trim(inner, `"' `))
	}
}

func (r *reader) power(arguments []field) {
	for _, argument := range arguments {
		if turningOff.has(argument.text) || argument.text == "0" || argument.text == "6" {
			r.found.add(TurnsOff)
		}
	}
}

func (r *reader) writes(arguments []field) {
	for _, argument := range arguments {
		if isDisk(field{text: strings.TrimPrefix(argument.text, "of=")}) {
			r.found.add(WritesDisk)
		}
	}
}

func isDisk(target field) bool {
	isDevice := strings.HasPrefix(target.text, "/dev/") && !strings.HasPrefix(target.text, "/dev/fd/") &&
		!strings.HasPrefix(target.text, "/dev/tcp/") && !strings.HasPrefix(target.text, "/dev/udp/") && !strings.HasPrefix(target.text, "/dev/shm/")
	return isDevice && !quietPlaces.has(target.text)
}
