package cli

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/douglasjarquin/sf2-themes/v2/internal/catalog"
	"github.com/douglasjarquin/sf2-themes/v2/internal/pycompat"
	"github.com/douglasjarquin/sf2-themes/v2/internal/store"
)

// assetSource is where one run renders its catalog assets: the durable store under XDG_DATA_HOME for a normal
// installed run, or inside the checkout for one linked with --link-from. LinkFrom is the checkout path recorded in
// the manifest, or "" for the embedded catalog.
type assetSource struct {
	LinkFrom string
}

// Catalog loads the source's themes: the checkout's catalog for a linked run, the embedded one otherwise.
func (s assetSource) Catalog() ([]catalog.Theme, error) {
	if s.LinkFrom == "" {
		return catalog.Load()
	}
	checkoutThemes := pycompat.Path(s.LinkFrom, "themes")
	if info, err := os.Stat(checkoutThemes); err != nil || !info.IsDir() {
		return nil, fmt.Errorf("checkout %s has no themes catalog to render from; restore the checkout or pass "+
			"--link-from with the right path", s.LinkFrom)
	}
	return catalog.LoadFS(os.DirFS(checkoutThemes))
}

// AssetRoot is the directory this run's rendered assets are written to: inside the checkout for a linked run, so no
// installed duplicate exists, or the durable data store otherwise.
func (s assetSource) AssetRoot(app string) (string, error) {
	if s.LinkFrom != "" {
		return pycompat.Path(s.LinkFrom, ".sf2", app), nil
	}
	return store.DataPath(app)
}

// resolveSource decides where a run renders its assets. --link-from selects the checkout explicitly and is the only
// way linking begins; running sf2 inside a checkout never enables it. Once a target is linked the dependency is
// sticky, recorded in the manifest: later runs keep rendering from it, and a missing checkout is an actionable
// error, never a silent fallback to the embedded catalog.
func resolveSource(req Request, app, target string, recorded store.Manifest) (assetSource, error) {
	if req.LinkFrom != nil {
		checkout, err := checkCheckout(*req.LinkFrom)
		if err != nil {
			return assetSource{}, err
		}
		return assetSource{LinkFrom: checkout}, nil
	}
	entry := recorded.Find(app, target)
	if entry == nil || entry.LinkFrom == "" {
		return assetSource{}, nil
	}
	if _, err := checkCheckout(entry.LinkFrom); err != nil {
		return assetSource{}, fmt.Errorf("%s is linked from checkout %s, which is missing or unreadable. Restore the "+
			"checkout, pass --link-from with its new location, or run `sf2 remove %s` to remove the integration",
			app, entry.LinkFrom, app)
	}
	return assetSource{LinkFrom: entry.LinkFrom}, nil
}

// checkCheckout validates an explicit or recorded checkout and returns its canonical absolute path: it must be
// an existing directory with a themes catalog. The canonical path is what the manifest records, so a relative or
// symlinked spelling stays pinned to the same checkout from every later working directory.
func checkCheckout(path string) (string, error) {
	expanded, err := pycompat.ExpandUser(path)
	if err != nil {
		return "", err
	}
	absolute, err := filepath.Abs(expanded)
	if err != nil {
		return "", err
	}
	canonical, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return "", fmt.Errorf("--link-from checkout %s: %w", expanded, unwrapNotExist(err, expanded))
	}
	info, err := os.Stat(canonical)
	if err != nil {
		return "", fmt.Errorf("--link-from checkout %s: %w", canonical, unwrapNotExist(err, canonical))
	}
	if !info.IsDir() {
		return "", fmt.Errorf("--link-from checkout %s is not a directory", canonical)
	}
	if themes, err := os.Stat(pycompat.Path(canonical, "themes")); err != nil || !themes.IsDir() {
		return "", fmt.Errorf("--link-from checkout %s has no themes catalog to render from", canonical)
	}
	return canonical, nil
}

func unwrapNotExist(err error, path string) error {
	if os.IsNotExist(err) {
		return fs.ErrNotExist
	}
	return err
}
