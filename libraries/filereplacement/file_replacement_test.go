package filereplacement_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/filereplacement"
)

func TestAFileHoldsTheContentThatReplacedIt(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "file")
	for _, content := range []string{"a longer first content", "second"} {
		if err := filereplacement.Replace(path, []byte(content)); err != nil {
			t.Fatal(err)
		}
		if held, err := fs.ReadFile(os.DirFS(directory), "file"); err != nil ||
			string(held) != content {
			t.Errorf("held = %q, %v, want %q", held, err, content)
		}
	}
	if entries, err := os.ReadDir(directory); err != nil || len(entries) != 1 {
		t.Errorf("entries = %v, %v, want only the file", entries, err)
	}
}

func TestAReplacementThatCannotBeWrittenIsAnErrorAndLeavesNoFile(t *testing.T) {
	directory := t.TempDir()
	occupied := filepath.Join(directory, "occupied")
	if err := os.MkdirAll(filepath.Join(occupied, "child"), 0o700); err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{occupied, filepath.Join(directory, "missing", "file")} {
		if err := filereplacement.Replace(path, nil); err == nil {
			t.Errorf("%s was replaced", path)
		}
	}
	if entries, err := os.ReadDir(directory); err != nil || len(entries) != 1 {
		t.Errorf("entries = %v, %v, want only the occupied one", entries, err)
	}
}
