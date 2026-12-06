package fsys

import (
	"path/filepath"
	"testing"
)

func TestResolveRefreshesAListingWhenAnEntryAppears(t *testing.T) {
	dir := t.TempDir()
	writeText(t, filepath.Join(dir, "one.toml"), "one\n", 0o644)
	listed := map[string][]string{}
	if _, err := resolve(filepath.Join(dir, "one.toml"), listed); err != nil {
		t.Fatal(err)
	}
	writeText(t, filepath.Join(dir, "two.toml"), "two\n", 0o644)
	if _, err := resolve(filepath.Join(dir, "two.toml"), listed); err != nil {
		t.Fatalf("resolve two.toml: %v. A directory listing cached for an earlier path is not authoritative. Re-read the directory when the name is missing. A concurrent apply can create the file after the first listing.", err)
	}
}
