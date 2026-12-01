// SPDX-License-Identifier: MIT

package opcuactl

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"slices"

	"github.com/otfabric/go-opcua"
	"github.com/otfabric/go-opcua/pubsub"
	"github.com/otfabric/go-opcua/pubsub/remote"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/opcuactl/internal/format"
	"github.com/otfabric/opcuactl/internal/model"
	"github.com/spf13/cobra"
)

// The --mode values of pubsub config import.
const (
	importAdd    = "add"
	importUpdate = "update"
	importRemove = "remove"
)

var importModes = []string{importAdd, importUpdate, importRemove}

// importStep is an element operation of an import.
type importStep struct {
	ref    *ua.PubSubConfigurationRefDataType
	change model.Change
}

// importPlan collects the element operations that bring the elements of a
// file to a server.
type importPlan struct {
	mode  string
	steps []importStep
	err   error
}

// element plans the operation on one element. exists and same compare it with
// the one of its name on the server.
func (p *importPlan) element(kind ua.PubSubConfigurationRefMask, what string, at [3]int, exists, same bool) {
	for _, i := range at {
		if i > math.MaxUint16 {
			p.err = errors.Join(p.err, fmt.Errorf("%s: an index of an element operation is at most %d", what, math.MaxUint16))
			return
		}
	}
	op, status := ua.PubSubConfigurationRefMaskElementAdd, ua.StatusOK
	ch := change(importAdd, what)
	switch {
	case p.mode == importRemove:
		op, ch.Action = ua.PubSubConfigurationRefMaskElementRemove, importRemove
		if !exists {
			status = ua.StatusBadNoMatch
		}
	case p.mode == importUpdate && exists:
		if same {
			return
		}
		op, ch.Action = ua.PubSubConfigurationRefMaskElementModify, "modify"
	case exists:
		status = ua.StatusBadBrowseNameDuplicated
	}
	ch.Status, ch.StatusCode = status.Symbol(), status.Uint32()
	p.steps = append(p.steps, importStep{ref: remote.Ref(op, kind, uint16(at[0]), uint16(at[1]), uint16(at[2])), change: ch})
}

// each calls f for every element of want with its path and the element of its
// name in have, nil for none.
func each[T any](p *importPlan, kind, parent string, want, have []*T, name func(*T) string, f func(i int, path string, w, h *T)) {
	for i, w := range want {
		if w == nil {
			p.err = errors.Join(p.err, fmt.Errorf("%s%s %d is null", parent, kind, i))
			continue
		}
		n := name(w)
		var match *T
		if j := slices.IndexFunc(have, func(h *T) bool { return h != nil && name(h) == n }); j >= 0 {
			match = have[j]
		}
		f(i, fmt.Sprintf("%s%s %q", parent, kind, n), w, match)
	}
}

// sameElement reports whether two elements have the same encoding.
func sameElement(a, b any) bool {
	x, err1 := ua.Encode(a)
	y, err2 := ua.Encode(b)
	return err1 == nil && err2 == nil && bytes.Equal(x, y)
}

// without returns a copy of the element *v that clear changed, such as one
// without its children.
func without[T any](v *T, clear func(*T)) *T {
	if v == nil {
		return nil
	}
	c := *v
	clear(&c)
	return &c
}

// plain plans the elements without children.
func plain[T any](p *importPlan, kind ua.PubSubConfigurationRefMask, what string, want, have []*T, name func(*T) string) {
	each(p, what, "", want, have, name, func(i int, path string, w, h *T) {
		p.element(kind, path, [3]int{0, 0, i}, h != nil, sameElement(w, h))
	})
}

// newImportPlan plans the import of file to a server with the configuration
// have: an operation per element, since adding a connection or a group does
// not add what is in it, and the removal of the uppermost elements only.
func newImportPlan(mode string, file, have *ua.PubSubConfiguration2DataType) (*importPlan, error) {
	p := &importPlan{mode: mode}
	plain(p, ua.PubSubConfigurationRefMaskReferencePubDataset, "dataset", file.PublishedDataSets, have.PublishedDataSets,
		func(d *ua.PublishedDataSetDataType) string { return d.Name })
	plain(p, ua.PubSubConfigurationRefMaskReferenceSubDataset, "subscribed dataset", file.SubscribedDataSets, have.SubscribedDataSets,
		func(d *ua.StandaloneSubscribedDataSetDataType) string { return d.Name })
	plain(p, ua.PubSubConfigurationRefMaskReferenceSecurityGroup, "security group", file.SecurityGroups, have.SecurityGroups,
		func(g *ua.SecurityGroupDataType) string {
			if g.Name == "" {
				return g.SecurityGroupID
			}
			return g.Name
		})
	plain(p, ua.PubSubConfigurationRefMaskReferencePushTarget, "push target", file.PubSubKeyPushTargets, have.PubSubKeyPushTargets,
		func(t *ua.PubSubKeyPushTargetDataType) string { return t.ApplicationURI })
	each(p, "connection", "", file.Connections, have.Connections, func(c *ua.PubSubConnectionDataType) string { return c.Name },
		func(ci int, path string, w, h *ua.PubSubConnectionDataType) { p.connection(ci, path, w, h) })
	return p, p.err
}

func (p *importPlan) connection(ci int, path string, w, h *ua.PubSubConnectionDataType) {
	own := func(c *ua.PubSubConnectionDataType) { c.WriterGroups, c.ReaderGroups = nil, nil }
	p.element(ua.PubSubConfigurationRefMaskReferenceConnection, path, [3]int{ci, 0, 0}, h != nil, sameElement(without(w, own), without(h, own)))
	if p.mode == importRemove {
		return
	}
	if h == nil {
		h = &ua.PubSubConnectionDataType{}
	}
	each(p, "writer group", path+" ", w.WriterGroups, h.WriterGroups, func(g *ua.WriterGroupDataType) string { return g.Name },
		func(gi int, path string, w, h *ua.WriterGroupDataType) {
			own := func(g *ua.WriterGroupDataType) { g.DataSetWriters = nil }
			p.element(ua.PubSubConfigurationRefMaskReferenceWriterGroup, path, [3]int{ci, gi, 0}, h != nil, sameElement(without(w, own), without(h, own)))
			if h == nil {
				h = &ua.WriterGroupDataType{}
			}
			each(p, "writer", path+" ", w.DataSetWriters, h.DataSetWriters, func(x *ua.DataSetWriterDataType) string { return x.Name },
				func(i int, path string, w, h *ua.DataSetWriterDataType) {
					p.element(ua.PubSubConfigurationRefMaskReferenceWriter, path, [3]int{ci, gi, i}, h != nil, sameElement(w, h))
				})
		})
	each(p, "reader group", path+" ", w.ReaderGroups, h.ReaderGroups, func(g *ua.ReaderGroupDataType) string { return g.Name },
		func(gi int, path string, w, h *ua.ReaderGroupDataType) {
			own := func(g *ua.ReaderGroupDataType) { g.DataSetReaders = nil }
			p.element(ua.PubSubConfigurationRefMaskReferenceReaderGroup, path, [3]int{ci, gi, 0}, h != nil, sameElement(without(w, own), without(h, own)))
			if h == nil {
				h = &ua.ReaderGroupDataType{}
			}
			each(p, "reader", path+" ", w.DataSetReaders, h.DataSetReaders, func(x *ua.DataSetReaderDataType) string { return x.Name },
				func(i int, path string, w, h *ua.DataSetReaderDataType) {
					p.element(ua.PubSubConfigurationRefMaskReferenceReader, path, [3]int{ci, gi, i}, h != nil, sameElement(w, h))
				})
		})
}

// refs are the references of the plan, as CloseAndUpdate takes them.
func (p *importPlan) refs() []*ua.PubSubConfigurationRefDataType {
	out := make([]*ua.PubSubConfigurationRefDataType, len(p.steps))
	for i, s := range p.steps {
		out[i] = s.ref
	}
	return out
}

// changes are the operations of the plan and how many of them cannot succeed.
func (p *importPlan) changes() (out []model.Change, conflicts int) {
	out = []model.Change{}
	for _, s := range p.steps {
		if s.change.StatusCode != 0 {
			conflicts++
		}
		out = append(out, s.change)
	}
	return out, conflicts
}

// readPubSubConfiguration reads a PubSubConfiguration2DataType in the OPC UA
// JSON or XML DataEncoding.
func readPubSubConfiguration(file string) (*ua.PubSubConfiguration2DataType, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, exitCode(exitInvalidInput, err)
	}
	cfg, decode := new(ua.PubSubConfiguration2DataType), ua.DecodeJSON
	if b = bytes.TrimSpace(b); bytes.HasPrefix(b, []byte("<")) {
		decode = ua.DecodeXML
	}
	if err := decode(b, cfg); err != nil {
		return nil, exitCodef(exitInvalidInput, "%s: %w", file, err)
	}
	return cfg, nil
}

// checkPubSubConfiguration checks the connections and data sets of file, with
// the data sets of a server that its writers may name.
func checkPubSubConfiguration(file *ua.PubSubConfiguration2DataType, have []*ua.PublishedDataSetDataType) error {
	cfg := &ua.PubSubConfigurationDataType{PublishedDataSets: slices.Clone(file.PublishedDataSets), Connections: file.Connections}
	for _, d := range have {
		if d != nil && !slices.ContainsFunc(cfg.PublishedDataSets, func(x *ua.PublishedDataSetDataType) bool { return x != nil && x.Name == d.Name }) {
			cfg.PublishedDataSets = append(cfg.PublishedDataSets, d)
		}
	}
	return pubsub.Validate(cfg)
}

func newPubSubImportCmd() *cobra.Command {
	var (
		mode                           string
		partial, dryRun, validate, yes bool
	)
	cmd := &cobra.Command{
		Use:   "import <file>",
		Short: "Change the PubSub configuration of a server from a file (CloseAndUpdate)",
		Long: `Change the PubSub configuration of a server from a file, through its
PubSubConfiguration file (CloseAndUpdate, Part 14 §9.1.3.7.6). The file is a
PubSubConfiguration2DataType in the OPC UA JSON or XML encoding, as
pubsub config export writes it: the published and standalone subscribed data
sets, the connections with their groups, writers and readers, the
SecurityGroups and the push targets. Elements are known by their names, an
element without one gets the name the server gives it.

--mode says what becomes of them:
  add     add every element (the default); one the server has is refused
  update  add those the server does not have and modify those that differ,
          compared with the configuration of the server
  remove  remove the data sets, connections, SecurityGroups and push targets
          of the file, with what is in them

The server makes all of the changes or none; --partial lets it make those it
can. The DefaultSecurityKeyServices and ConfigurationProperties of the file go
with it, unless --mode remove. NodeIds in the file have the namespace indexes
of the server it is imported to.

--validate checks the file by itself, without a server. --dry-run reads the
configuration of the server and prints the changes, with those the server
would refuse, and changes nothing. Both exit 1 when there is a problem. They
check the connections and data sets by the rules of go-opcua; a server may
take more or less.

Examples:
  opcuactl pubsub config import pubsub.json --validate
  opcuactl pubsub config import pubsub.json -e opc.tcp://localhost:4840 --security-mode SignAndEncrypt --security-policy Basic256Sha256 --cert client.pem --key client.key --trusted-cert server.der --mode update --dry-run
  opcuactl pubsub config import pubsub.json -e opc.tcp://localhost:4840 --security-mode SignAndEncrypt --security-policy Basic256Sha256 --cert client.pem --key client.key --trusted-cert server.der --mode update --yes`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if !slices.Contains(importModes, mode) {
				return exitCodef(exitUsage, "unknown --mode %q (add|update|remove)", mode)
			}
			if validate && dryRun {
				return exitCodef(exitUsage, "--validate and --dry-run are exclusive")
			}
			file, err := readPubSubConfiguration(args[0])
			if err != nil {
				return err
			}
			if mode == importRemove {
				file.DefaultSecurityKeyServices, file.ConfigurationProperties = nil, nil
			}
			if _, err := newImportPlan(mode, file, &ua.PubSubConfiguration2DataType{}); err != nil {
				return exitCodef(exitInvalidInput, "%s: %w", args[0], err)
			}
			if validate {
				if err := checkPubSubConfiguration(file, nil); err != nil {
					return exitCodef(exitFindings, "%s: %w", args[0], err)
				}
				if !quiet {
					fmt.Printf("%s: valid\n", args[0])
				}
				return nil
			}
			if !dryRun {
				if ok, err := confirmChange(yes, fmt.Sprintf("Change the PubSub configuration of %s (%s %s)?", connCfg.Endpoint, mode, args[0])); !ok {
					return err
				}
			}
			return withRemote(func(ctx context.Context, _ *opcua.Client, r *remote.Client) error {
				have, err := r.ReadConfiguration(ctx)
				if err != nil {
					return err
				}
				// The elements are those of the plan above: no error.
				plan, _ := newImportPlan(mode, file, have)
				if dryRun {
					return importDryRun(plan, file, have)
				}
				return importConfiguration(ctx, r, plan, file, !partial)
			})
		},
	}
	f := cmd.Flags()
	f.StringVar(&mode, "mode", importAdd, "What to do with the elements of the file (add|update|remove)")
	f.BoolVar(&partial, "partial", false, "Let the server make the changes it can instead of all or none")
	f.BoolVar(&dryRun, "dry-run", false, "Print the changes, compared with the configuration of the server, and make none")
	f.BoolVar(&validate, "validate", false, "Check the file, without a server")
	yesFlag(cmd, &yes)
	_ = cmd.RegisterFlagCompletionFunc("mode", fixedCompletion(importModes))
	return cmd
}

// importDryRun prints the plan.
func importDryRun(plan *importPlan, file, have *ua.PubSubConfiguration2DataType) error {
	changes, conflicts := plan.changes()
	if err := printChanges(changes); err != nil {
		return err
	}
	if plan.mode != importRemove {
		if err := checkPubSubConfiguration(file, have.PublishedDataSets); err != nil {
			return exitCode(exitFindings, err)
		}
	}
	if conflicts > 0 {
		return exitCodef(exitFindings, "the server would refuse %d of %d changes", conflicts, len(changes))
	}
	return nil
}

// importConfiguration makes the changes of the plan.
func importConfiguration(ctx context.Context, r *remote.Client, plan *importPlan, file *ua.PubSubConfiguration2DataType, complete bool) error {
	changes, _ := plan.changes()
	if len(changes) == 0 && len(file.DefaultSecurityKeyServices) == 0 && len(file.ConfigurationProperties) == 0 {
		return printChanges(changes)
	}
	res, err := r.UpdateConfiguration(ctx, file, plan.refs(), complete)
	if err != nil {
		return err
	}
	return importResult(changes, res)
}

// importResult reports what the server did of the changes.
func importResult(changes []model.Change, res *remote.UpdateResult) error {
	if len(res.Results) != len(changes) {
		return fmt.Errorf("CloseAndUpdate returned %d results for %d references", len(res.Results), len(changes))
	}
	refused := errors.New("no result tells why")
	first := true
	for i, code := range res.Results {
		changes[i].Status, changes[i].StatusCode = code.Symbol(), code.Uint32()
		if isBadStatus(code) && first {
			first, refused = false, fmt.Errorf("%s %s: %w", changes[i].Action, changes[i].Target, code)
		}
		if len(res.Objects) == len(changes) && changes[i].Action == importAdd && !isBadStatus(code) && res.Objects[i] != nil {
			changes[i].NodeID = res.Objects[i].String()
		}
	}
	if res.ChangesApplied || len(changes) == 0 {
		return writeChanges(changes)
	}
	// Nothing was applied: the Good results are of changes not made.
	for i := range changes {
		if !isBadStatus(ua.StatusCode(changes[i].StatusCode)) {
			changes[i].Status, changes[i].NodeID = "NotApplied", ""
		}
	}
	if err := printChanges(changes); err != nil {
		return err
	}
	format.Errf("the server changed nothing: %v", refused)
	return exitCode(exitProtocol, refused)
}
