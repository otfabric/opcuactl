// SPDX-License-Identifier: MIT

package opcuactl

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/opcuactl/internal/format"
	"github.com/otfabric/opcuactl/internal/model"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// yesFlag adds the --yes flag of a command that changes a server.
func yesFlag(cmd *cobra.Command, yes *bool) {
	cmd.Flags().BoolVar(yes, "yes", false, "Make the change without asking (required without a terminal)")
}

// stdinIsTerminal reports whether a confirmation can be asked.
var stdinIsTerminal = func() bool { return term.IsTerminal(int(os.Stdin.Fd())) }

// confirmChange reports whether a change of a server goes ahead: with --yes,
// or after a yes on the terminal. Another answer ends the command with 0.
// Without a terminal there is nobody to ask: the change needs --yes (exit
// 13). Every command that changes a server calls it before it connects.
func confirmChange(yes bool, question string) (bool, error) {
	if yes {
		return true, nil
	}
	if !stdinIsTerminal() {
		return false, errNotConfirmed("there is no terminal to ask on", question)
	}
	fmt.Fprintf(os.Stderr, "%s [y/N] ", format.Sanitize(question))
	answer, in := make(chan string, 1), bufio.NewReader(os.Stdin)
	go func() {
		line, _ := in.ReadString('\n')
		answer <- strings.ToLower(strings.TrimSpace(line))
	}()
	ctx := rootContext()
	select {
	case <-ctx.Done(): // Ctrl+C
		return false, exitCode(exitInterrupted, ctx.Err())
	case a := <-answer:
		if strings.HasPrefix(a, "y") {
			return true, nil
		}
		fmt.Fprintln(os.Stderr, "Cancelled.")
		return false, nil
	}
}

// errNotConfirmed is the refusal of a change that nobody confirmed (exit 13).
func errNotConfirmed(why, question string) error {
	return exitCodef(exitSafety, "nothing was sent: confirm the change with --yes (%s): %s", why, question)
}

// changeFailed prints and classifies the failure of a change or of a Method
// of the server.
func changeFailed(what string, err error, hints map[ua.StatusCode]string) error {
	msg := fmt.Sprintf("%s: %v", what, err)
	for code, hint := range hints {
		if errors.Is(err, code) {
			msg += " (" + hint + ")"
			break
		}
	}
	format.Errf("%s", msg)
	return exitCode(exitProtocol, err)
}

// writeChanges prints the results of changes: 0 when every one succeeded, 7
// when some failed, 6 when all failed.
func writeChanges(results []model.Change) error {
	failed := 0
	for _, r := range results {
		if isBadStatus(ua.StatusCode(r.StatusCode)) {
			failed++
		}
	}
	if err := printChanges(results); err != nil {
		return err
	}
	switch {
	case failed == 0:
		return nil
	case failed < len(results):
		return exitCodef(exitPartial, "%d of %d changes failed", failed, len(results))
	}
	first := ua.StatusCode(results[0].StatusCode)
	return exitCode(exitProtocol, fmt.Errorf("every change failed: %w", first))
}

func printChanges(results []model.Change) error {
	if format.ParseFormat(outputFormat) != format.Table {
		return newWriter().Write(results)
	}
	if quiet {
		for _, r := range results {
			if r.NodeID != "" {
				fmt.Println(r.NodeID)
			}
		}
		return nil
	}
	rows := make([][]string, len(results))
	for i, r := range results {
		rows[i] = []string{r.Action, r.Target, r.NodeID, r.Status}
	}
	return newWriter().WriteTable([]string{"ACTION", "TARGET", "NEW NODE", "STATUS"}, rows)
}

// change is a done change.
func change(action, target string) model.Change {
	return model.Change{Action: action, Target: target, Status: ua.StatusOK.Symbol()}
}
