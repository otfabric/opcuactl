// SPDX-License-Identifier: MIT

package opcuactl

import (
	"os"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const commandsDoc = "../../docs/commands.md"

// flagRow is the row of a flag in docs/commands.md: its type, usage and
// default as --help prints them.
func flagRow(f *pflag.Flag) string {
	name := "`--" + f.Name + "`"
	if f.Shorthand != "" {
		name += ", `-" + f.Shorthand + "`"
	}
	typ, usage := pflag.UnquoteUsage(f)
	fs := pflag.NewFlagSet("", pflag.ContinueOnError)
	fs.AddFlag(f)
	_, def, _ := strings.Cut(strings.TrimSpace(fs.FlagUsages()), usage)
	if typ != "" {
		typ = "`" + typ + "`"
	}
	text := strings.NewReplacer("|", `\|`, "<", "&lt;", ">", "&gt;").Replace(usage + def)
	return "| " + name + " | " + typ + " | " + text + " |"
}

// commandFlags are the documented flags of cmd: its own, and for the root the
// global ones.
func commandFlags(cmd *cobra.Command) []string {
	var rows []string
	cmd.LocalFlags().VisitAll(func(f *pflag.Flag) {
		if !f.Hidden && f.Name != "help" && f.Name != "version" {
			rows = append(rows, flagRow(f))
		}
	})
	return rows
}

// TestCommandsDoc compares docs/commands.md with the commands: every command
// has its section, whose table has exactly its flags, as --help shows them.
// OPCUACTL_UPDATE_DOCS=1 writes the tables of the sections that exist.
func TestCommandsDoc(t *testing.T) {
	b, err := os.ReadFile(commandsDoc)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{"Global flags": commandFlags(rootCmd)}
	var walk func(cmd *cobra.Command)
	walk = func(cmd *cobra.Command) {
		for _, c := range cmd.Commands() {
			if !c.Hidden && c.Name() != "help" {
				want[c.CommandPath()] = commandFlags(c)
				walk(c)
			}
		}
	}
	walk(rootCmd)

	var out []string
	seen := map[string]bool{}
	sections := strings.Split("\n"+string(b), "\n## ")
	for i, s := range sections {
		name, _, _ := strings.Cut(s, "\n")
		rows, ok := want[name]
		if i == 0 || !ok {
			if strings.HasPrefix(name, "opcuactl ") {
				t.Errorf("docs/commands.md documents %q, which does not exist", name)
			}
			out = append(out, s)
			continue
		}
		seen[name] = true
		var kept, got []string
		at := -1
		for _, line := range strings.Split(s, "\n") {
			if strings.HasPrefix(line, "| `-") {
				if at < 0 {
					at = len(kept)
				}
				got = append(got, line)
				continue
			}
			kept = append(kept, line)
		}
		if strings.Join(got, "\n") != strings.Join(rows, "\n") {
			if os.Getenv("OPCUACTL_UPDATE_DOCS") == "" || at < 0 {
				t.Errorf("docs/commands.md, %s: the flags differ (OPCUACTL_UPDATE_DOCS=1 go test -run TestCommandsDoc ./cmd/opcuactl writes them)\nhave:\n%s\nwant:\n%s",
					name, strings.Join(got, "\n"), strings.Join(rows, "\n"))
			} else {
				kept = append(kept[:at:at], append(rows, kept[at:]...)...)
				s = strings.Join(kept, "\n")
			}
		}
		out = append(out, s)
	}
	for name := range want {
		if !seen[name] {
			t.Errorf("docs/commands.md has no section %q", name)
		}
	}
	if text := strings.TrimPrefix(strings.Join(out, "\n## "), "\n"); os.Getenv("OPCUACTL_UPDATE_DOCS") != "" && text != string(b) {
		if err := os.WriteFile(commandsDoc, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
