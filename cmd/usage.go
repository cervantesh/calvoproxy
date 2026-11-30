package main

import (
	"fmt"
	"io"
)

// subcommandHelp lists what main dispatches before the server boots. Keep it in
// step with the switch in main(); TestEverySubcommandIsDocumented checks that.
var subcommandHelp = []struct{ name, summary string }{
	{"chat", "talk to the running proxy from the terminal"},
	{"doctor", "first-run self-check"},
	{"login", "browser sign-in with OpenRouter; stores a per-user key"},
	{"logout", "remove the stored OpenRouter key"},
	{"setup", "point hermes, claude-code or codex at the proxy (--check by default)"},
	{"update", "replace this binary with the latest signed release"},
	{"version", "print the version"},
	{"whoami", "show which OpenRouter key is in use"},
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "usage: calvoproxy [command]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "With no command, starts the proxy server.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "commands:")
	for _, c := range subcommandHelp {
		fmt.Fprintf(w, "  %-8s  %s\n", c.name, c.summary)
	}
}

// unknownCommand rejects an argument main does not recognise. The server takes
// no arguments, so anything left over is a typo or a removed command
// (compact-tools went away in 0.21.0). Falling through used to boot a second
// server instead, which loaded the policy and score store and then failed to
// bind next to the one already running: the worst possible way to say "no such
// command".
func unknownCommand(arg string, w io.Writer) int {
	fmt.Fprintf(w, "calvoproxy: unknown command %q\n\n", arg)
	printUsage(w)
	return 2
}
