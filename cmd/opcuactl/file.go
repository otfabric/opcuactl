// SPDX-License-Identifier: MIT

package opcuactl

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/otfabric/go-opcua"
	"github.com/otfabric/go-opcua/filetransfer"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/opcuactl/internal/format"
	"github.com/otfabric/opcuactl/internal/model"
	"github.com/otfabric/opcuactl/internal/parse"
	"github.com/spf13/cobra"
)

var fileHints = map[ua.StatusCode]string{
	ua.StatusBadNotWritable:          "the file is read-only, or open for reading elsewhere",
	ua.StatusBadNotReadable:          "the file is open for writing elsewhere",
	ua.StatusBadInvalidState:         "the file is open elsewhere",
	ua.StatusBadBrowseNameDuplicated: "the name exists already",
	ua.StatusBadMethodInvalid:        "the node is not a file or directory of OPC UA file transfer",
	ua.StatusBadNodeIDUnknown:        "the server has no such file or directory; --root names the directory paths start at",
	ua.StatusBadUserAccessDenied:     "the session may not do this",
	ua.StatusBadOutOfMemory:          "the server has no room for it",
}

// fileRoot is the --root flag: where paths start.
type fileRoot struct {
	root string
	node *ua.NodeID
}

func (r *fileRoot) register(cmd *cobra.Command) {
	cmd.Flags().StringVar(&r.root, "root", "i=16314", "Directory that paths start at (default: the FileSystem object)")
}

func (r *fileRoot) parse() error {
	var err error
	if r.node, err = parse.NodeID(r.root); err != nil {
		return exitCodef(exitUsage, "invalid --root: %v", err)
	}
	return nil
}

func newFileCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "file",
		Aliases: []string{"files"},
		Short:   "Read and write the files of a server (Part 20 file transfer)",
		Long: `List, read and write the files of a server through OPC UA file transfer
(OPC 10000-20): FileType objects, and the directories of a file system.

A file or directory is a path from --root, by default the FileSystem object
(i=16314): reports/day.csv. A NodeId names one directly: ns=2;s=Firmware.

Commands that change something ask on a terminal, and need --yes without
one.

Examples:
  opcuactl file ls -e opc.tcp://plc:4840 --recursive
  opcuactl file get -e opc.tcp://plc:4840 reports/day.csv --out day.csv
  opcuactl file put -e opc.tcp://plc:4840 recipe.json recipes/recipe.json --yes
  opcuactl file info -e opc.tcp://plc:4840 "ns=2;s=Firmware"`,
	}
	cmd.AddCommand(newFileLsCmd(), newFileInfoCmd(), newFileGetCmd(), newFilePutCmd(), newFileMkdirCmd(), newFileRmCmd(), newFileMvCmd())
	return cmd
}

// fileNode is a file or directory a path names, and the directory it is in
// (nil for a NodeId and the root).
type fileNode struct {
	entry  filetransfer.Entry
	parent *filetransfer.Directory
}

// splitPath returns the names of a path.
func splitPath(p string) []string {
	return strings.FieldsFunc(p, func(r rune) bool { return r == '/' })
}

// find returns what a path or NodeId names.
func (r *fileRoot) find(ctx context.Context, c *opcua.Client, p string) (*fileNode, error) {
	if n, err := parse.NodeID(p); err == nil && strings.Contains(p, "=") {
		return &fileNode{entry: filetransfer.Entry{NodeID: n, Name: p}}, nil
	}
	dir := filetransfer.NewDirectory(c, r.node)
	found := &fileNode{entry: filetransfer.Entry{NodeID: r.node, Name: "/", Dir: true}}
	names := splitPath(p)
	for i, name := range names {
		entries, err := dir.Entries(ctx)
		if err != nil {
			return nil, changeFailed("reading the directory /"+strings.Join(names[:i], "/"), err, fileHints)
		}
		var next *filetransfer.Entry
		for _, e := range entries {
			if e.Name == name {
				next = &e
			}
		}
		if next == nil {
			return nil, exitCodef(exitInvalidInput, "no file or directory /%s", strings.Join(names[:i+1], "/"))
		}
		if i < len(names)-1 && !next.Dir {
			return nil, exitCodef(exitInvalidInput, "/%s is a file", strings.Join(names[:i+1], "/"))
		}
		found = &fileNode{entry: *next, parent: dir}
		dir = dir.Directory(next.NodeID)
	}
	return found, nil
}

// findParent returns the directory of a new file or directory, and its name.
func (r *fileRoot) findParent(ctx context.Context, c *opcua.Client, p string) (*filetransfer.Directory, string, error) {
	names := splitPath(p)
	if len(names) == 0 {
		return nil, "", exitCodef(exitUsage, "a path with a name is required")
	}
	parent, err := r.find(ctx, c, strings.Join(names[:len(names)-1], "/"))
	if err != nil {
		return nil, "", err
	}
	if !parent.entry.Dir {
		return nil, "", exitCodef(exitInvalidInput, "%s is a file", parent.entry.Name)
	}
	return filetransfer.NewDirectory(c, parent.entry.NodeID), names[len(names)-1], nil
}

func newFileLsCmd() *cobra.Command {
	var (
		root      fileRoot
		recursive bool
	)
	cmd := &cobra.Command{
		Use:   "ls [path]",
		Short: "List a directory",
		Long: `List the files and directories of a directory, with the size, the
writability and the modification time of each file.

Examples:
  opcuactl file ls -e opc.tcp://plc:4840
  opcuactl file ls -e opc.tcp://plc:4840 reports --recursive --format json
  opcuactl file ls -e opc.tcp://plc:4840 --root "ns=2;s=Logs"`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if err := root.parse(); err != nil {
				return err
			}
			p := ""
			if len(args) > 0 {
				p = args[0]
			}
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				n, err := root.find(ctx, c, p)
				if err != nil {
					return err
				}
				prefix := ""
				if n.parent != nil {
					prefix = strings.Join(splitPath(p), "/") + "/"
				}
				files := []model.File{}
				if err := listFiles(ctx, filetransfer.NewDirectory(c, n.entry.NodeID), prefix, recursive, &files); err != nil {
					return err
				}
				return writeFiles(files)
			})
		},
	}
	root.register(cmd)
	cmd.Flags().BoolVarP(&recursive, "recursive", "r", false, "List the directories below too")
	return cmd
}

func listFiles(ctx context.Context, dir *filetransfer.Directory, prefix string, recursive bool, out *[]model.File) error {
	entries, err := dir.Entries(ctx)
	if err != nil {
		return changeFailed("reading the directory", err, fileHints)
	}
	for _, e := range entries {
		f := model.File{Path: prefix + e.Name, NodeID: e.NodeID.String(), Directory: e.Dir}
		if !e.Dir {
			info, err := dir.File(e.NodeID).Info(ctx)
			if err != nil {
				return changeFailed("reading "+f.Path, err, fileHints)
			}
			setFileInfo(&f, info)
		}
		*out = append(*out, f)
		if e.Dir && recursive {
			if err := listFiles(ctx, dir.Directory(e.NodeID), f.Path+"/", true, out); err != nil {
				return err
			}
		}
	}
	return nil
}

func setFileInfo(f *model.File, info *filetransfer.Info) {
	f.Size, f.Writable, f.UserWritable = &info.Size, info.Writable, info.UserWritable
	f.OpenCount, f.MimeType, f.Modified = info.OpenCount, info.MimeType, model.FormatTimestamp(info.LastModifiedTime)
}

func writeFiles(files []model.File) error {
	if quiet {
		for _, f := range files {
			format.Printf("%s\n", f.Path)
		}
		return nil
	}
	if format.ParseFormat(outputFormat) != format.Table {
		return newWriter().Write(files)
	}
	rows := make([][]string, len(files))
	for i, f := range files {
		rows[i] = []string{"dir", f.Path, "", "", "", f.NodeID}
		if f.Size != nil {
			access := "r"
			if f.UserWritable {
				access = "rw"
			}
			rows[i] = []string{"file", f.Path, fmt.Sprint(*f.Size), access, f.Modified, f.NodeID}
		}
	}
	return newWriter().WriteTable([]string{"KIND", "PATH", "SIZE", "ACCESS", "MODIFIED", "NODE ID"}, rows)
}

func newFileInfoCmd() *cobra.Command {
	var root fileRoot
	cmd := &cobra.Command{
		Use:   "info <path|node>",
		Short: "Show the properties of a file",
		Long: `Show the properties of a FileType object (OPC 10000-20 §4.2.1): its size,
whether it is writable (for this user), how often it is open, its MIME type
and when it was last modified.

Examples:
  opcuactl file info -e opc.tcp://plc:4840 reports/day.csv
  opcuactl file info -e opc.tcp://plc:4840 "ns=2;s=Firmware" --format json`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if err := root.parse(); err != nil {
				return err
			}
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				n, err := root.find(ctx, c, args[0])
				if err != nil {
					return err
				}
				f := model.File{Path: args[0], NodeID: n.entry.NodeID.String(), Directory: n.entry.Dir}
				if !n.entry.Dir {
					info, err := filetransfer.NewObject(c, n.entry.NodeID).Info(ctx)
					if err != nil {
						return changeFailed("reading "+args[0], err, fileHints)
					}
					setFileInfo(&f, info)
				}
				return writeFiles([]model.File{f})
			})
		},
	}
	root.register(cmd)
	return cmd
}

func newFileGetCmd() *cobra.Command {
	var (
		root     fileRoot
		out      string
		maxBytes int
	)
	cmd := &cobra.Command{
		Use:   "get <path|node>",
		Short: "Read a file",
		Long: `Read a file of the server and write it to --out, or to standard output
(Open, Read, Close). A file above --max-bytes is refused. --timeout bounds
the whole transfer.

Examples:
  opcuactl file get -e opc.tcp://plc:4840 reports/day.csv --out day.csv
  opcuactl file get -e opc.tcp://plc:4840 "ns=2;s=Config" | jq .`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if err := root.parse(); err != nil {
				return err
			}
			if maxBytes <= 0 {
				return exitCodef(exitUsage, "invalid --max-bytes %d", maxBytes)
			}
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				n, err := root.find(ctx, c, args[0])
				if err != nil {
					return err
				}
				if n.entry.Dir {
					return exitCodef(exitInvalidInput, "%s is a directory", args[0])
				}
				data, err := filetransfer.NewObject(c, n.entry.NodeID).ReadAll(ctx, maxBytes)
				if err != nil {
					return changeFailed("reading "+args[0], err, fileHints)
				}
				if out == "" {
					_, err = os.Stdout.Write(data)
					return err
				}
				if err := os.WriteFile(out, data, 0o600); err != nil {
					return exitCode(exitUsage, err)
				}
				if !quiet {
					format.Infof("%d bytes written to %s", len(data), out)
				}
				return nil
			})
		},
	}
	root.register(cmd)
	cmd.Flags().StringVarP(&out, "out", "o", "", "Write the content to this file (default: standard output)")
	cmd.Flags().IntVar(&maxBytes, "max-bytes", 64<<20, "Refuse a larger file")
	return cmd
}

func newFilePutCmd() *cobra.Command {
	var (
		root fileRoot
		yes  bool
	)
	cmd := &cobra.Command{
		Use:   "put [file|-] <path|node>",
		Short: "Write a file",
		Long: `Replace the content of a file of the server with a local file, or standard
input with -. A path that does not exist is created in its directory
(CreateFile). --timeout bounds the whole transfer.

Examples:
  opcuactl file put -e opc.tcp://plc:4840 recipe.json recipes/recipe.json --yes
  cat config.bin | opcuactl file put -e opc.tcp://plc:4840 - "ns=2;s=Config" --yes`,
		Args: cobra.ExactArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			if err := root.parse(); err != nil {
				return err
			}
			var data []byte
			var err error
			if args[0] == "-" {
				data, err = io.ReadAll(os.Stdin)
			} else {
				data, err = os.ReadFile(args[0])
			}
			if err != nil {
				return exitCode(exitUsage, err)
			}
			if ok, err := confirmChange(yes, fmt.Sprintf("Write %d bytes to %s of %s?", len(data), args[1], connCfg.Endpoint)); !ok {
				return err
			}
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				res := change("write-file", args[1])
				n, err := root.find(ctx, c, args[1])
				var missing *exitError
				var file *filetransfer.Object
				switch {
				case err == nil && n.entry.Dir:
					return exitCodef(exitInvalidInput, "%s is a directory", args[1])
				case err == nil:
					file = filetransfer.NewObject(c, n.entry.NodeID)
				case errors.As(err, &missing) && missing.code == exitInvalidInput:
					dir, name, err := root.findParent(ctx, c, args[1])
					if err != nil {
						return err
					}
					if file, _, err = dir.CreateFile(ctx, name, false); err != nil {
						return changeFailed("CreateFile "+args[1], err, fileHints)
					}
					res.NodeID = file.NodeID().String()
				default:
					return err
				}
				if err := file.WriteAll(ctx, data); err != nil {
					return changeFailed("writing "+args[1], err, fileHints)
				}
				return writeChanges([]model.Change{res})
			})
		},
	}
	root.register(cmd)
	yesFlag(cmd, &yes)
	return cmd
}

func newFileMkdirCmd() *cobra.Command {
	var (
		root fileRoot
		yes  bool
	)
	cmd := &cobra.Command{
		Use:   "mkdir <path>",
		Short: "Create a directory",
		Long: `Create a directory (CreateDirectory, OPC 10000-20 §4.3.3).

Examples:
  opcuactl file mkdir -e opc.tcp://plc:4840 recipes/2026 --yes`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if err := root.parse(); err != nil {
				return err
			}
			if ok, err := confirmChange(yes, fmt.Sprintf("Create the directory %s on %s?", args[0], connCfg.Endpoint)); !ok {
				return err
			}
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				dir, name, err := root.findParent(ctx, c, args[0])
				if err != nil {
					return err
				}
				n, err := dir.CreateDirectory(ctx, name)
				if err != nil {
					return changeFailed("CreateDirectory "+args[0], err, fileHints)
				}
				res := change("create-directory", args[0])
				res.NodeID = n.String()
				return writeChanges([]model.Change{res})
			})
		},
	}
	root.register(cmd)
	yesFlag(cmd, &yes)
	return cmd
}

func newFileRmCmd() *cobra.Command {
	var (
		root           fileRoot
		recursive, yes bool
	)
	cmd := &cobra.Command{
		Use:   "rm <path>...",
		Short: "Delete files and directories",
		Long: `Delete files, and with --recursive directories with everything below them
(Delete, OPC 10000-20 §4.3.5).

Examples:
  opcuactl file rm -e opc.tcp://plc:4840 recipes/old.json --yes
  opcuactl file rm -e opc.tcp://plc:4840 recipes/2025 --recursive --yes`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if err := root.parse(); err != nil {
				return err
			}
			if ok, err := confirmChange(yes, fmt.Sprintf("Delete %s from %s?", strings.Join(args, ", "), connCfg.Endpoint)); !ok {
				return err
			}
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				var nodes []*fileNode
				for _, p := range args {
					n, err := root.find(ctx, c, p)
					if err != nil {
						return err
					}
					switch {
					case n.parent == nil:
						return exitCodef(exitUsage, "%s: give a path below --root", p)
					case n.entry.Dir && !recursive:
						return exitCodef(exitUsage, "%s is a directory: --recursive deletes it with everything below it", p)
					}
					nodes = append(nodes, n)
				}
				var done []model.Change
				for i, n := range nodes {
					if err := n.parent.Delete(ctx, n.entry.NodeID); err != nil {
						failed := changeFailed("deleting "+args[i], err, fileHints)
						if len(done) == 0 {
							return failed
						}
						_ = printChanges(done)
						return exitCode(exitPartial, err)
					}
					done = append(done, change("delete", args[i]))
				}
				return writeChanges(done)
			})
		},
	}
	root.register(cmd)
	cmd.Flags().BoolVarP(&recursive, "recursive", "r", false, "Delete directories with everything below them")
	yesFlag(cmd, &yes)
	return cmd
}

func newFileMvCmd() *cobra.Command {
	var (
		root    fileRoot
		cp, yes bool
	)
	cmd := &cobra.Command{
		Use:   "mv <path> <new-path>",
		Short: "Move, rename or copy a file or directory",
		Long: `Move or rename a file or directory, or with --copy copy it (MoveOrCopy, OPC
10000-20 §4.3.6). A new path that is a directory keeps the name.

Examples:
  opcuactl file mv -e opc.tcp://plc:4840 recipes/a.json recipes/b.json --yes
  opcuactl file mv -e opc.tcp://plc:4840 recipes/a.json archive --copy --yes`,
		Args: cobra.ExactArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			if err := root.parse(); err != nil {
				return err
			}
			verb, action := "Move", "move"
			if cp {
				verb, action = "Copy", "copy"
			}
			if ok, err := confirmChange(yes, fmt.Sprintf("%s %s to %s on %s?", verb, args[0], args[1], connCfg.Endpoint)); !ok {
				return err
			}
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				from, err := root.find(ctx, c, args[0])
				if err != nil {
					return err
				}
				if from.parent == nil {
					return exitCodef(exitUsage, "%s: give a path below --root", args[0])
				}
				name := ""
				var target *ua.NodeID
				if to, err := root.find(ctx, c, args[1]); err == nil && to.entry.Dir {
					target = to.entry.NodeID
				} else {
					dir, n, err := root.findParent(ctx, c, args[1])
					if err != nil {
						return err
					}
					target, name = dir.NodeID(), n
				}
				n, err := from.parent.MoveOrCopy(ctx, from.entry.NodeID, target, cp, name)
				if err != nil {
					return changeFailed("MoveOrCopy", err, fileHints)
				}
				res := change(action, args[0]+" to "+args[1])
				res.NodeID = n.String()
				return writeChanges([]model.Change{res})
			})
		},
	}
	root.register(cmd)
	cmd.Flags().BoolVar(&cp, "copy", false, "Copy instead of moving")
	yesFlag(cmd, &yes)
	return cmd
}
