package aether

import (
	"path/filepath"
	"testing"
)

func TestProfileDataDirIsStableAndIsolated(t *testing.T) {
	binDir := filepath.Join(t.TempDir(), "bin")
	first := profileDataDir(binDir, "profile-one")
	if got := profileDataDir(binDir, "profile-one"); got != first {
		t.Fatalf("profile data dir is not stable: %q != %q", got, first)
	}
	second := profileDataDir(binDir, "profile-two")
	if first == second {
		t.Fatal("different profiles share a data directory")
	}
	if rel, err := filepath.Rel(filepath.Join(binDir, "aether-data"), first); err != nil || rel == ".." || filepath.IsAbs(rel) {
		t.Fatalf("profile data dir escaped its root: %q (rel %q, err %v)", first, rel, err)
	}
}
