package main

import (
	"flag"
	"fmt"
	"io"
	"slices"
	"strings"
)

type described struct {
	name string
	does string
}

type describedGroup struct {
	title    string
	commands []described
}

var describedGroups = []describedGroup{
	{"Send and share", []described{
		{"send", "send files or folders to a device, or to all of them"},
		{"copy", "share a text with the clipboards of all your devices"},
		{"paste", "print the text that was copied last on any of your devices"},
		{"tell", "run a command and tell your devices when it has ended"},
	}},
	{"Agents and heavy work", []described{
		{"watch-agents", "let agents in terminals tell your devices when they wait or are done"},
		{"owner-key", "let the key of your phone allow what an agent may not do alone"},
		{"heavy", "run a command that needs many processors when it is its turn"},
		{"try-limit", "measure how well a limit for agents works on this computer"},
	}},
	{"This computer", []described{
		{"install", "connect this computer to the hub, or change its settings"},
		{"uninstall", "remove the node and everything that belongs to it"},
		{"find-hub", "list the hubs on this tailnet as JSON"},
		{"copies", "list the copies of backups on this computer, or write one to a file"},
		{"version", "print the version"},
		{"licenses", "print the licenses of the software inside"},
	}},
	{"The hub, used by hub.sh", []described{
		{"hub", "run the hub"},
		{"status", "print how the hub on this computer is doing"},
		{"health", "end with exit code 0 when the hub on this computer is ready"},
		{"migrate", "prepare the database for this version, as the hub does at its start"},
		{"backup", "write the data of the hub to the standard output"},
		{"backups", "list the backups that the hub keeps"},
		{"restore", "read a backup from the standard input and put it in the hub"},
		{"openapi", "print the description of the API"},
	}},
	{"Started by the service and the desktop app", []described{
		{"node", "link this computer to the hub"},
		{"news", "print what is new from other devices"},
		{"deliver", "send and download files"},
	}},
}

func usage() string {
	var text strings.Builder
	text.WriteString("tsyn connects the computers and phones on a tailnet.\n\nUsage: tsyn <command> [options]\n")
	for _, group := range describedGroups {
		fmt.Fprintf(&text, "\n%s:\n", group.title)
		for _, command := range group.commands {
			fmt.Fprintf(&text, "  %-14s%s\n", command.name, command.does)
		}
	}
	text.WriteString("\n\"tsyn <command> --help\" explains a command and its options.\n")
	return text.String()
}

func isHelp(argument string) bool {
	return slices.Contains([]string{"--help", "-help", "-h"}, argument)
}

func explain(output io.Writer, name, arguments string) {
	for _, group := range describedGroups {
		for _, command := range group.commands {
			if command.name == name {
				_, _ = fmt.Fprintf(output, "Usage: tsyn %s%s\n\n%s%s.\n", name, arguments, strings.ToUpper(command.does[:1]), command.does[1:])
			}
		}
	}
}

func explainOptions(options *flag.FlagSet, name string) {
	arguments := ""
	options.VisitAll(func(*flag.Flag) { arguments = " [options]" })
	explain(options.Output(), name, arguments)
	if arguments != "" {
		_, _ = fmt.Fprintln(options.Output())
		options.PrintDefaults()
	}
}
