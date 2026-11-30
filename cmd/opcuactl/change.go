// SPDX-License-Identifier: MIT

package opcuactl

import (
	"errors"
	"fmt"
	"os"

	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/opcuactl/internal/format"
	"github.com/otfabric/opcuactl/internal/model"
	"github.com/spf13/cobra"
)

// yesFlag adds the --yes flag of a command that changes the server.
func yesFlag(cmd *cobra.Command, yes *bool) {
	cmd.Flags().BoolVar(yes, "yes", false, "Make the change without asking (required without a terminal)")
}

// confirmChange reports whether a change goes ahead: with --yes, or after a
// yes on the terminal. Without a terminal there is nobody to ask: the change
// needs --yes (exit 2).
func confirmChange(yes bool, question string) (bool, error) {
	if !yes && !stdinIsTerminal() {
		return false, exitCodef(exitUsage, "this changes the server: confirm it with --yes (there is no terminal to ask on): %s", question)
	}
	return confirmed(yes, os.Stdin, question), nil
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
		if ua.StatusCode(r.StatusCode) != ua.StatusOK && ua.StatusCode(r.StatusCode).Uint32()&0x80000000 != 0 {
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
