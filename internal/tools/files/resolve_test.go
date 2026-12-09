package files

import (
	"os"
	"path/filepath"
	"testing"
)

// TestResolveRejectsPathThroughSymlinkedParent guards the sandbox escape where
// a symlinked parent was left unresolved because the leaf file did not exist
// yet: Resolve accepted root/link/new.txt even though link pointed outside root.
func TestResolveRejectsPathThroughSymlinkedParent(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "root")
	outside := filepath.Join(base, "outside")
	for _, dir := range []string{root, outside} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatalf("mkdir %s: %v", dir, err)
		}
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlinks unsupported: %v", err)
	}

	got, err := Resolve(filepath.Join(link, "new.txt"), []string{root})
	if err == nil {
		t.Errorf("Resolve = %q, want error: path escapes root through symlink", got)
	}
}
