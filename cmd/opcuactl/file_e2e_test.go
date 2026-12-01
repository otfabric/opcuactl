// SPDX-License-Identifier: MIT

package opcuactl

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/otfabric/go-opcua/id"
	"github.com/otfabric/go-opcua/server"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/opcuactl/internal/model"
)

// startFileServer starts a server with a writable file system, a read-only
// one and a file, and returns the --root of the first two and the node of the
// file.
func startFileServer(t *testing.T) (s *testServer, root, readOnly, file string) {
	t.Helper()
	s = startServer(t)
	md, ro := server.NewMemoryDirectory(), server.NewMemoryDirectory()
	for dir, name := range map[*server.MemoryDirectory]string{md: "README", ro: "fixed"} {
		if err := dir.WriteFile(name, []byte("read me")); err != nil {
			t.Fatal(err)
		}
	}
	objects := ua.NewNumericNodeID(0, id.ObjectsFolder)
	add := func(name string, cfg server.FileDirectoryConfig) string {
		n := ua.NewStringNodeID(s.ns.ID(), name)
		if _, err := s.srv.AddFileDirectory(objects, n, &ua.QualifiedName{NamespaceIndex: s.ns.ID(), Name: name}, cfg); err != nil {
			t.Fatal(err)
		}
		return n.String()
	}
	root = add("fs", server.FileDirectoryConfig{Backend: md, File: server.FileConfig{Writable: true}})
	readOnly = add("ro", server.FileDirectoryConfig{Backend: ro})
	n := ua.NewStringNodeID(s.ns.ID(), "config")
	if _, err := s.srv.AddFile(objects, n, &ua.QualifiedName{NamespaceIndex: s.ns.ID(), Name: "config"},
		server.FileConfig{Backend: server.NewMemoryFile([]byte("{}")), Writable: true, MimeType: "application/json"}); err != nil {
		t.Fatal(err)
	}
	return s, root, readOnly, n.String()
}

func TestE2E_File(t *testing.T) {
	s, root, readOnly, file := startFileServer(t)
	run := func(args ...string) string {
		t.Helper()
		return mustRun(t, append(append([]string{"file"}, args...), "-e", s.url, "--root", root)...)
	}
	fail := func(code int, want string, args ...string) {
		t.Helper()
		refused(t, code, append(append([]string{"file"}, args...), "-e", s.url, "--root", root), want)
	}
	list := func(args ...string) (files []model.File) {
		t.Helper()
		if err := json.Unmarshal([]byte(run(append([]string{"ls", "--format", "json"}, args...)...)), &files); err != nil {
			t.Fatal(err)
		}
		return files
	}
	dir := t.TempDir()
	local := filepath.Join(dir, "local")
	if err := os.WriteFile(local, []byte("recipe"), 0o600); err != nil {
		t.Fatal(err)
	}

	if files := list(); len(files) != 1 || files[0].Path != "README" || files[0].Size == nil || *files[0].Size != 7 || files[0].Directory {
		t.Errorf("ls = %+v", files)
	}
	wantContains(t, run("ls"), "KIND", "README", "rw")
	wantContains(t, run("info", "README"), "README", "7")
	wantContains(t, run("info", "/"), "dir")
	wantContains(t, run("info", file, "--format", "json"), `"mimeType":"application/json"`)
	if out := run("get", "/README"); out != "read me" {
		t.Errorf("get = %q", out)
	}
	if out := run("get", file); out != "{}" {
		t.Errorf("get %s = %q", file, out)
	}
	copied := filepath.Join(dir, "copied")
	run("get", "README", "--out", copied)
	if b, _ := os.ReadFile(copied); string(b) != "read me" {
		t.Errorf("--out = %q", b)
	}

	wantContains(t, run("mkdir", "recipes", "--yes"), "create-directory", "Good")
	wantContains(t, run("mkdir", "recipes/old", "--yes", "-q"), "ns=")
	wantContains(t, run("put", local, "recipes/a.json", "--yes"), "write-file", "recipes/a.json")
	run("put", local, "README", "--yes")
	run("put", local, file, "--yes")
	if out := run("get", "recipes/a.json") + run("get", "README") + run("get", file); out != "reciperecipe"+"recipe" {
		t.Errorf("after put: %q", out)
	}
	if files := list("--recursive"); len(files) != 4 {
		t.Errorf("ls --recursive = %+v", files)
	}
	if out := run("ls", "recipes", "-q"); out != "recipes/old\nrecipes/a.json\n" && out != "recipes/a.json\nrecipes/old\n" {
		t.Errorf("ls -q = %q", out)
	}

	run("mv", "recipes/a.json", "recipes/b.json", "--yes")
	run("mv", "recipes/b.json", "recipes/old", "--copy", "--yes")
	if out := run("get", "recipes/b.json") + run("get", "recipes/old/b.json"); out != "reciperecipe" {
		t.Errorf("after mv: %q", out)
	}

	fail(exitUsage, "--recursive", "rm", "recipes", "--yes")
	wantContains(t, run("rm", "recipes/b.json", "README", "--yes"), "delete")
	run("rm", "recipes", "--recursive", "--yes")
	if files := list(); len(files) != 0 {
		t.Errorf("after rm: %+v", files)
	}

	run("put", local, "x", "--yes")
	for _, c := range []struct {
		code int
		want string
		args []string
	}{
		{exitSafety, "--yes", []string{"put", local, "y"}},
		{exitSafety, "--yes", []string{"rm", "x"}},
		{exitSafety, "--yes", []string{"mkdir", "y"}},
		{exitSafety, "--yes", []string{"mv", "x", "y"}},
		{exitUsage, "below --root", []string{"rm", "/", "--yes"}},
		{exitUsage, "below --root", []string{"mv", file, "y", "--yes"}},
		{exitUsage, "a path with a name", []string{"mkdir", "/", "--yes"}},
		{exitUsage, "invalid --max-bytes", []string{"get", "x", "--max-bytes", "0"}},
		{exitInvalidInput, "no file or directory /y", []string{"get", "y"}},
		{exitInvalidInput, "no file or directory /y", []string{"put", local, "y/z", "--yes"}},
		{exitInvalidInput, "no file or directory /y", []string{"ls", "y"}},
		{exitInvalidInput, "no file or directory /y", []string{"info", "y"}},
		{exitInvalidInput, "no file or directory /y", []string{"rm", "y", "--yes"}},
		{exitInvalidInput, "no file or directory /y", []string{"mv", "y", "z", "--yes"}},
		{exitInvalidInput, "no file or directory /y", []string{"mv", "x", "y/z", "--yes"}},
		{exitInvalidInput, "no file or directory /y", []string{"mkdir", "y/z", "--yes"}},
		{exitInvalidInput, "is a file", []string{"get", "x/y"}},
		{exitInvalidInput, "is a file", []string{"mkdir", "x/y", "--yes"}},
		{exitInvalidInput, "is a directory", []string{"get", "/"}},
		{exitInvalidInput, "is a directory", []string{"put", local, "/", "--yes"}},
		{exitInvalidInput, "no such file", []string{"put", filepath.Join(dir, "missing"), "x", "--yes"}},
		{exitInvalidInput, "no such file", []string{"get", "x", "--out", filepath.Join(dir, "no", "x")}},
		{exitProtocol, "reading x", []string{"get", "x", "--max-bytes", "2"}},
		{exitProtocol, "CreateDirectory", []string{"mkdir", "x", "--yes"}},
		{exitProtocol, "MoveOrCopy", []string{"mv", "x", "x", "--copy", "--yes"}},
		{exitProtocol, "reading the directory", []string{"ls", "ns=9;i=1"}},
		{exitProtocol, "ns=9;i=1", []string{"info", "ns=9;i=1"}},
		{exitProtocol, "ns=9;i=1", []string{"get", "ns=9;i=1"}},
		{exitProtocol, "ns=9;i=1", []string{"put", local, "ns=9;i=1", "--yes"}},
	} {
		fail(c.code, c.want, c.args...)
	}
	for _, c := range [][]string{{"ls"}, {"info", "x"}, {"get", "x"}, {"put", local, "x", "--yes"}, {"mkdir", "x", "--yes"}, {"rm", "x", "--yes"}, {"mv", "x", "y", "--yes"}} {
		refused(t, exitUsage, append(append([]string{"file"}, c...), "-e", s.url, "--root", "?"), "invalid --root")
	}
	// A file that clients may not write.
	refused(t, exitProtocol, []string{"file", "put", local, "fixed", "--yes", "-e", s.url, "--root", readOnly}, "read-only")
	wantContains(t, mustRun(t, "file", "ls", "-e", s.url, "--root", readOnly), "fixed", " r ")
}
