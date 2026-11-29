package tui

import (
	"os"
	"path/filepath"
	"testing"
)

func TestArtifactStaysInsideWorkspace(t *testing.T) {
	workspace, outside := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "draft.md"), []byte("outside"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(workspace, "linked")); err != nil {
		t.Fatal(err)
	}
	if _, err := readArtifact(workspace, "linked/draft.md"); err == nil {
		t.Fatal("opened a document outside the workspace")
	}
}
