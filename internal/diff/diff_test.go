package diff_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/tym83/agent-proof/internal/diff"
	"github.com/tym83/agent-proof/internal/diff/gittest"
)

func TestChanges(t *testing.T) {
	t.Parallel()
	r := gittest.New(t)
	base := r.CommitFiles("base", map[string]string{
		"a.go":         "package a\n\nfunc A() {}\n",
		"old name.txt": "one\ntwo\nthree\nfour\nfive\n",
		"gone.txt":     "x\n",
		"img.bin":      "\x00\x01\x02",
	})
	head := r.CommitFiles("head", map[string]string{
		"a.go":         "package a\n\nfunc A() { B() }\n\nfunc B() {}\n",
		"old name.txt": "",
		"new name.txt": "one\ntwo\nthree\nfour\nfive\n",
		"gone.txt":     "",
		"img.bin":      "\x00\x01\x03",
		"ü.go":         "package a\n",
	})
	repo, err := diff.Open(t.Context(), r.Dir)
	if err != nil {
		t.Fatal(err)
	}
	changes, err := repo.Changes(t.Context(), base, head)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]diff.Change{}
	for _, c := range changes {
		got[c.Path] = c
	}
	a := got["a.go"]
	if a.Status != diff.Modified {
		t.Errorf("a.go status %s", a.Status)
	}
	wantAdded := []diff.Line{{Number: 3, Text: "func A() { B() }"}, {Number: 4, Text: ""}, {Number: 5, Text: "func B() {}"}}
	if d := cmp.Diff(wantAdded, a.Added); d != "" {
		t.Errorf("a.go added (-want +got):\n%s", d)
	}
	if d := cmp.Diff([]diff.Line{{Number: 3, Text: "func A() {}"}}, a.Removed); d != "" {
		t.Errorf("a.go removed (-want +got):\n%s", d)
	}
	if c := got["new name.txt"]; c.Status != diff.Renamed || c.OldPath != "old name.txt" {
		t.Errorf("rename: %+v", c)
	}
	if c := got["gone.txt"]; c.Status != diff.Deleted || len(c.Removed) != 1 {
		t.Errorf("delete: %+v", c)
	}
	if c := got["img.bin"]; !c.Binary {
		t.Errorf("binary: %+v", c)
	}
	if c := got["ü.go"]; c.Status != diff.Added {
		t.Errorf("non-ASCII path not found as added: %v", changes)
	}
}

func TestTreeAndSnapshot(t *testing.T) {
	t.Parallel()
	r := gittest.New(t)
	r.CommitFiles("base", map[string]string{"a.txt": "one\n", "dir/b.txt": "two\n"})
	if err := os.WriteFile(filepath.Join(r.Dir, "a.txt"), []byte("changed\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(r.Dir, "untracked.txt"), []byte("new\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	repo, err := diff.Open(t.Context(), r.Dir)
	if err != nil {
		t.Fatal(err)
	}
	snap, err := repo.Snapshot(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	tree, err := repo.Tree(t.Context(), snap)
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()
	for path, want := range map[string]string{"a.txt": "changed\n", "untracked.txt": "new\n", "dir/b.txt": "two\n"} {
		data, ok, err := tree.Read(path)
		if err != nil || !ok || string(data) != want {
			t.Errorf("Read(%s) = %q, %v, %v; want %q", path, data, ok, err, want)
		}
	}
	if _, ok, err := tree.Read("missing file.txt"); ok || err != nil {
		t.Errorf("Read of a missing path: ok=%v err=%v", ok, err)
	}
	if status := r.Git("status", "--porcelain"); status != "M a.txt\n?? untracked.txt" && status != " M a.txt\n?? untracked.txt" {
		t.Errorf("snapshot changed the index or worktree: %q", status)
	}
}

func TestSnapshotExcludes(t *testing.T) {
	t.Parallel()
	r := gittest.New(t)
	r.CommitFiles("base", map[string]string{"a.txt": "one\n"})
	for _, p := range []string{".agent-proof/report.md", ".agent-proof/bin/agent-proof", ".agent-proof/flaky.yaml"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(r.Dir, p)), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(r.Dir, p), []byte("x\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	repo, err := diff.Open(t.Context(), r.Dir)
	if err != nil {
		t.Fatal(err)
	}
	snap, err := repo.Snapshot(t.Context(), ".agent-proof/report.md", ".agent-proof/bin")
	if err != nil {
		t.Fatal(err)
	}
	tree, err := repo.Tree(t.Context(), snap)
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()
	for path, want := range map[string]bool{".agent-proof/report.md": false, ".agent-proof/bin/agent-proof": false, ".agent-proof/flaky.yaml": true} {
		if _, ok, err := tree.Read(path); err != nil || ok != want {
			t.Errorf("Read(%s): ok=%v err=%v, want ok=%v", path, ok, err, want)
		}
	}
}
