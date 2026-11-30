package main

import (
	"bytes"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestUnknownCommandFailsWithUsage(t *testing.T) {
	var buf bytes.Buffer
	if code := unknownCommand("compact-tools", &buf); code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	out := buf.String()
	if !strings.Contains(out, `unknown command "compact-tools"`) {
		t.Fatalf("missing error line:\n%s", out)
	}
	if !strings.Contains(out, "usage: calvoproxy") {
		t.Fatalf("missing usage:\n%s", out)
	}
}

// Every case in main()'s subcommand switch must appear in the usage text, so a
// new command cannot be added without showing up in --help.
func TestEverySubcommandIsDocumented(t *testing.T) {
	src, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	body := string(src)
	start := strings.Index(body, "// Subcommands handled before the server boots.")
	if start < 0 {
		t.Fatal("subcommand switch marker not found in main.go")
	}
	end := strings.Index(body[start:], "default:")
	if end < 0 {
		t.Fatal("default case not found after the subcommand switch")
	}
	documented := map[string]bool{}
	for _, c := range subcommandHelp {
		documented[c.name] = true
	}
	for _, m := range regexp.MustCompile(`case "([a-z][a-z-]*)"`).FindAllStringSubmatch(body[start:start+end], -1) {
		if name := m[1]; name != "help" && !documented[name] {
			t.Errorf("subcommand %q is dispatched by main() but missing from subcommandHelp", name)
		}
	}
}
