// SPDX-License-Identifier: MIT

package opcuactl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/otfabric/go-opcua"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/go-opcua/uamethod"
	"github.com/otfabric/opcuactl/internal/model"
	"github.com/spf13/cobra"
)

var serverStates = []struct {
	name  string
	state ua.ServerState
}{
	{"running", ua.ServerStateRunning},
	{"failed", ua.ServerStateFailed},
	{"no-configuration", ua.ServerStateNoConfiguration},
	{"suspended", ua.ServerStateSuspended},
	{"shutdown", ua.ServerStateShutdown},
	{"test", ua.ServerStateTest},
}

func serverStateNames() []string {
	out := make([]string, len(serverStates))
	for i, s := range serverStates {
		out[i] = s.name
	}
	return out
}

func newDiagnosticsRequestStateCmd() *cobra.Command {
	var (
		reason, returnTime string
		seconds            uint32
		restart, yes       bool
	)
	cmd := &cobra.Command{
		Use:   "request-state <state>",
		Short: "Ask the server to change its state (shutdown, restart)",
		Long: `Call RequestServerStateChange (OPC 10000-5 §9.4) with the state ` + strings.Join(serverStateNames(), ", ") + `.
Servers accept it from administrators only, and may accept no state at all.

It asks on a terminal, and needs --yes without one.

Examples:
  opcuactl diagnostics request-state shutdown -e opc.tcp://plc:4840 --auth username --username admin --password-file admin.txt --in 60 --reason "Maintenance"
  opcuactl diagnostics request-state running --restart -e opc.tcp://plc:4840 --auth username --username admin --password-file admin.txt --yes`,
		Args:      cobra.ExactArgs(1),
		ValidArgs: serverStateNames(),
		RunE: func(_ *cobra.Command, args []string) error {
			in := &uamethod.ServerTypeRequestServerStateChangeInput{
				State: -1, SecondsTillShutdown: seconds, Reason: ua.NewLocalizedText(reason), Restart: restart,
			}
			for _, s := range serverStates {
				if strings.EqualFold(args[0], s.name) {
					in.State = int32(s.state)
				}
			}
			if in.State < 0 {
				return exitCodef(exitUsage, "unknown state %q (valid: %s)", args[0], strings.Join(serverStateNames(), ", "))
			}
			if returnTime != "" {
				var err error
				if in.EstimatedReturnTime, err = time.Parse(time.RFC3339, returnTime); err != nil {
					return exitCodef(exitUsage, "invalid --return-time: %v", err)
				}
			}
			what := "state " + strings.ToLower(args[0])
			if restart {
				what += " with a restart"
			}
			if ok, err := confirmChange(yes, fmt.Sprintf("Request the %s of %s?", what, connCfg.Endpoint)); !ok {
				return err
			}
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				if err := c.RequestServerStateChange(ctx, in); err != nil {
					return changeFailed("requesting the "+what, err, map[ua.StatusCode]string{
						ua.StatusBadInvalidState:     "the server does not accept this state",
						ua.StatusBadUserAccessDenied: "only an administrator may do this",
						ua.StatusBadMethodInvalid:    "the server has no RequestServerStateChange",
					})
				}
				return writeChanges([]model.Change{change("request-state", strings.ToLower(args[0]))})
			})
		},
	}
	cmd.Flags().Uint32Var(&seconds, "in", 0, "Seconds until the shutdown")
	cmd.Flags().StringVar(&reason, "reason", "", "Reason, shown to the clients")
	cmd.Flags().StringVar(&returnTime, "return-time", "", "When the server is expected to run again, RFC 3339")
	cmd.Flags().BoolVar(&restart, "restart", false, "Restart the server before the change")
	yesFlag(cmd, &yes)
	return cmd
}
