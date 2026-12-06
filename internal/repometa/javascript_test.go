package repometa

import (
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// legacyJavaScript lists the hand-written JavaScript files that already exist.
// A new script, test, or tool is TypeScript. Do not add a path to silence this test.
var legacyJavaScript = []string{
	"web/astro.config.mjs",
	"web/src/data/site-theme-data.mjs",
	"web/src/data/theme-data.mjs",
	"web/src/lib/seo.mjs",
	"web/src/lib/site-path.mjs",
	"web/src/scripts/site-theme.mjs",
	"web/test/theme-data.test.mjs",
	"web/tests/unit/package-contract.test.mjs",
	"web/tests/unit/seo.test.mjs",
}

func TestJavaScriptStaysTypeScript(t *testing.T) {
	found := javascriptFiles(t)
	allowed := slices.Clone(legacyJavaScript)
	slices.Sort(allowed)
	if slices.Equal(found, allowed) {
		return
	}
	allowedSet := map[string]bool{}
	for _, path := range allowed {
		allowedSet[path] = true
	}
	foundSet := map[string]bool{}
	for _, path := range found {
		foundSet[path] = true
	}
	for _, path := range found {
		if !allowedSet[path] {
			t.Errorf("%s: hand-written JavaScript. Write the new script, test, or tool in TypeScript. Do not add a .js, .mjs, or .cjs file, and do not add this path to legacyJavaScript to silence the failure.", path)
		}
	}
	for _, path := range allowed {
		if !foundSet[path] {
			t.Errorf("%s: legacy JavaScript file is gone. Remove it from legacyJavaScript in javascript_test.go when the deletion is intentional.", path)
		}
	}
}

func javascriptFiles(t *testing.T) []string {
	t.Helper()
	var found []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			switch entry.Name() {
			case ".git", "node_modules", "dist", ".astro":
				return filepath.SkipDir
			}
			return nil
		}
		switch strings.ToLower(filepath.Ext(entry.Name())) {
		case ".js", ".mjs", ".cjs":
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			found = append(found, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(found)
	return found
}
