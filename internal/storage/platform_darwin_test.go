package storage

import (
	"errors"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestReplacePreservesExtendedACL(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "progress")
	identity := fixture(t, path, "old")
	setACL := exec.Command("/bin/chmod", "+a", "everyone deny execute", path)
	if output, err := setACL.CombinedOutput(); err != nil {
		t.Fatalf("add fixture ACL: %v (%s)", err, output)
	}
	t.Cleanup(func() {
		if err := exec.Command("/bin/chmod", "-N", path).Run(); err != nil {
			t.Error(err)
		}
	})
	snapshot := observe(t, path)
	if _, err := snapshot.Replace([]byte("new"), 0o700, ""); !errors.Is(err, ErrMetadata) {
		t.Fatalf("expected refusal on extended ACL: %v", err)
	}
	assertFile(t, path, "old", identity)
	assertTempCount(t, dir, 0)
}
