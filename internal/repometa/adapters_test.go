package repometa

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// adapterWriteCall is a write an adapter used to perform itself, before plans.
// os.RemoveAll is listed before os.Remove so the longer name wins.
var adapterWriteCall = regexp.MustCompile(`\b(?:os\.(?:WriteFile|CreateTemp|Create|OpenFile|RemoveAll|Remove|Rename|MkdirAll|Mkdir|Symlink|Link|Truncate|Chmod|Chtimes)|fsys\.(?:Commit|Apply|CreateExclusive|Stage|Lock))\(`)

func TestAdaptersDoNotWrite(t *testing.T) {
	dir := filepath.Join(root, "internal", "adapters")
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if entry.Name() == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			return nil
		}
		return adapterWrites(t, path)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func adapterWrites(t *testing.T, path string) error {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return err
	}
	rel = filepath.ToSlash(rel)
	for lineNo, line := range strings.Split(string(data), "\n") {
		code, _, _ := strings.Cut(line, "//")
		match := adapterWriteCall.FindString(code)
		if match == "" {
			continue
		}
		t.Errorf("%s:%d: %s: adapters return plan.Write and plan.Remove steps. fsys.Commit writes them. Do not write files from an adapter.", rel, lineNo+1, match)
	}
	return nil
}

// adapterConfigRootDuplication matches local XDG_CONFIG_HOME / ~/.config root lookups
// that belong in adapters.ConfigRoot().
var adapterConfigRootDuplication = regexp.MustCompile(`\bfunc\s+configRoot\s*\(|pycompat\.Path\([^)]*,\s*"\.config"`)

func TestAdaptersShareConfigRoot(t *testing.T) {
	dir := filepath.Join(root, "internal", "adapters")
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if entry.Name() == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		// adapter.go defines adapters.ConfigRoot; herdrapp uses os.LookupEnv("XDG_CONFIG_HOME")
		// to preserve empty-variable parity with the Python implementation.
		if rel == "internal/adapters/adapter.go" || rel == "internal/adapters/herdrapp/herdrapp.go" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for lineNo, line := range strings.Split(string(data), "\n") {
			code, _, _ := strings.Cut(line, "//")
			if match := adapterConfigRootDuplication.FindString(code); match != "" {
				t.Errorf("%s:%d: %s: use adapters.ConfigRoot() instead of duplicating XDG_CONFIG_HOME / ~/.config resolution.", rel, lineNo+1, match)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
