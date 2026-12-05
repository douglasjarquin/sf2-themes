package cli

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/douglasjarquin/sf2-themes/v2/internal/store"
)

// Lifecycle tests for the durable asset store, checkout-backed linking, and `sf2 remove` (#77), driving the real
// adapters through the CLI in temporary XDG directories. Expected values come from the files on disk.

func dataSandbox(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", root+"/home")
	t.Setenv("XDG_CONFIG_HOME", root+"/config")
	t.Setenv("XDG_STATE_HOME", root+"/state")
	t.Setenv("XDG_DATA_HOME", root+"/data")
	t.Setenv("WEZTERM_CONFIG_DIR", "")
	t.Setenv("WEZTERM_CONFIG_FILE", "")
	return root
}

func isLink(t *testing.T, path, target string) {
	t.Helper()
	got, err := os.Readlink(path)
	if err != nil {
		t.Fatalf("%s is not a symlink: %v", path, err)
	}
	if got != target {
		t.Errorf("%s -> %s, want %s", path, got, target)
	}
}

// Installed-mode assets render once into the durable store and the app location links to them, so a theme works
// without any checkout or cache, and re-applying or switching themes writes nothing unnecessary.
func TestInstalledAssetsAreDurableSharedAndReused(t *testing.T) {
	root := dataSandbox(t)
	mustRun(t, 0, "apply", "nvim", "--theme", "ryu", "--config-dir", root+"/a")
	storeFile := root + "/data/sf2/nvim/sf2-ryu.lua"
	if read(t, storeFile) == "" {
		t.Fatal("the durable store holds no rendered asset")
	}
	isLink(t, root+"/a/colors/sf2-ryu.lua", storeFile)
	// The asset is application-ready through the link after any source checkout or cache is gone: the binary's
	// catalog is embedded and the bytes live in the store.
	if got := read(t, root+"/a/colors/sf2-ryu.lua"); got != read(t, storeFile) {
		t.Error("the link does not resolve to the store asset")
	}
	// Re-applying is a no-op: no writes, no backups.
	before := snapshot(t, root)
	out := mustRun(t, 0, "apply", "nvim", "--theme", "ryu", "--config-dir", root+"/a")
	if !strings.Contains(out, "changes: no changes") {
		t.Errorf("re-apply was not a no-op:\n%s", out)
	}
	if after := snapshot(t, root); after != before {
		t.Errorf("re-apply wrote:\n%s", lineDiff(before, after))
	}
	// Switching themes reuses every unchanged catalog asset: only the pointer is written.
	out = mustRun(t, 0, "apply", "nvim", "--theme", "ken", "--config-dir", root+"/a")
	if strings.Contains(out, "created") {
		t.Errorf("switching themes regenerated catalog assets:\n%s", out)
	}
	// A second target of the same app shares the one store asset rather than duplicating it.
	mustRun(t, 0, "apply", "nvim", "--theme", "guile", "--config-dir", root+"/b")
	isLink(t, root+"/b/colors/sf2-ryu.lua", storeFile)
	if count := len(func() []string {
		matches, _ := filepath.Glob(root + "/data/sf2/nvim/sf2-ryu.lua*")
		return matches
	}()); count != 1 {
		t.Errorf("store holds %d copies of sf2-ryu.lua", count)
	}
}

// Two targets of one app keep independent selections across apply, current, and remove.
func TestTwoTargetsKeepIndependentSelectionsThroughRemove(t *testing.T) {
	root := dataSandbox(t)
	mustRun(t, 0, "apply", "nvim", "--theme", "ryu", "--config-dir", root+"/a")
	mustRun(t, 0, "apply", "nvim", "--theme", "ken", "--config-dir", root+"/b")
	if got := mustRun(t, 0, "current", "nvim", "--config-dir", root+"/a"); got != "sf2-ryu" {
		t.Errorf("current a: %s", got)
	}
	if got := mustRun(t, 0, "current", "nvim", "--config-dir", root+"/b"); got != "sf2-ken" {
		t.Errorf("current b: %s", got)
	}
	// Removing target a leaves b's links and the shared store assets in place.
	mustRun(t, 0, "remove", "nvim", "--config-dir", root+"/a")
	if _, err := os.Stat(root + "/a/colors/sf2-ryu.lua"); !os.IsNotExist(err) {
		t.Error("target a's link survived its removal")
	}
	isLink(t, root+"/b/colors/sf2-ryu.lua", root+"/data/sf2/nvim/sf2-ryu.lua")
	if got := mustRun(t, 0, "current", "nvim", "--config-dir", root+"/b"); got != "sf2-ken" {
		t.Errorf("target b broke when a was removed: %s", got)
	}
	if read(t, root+"/data/sf2/nvim/sf2-ryu.lua") == "" {
		t.Error("shared store asset was removed while target b still references it")
	}
	// Removing the last target takes the shared store assets with it.
	mustRun(t, 0, "remove", "nvim", "--config-dir", root+"/b")
	if _, err := os.Stat(root + "/data/sf2/nvim/sf2-ryu.lua"); !os.IsNotExist(err) {
		t.Error("store asset survived the last target's removal")
	}
}

// A user-owned regular file at an asset path is never replaced, however it is named.
func TestApplyRefusesAUserFileAtAnAssetPath(t *testing.T) {
	root := dataSandbox(t)
	put(t, root+"/c/colors/sf2-vega.lua", "-- user's own file that happens to start with sf2-\n")
	_, stderr, status := run("apply", "nvim", "--theme", "ryu", "--config-dir", root+"/c")
	if status != 1 || !strings.Contains(stderr, "refusing to replace") {
		t.Fatalf("exit %d\n%s", status, stderr)
	}
	if read(t, root+"/c/colors/sf2-vega.lua") != "-- user's own file that happens to start with sf2-\n" {
		t.Fatal("a user-owned sf2-* file was replaced")
	}
}

// Unrelated configuration, user-owned symlinks, and non-sf2 themes survive apply and remove untouched.
func TestApplyAndRemovePreserveUnrelatedFiles(t *testing.T) {
	root := dataSandbox(t)
	put(t, root+"/c/colors/mytheme.lua", "-- mine\n")
	put(t, root+"/c/real-target.lua", "-- real\n")
	if err := os.Symlink(root+"/c/real-target.lua", root+"/c/colors/user-link.lua"); err != nil {
		t.Fatal(err)
	}
	mustRun(t, 0, "apply", "nvim", "--theme", "ryu", "--config-dir", root+"/c")
	mustRun(t, 0, "remove", "nvim", "--config-dir", root+"/c")
	if read(t, root+"/c/colors/mytheme.lua") != "-- mine\n" {
		t.Error("a non-sf2 theme did not survive")
	}
	if got, err := os.Readlink(root + "/c/colors/user-link.lua"); err != nil || got != root+"/c/real-target.lua" {
		t.Errorf("a user-owned symlink did not survive: %v", err)
	}
}

// A setting the user edited after sf2 wrote it is preserved whole by remove; an untouched one is restored.
func TestRemoveRestoresOnlyAnUneditedSetting(t *testing.T) {
	root := dataSandbox(t)
	original := "model = \"gpt-5\"\n"
	put(t, root+"/home/.codex/config.toml", original)
	mustRun(t, 0, "apply", "codex", "--theme", "ryu")
	mustRun(t, 0, "remove", "codex")
	if got := read(t, root+"/home/.codex/config.toml"); got != original {
		t.Errorf("prior setting was not restored byte for byte:\n%s", got)
	}
	if _, err := os.Stat(root + "/home/.codex/themes/sf2-ryu.tmTheme"); !os.IsNotExist(err) {
		t.Error("theme link survived removal")
	}

	mustRun(t, 0, "apply", "codex", "--theme", "ryu")
	put(t, root+"/home/.codex/config.toml", read(t, root+"/home/.codex/config.toml")+"extra = true\n")
	out := mustRun(t, 0, "remove", "codex")
	if !strings.Contains(out, "you edited it after sf2-themes wrote it") {
		t.Errorf("the preserved edit was not reported:\n%s", out)
	}
	if got := read(t, root+"/home/.codex/config.toml"); !strings.Contains(got, "extra = true") {
		t.Error("a later user edit was clobbered by remove")
	}
}

// A file the user edited after sf2 wrote it is no longer sf2's: remove keeps it and says so.
func TestRemoveKeepsEditedOwnedFiles(t *testing.T) {
	root := dataSandbox(t)
	mustRun(t, 0, "apply", "nvim", "--theme", "ryu", "--config-dir", root+"/a")
	pointer := root + "/a/sf2-theme/current.lua"
	put(t, pointer, read(t, pointer)+"-- user tweak\n")
	out := mustRun(t, 0, "remove", "nvim", "--config-dir", root+"/a")
	if !strings.Contains(out, "it changed after sf2-themes wrote it") {
		t.Errorf("the kept file was not reported:\n%s", out)
	}
	if !strings.Contains(read(t, pointer), "user tweak") {
		t.Error("an edited file was removed")
	}
}

// Remove honors --dry-run: nothing is removed and the manifest is untouched.
func TestRemoveDryRunChangesNothing(t *testing.T) {
	root := dataSandbox(t)
	mustRun(t, 0, "apply", "nvim", "--theme", "ryu", "--config-dir", root+"/a")
	before := snapshot(t, root)
	out := mustRun(t, 0, "remove", "nvim", "--config-dir", root+"/a", "--dry-run")
	if !strings.Contains(out, "would remove: ") {
		t.Errorf("dry-run did not plan removals:\n%s", out)
	}
	if after := snapshot(t, root); after != before {
		t.Errorf("dry-run wrote:\n%s", lineDiff(before, after))
	}
}

// Remove of a target sf2 never managed refuses without touching anything.
func TestRemoveWithoutARecordRefuses(t *testing.T) {
	root := dataSandbox(t)
	_, stderr, status := run("remove", "nvim", "--config-dir", root+"/never")
	if status != 1 || !strings.Contains(stderr, "nothing verified to remove") {
		t.Fatalf("exit %d\n%s", status, stderr)
	}
}

// checkoutFixture copies the repo's catalog into a scratch checkout.
func checkoutFixture(t *testing.T) string {
	t.Helper()
	checkout := filepath.Join(t.TempDir(), "checkout")
	if err := os.MkdirAll(checkout+"/themes", 0o755); err != nil {
		t.Fatal(err)
	}
	_, sourceFile, _, _ := runtime.Caller(0)
	catalogDir := filepath.Join(filepath.Dir(sourceFile), "..", "..", "themes")
	copyDir(t, catalogDir, checkout+"/themes")
	canonical, err := filepath.EvalSymlinks(checkout)
	if err != nil {
		t.Fatal(err)
	}
	return canonical
}

func copyDir(t *testing.T, src, dst string) {
	t.Helper()
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			copyDir(t, filepath.Join(src, entry.Name()), filepath.Join(dst, entry.Name()))
			continue
		}
		raw, err := os.ReadFile(filepath.Join(src, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dst, entry.Name()), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// --link-from renders inside the checkout, links there with no duplicate in the durable store, records the
// dependency, and picks up palette changes on re-render.
func TestLinkFromRendersInsideTheCheckout(t *testing.T) {
	root := dataSandbox(t)
	checkout := checkoutFixture(t)
	out := mustRun(t, 0, "apply", "codex", "--theme", "ryu", "--link-from", checkout)
	if !strings.Contains(out, "linked from: "+checkout) {
		t.Errorf("the summary does not surface the checkout:\n%s", out)
	}
	isLink(t, root+"/home/.codex/themes/sf2-ryu.tmTheme", checkout+"/.sf2/codex/sf2-ryu.tmTheme")
	if _, err := os.Stat(root + "/data/sf2/codex"); !os.IsNotExist(err) {
		t.Error("an installed duplicate exists in the durable store")
	}
	manifest, err := store.Load(root + "/state/sf2/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	entry := manifest.Find("codex", root+"/home/.codex/config.toml")
	if entry == nil || entry.LinkFrom != checkout {
		t.Errorf("checkout dependency not recorded: %+v", entry)
	}
	// The dependency is sticky: a plain apply keeps rendering from the checkout.
	if out := mustRun(t, 0, "apply", "codex", "--theme", "ken"); !strings.Contains(out, "linked from: "+checkout) {
		t.Errorf("a plain apply dropped the dependency:\n%s", out)
	}
}

// A palette edit in the checkout propagates through the unchanged link after re-rendering.
func TestLinkFromPicksUpPaletteChanges(t *testing.T) {
	root := dataSandbox(t)
	checkout := checkoutFixture(t)
	mustRun(t, 0, "apply", "codex", "--theme", "ryu", "--link-from", checkout)
	rendered := checkout + "/.sf2/codex/sf2-ryu.tmTheme"
	before := read(t, rendered)
	ryu := checkout + "/themes/characters/ryu.toml"
	put(t, ryu, strings.ReplaceAll(read(t, ryu), "#141a23", "#131a23"))
	mustRun(t, 0, "apply", "codex", "--theme", "ryu")
	if read(t, rendered) == before {
		t.Error("the re-render did not pick up the palette change")
	}
	if read(t, root+"/home/.codex/themes/sf2-ryu.tmTheme") != read(t, rendered) {
		t.Error("the application does not see the re-rendered asset through its link")
	}
}

// A missing or moved checkout is an actionable diagnostic on mutation, never a silent fallback to the embedded
// catalog; status surfaces it too.
func TestLinkFromMissingCheckoutDiagnoses(t *testing.T) {
	root := dataSandbox(t)
	checkout := checkoutFixture(t)
	mustRun(t, 0, "apply", "codex", "--theme", "ryu", "--link-from", checkout)
	if err := os.RemoveAll(checkout); err != nil {
		t.Fatal(err)
	}
	_, stderr, status := run("apply", "codex", "--theme", "ken")
	if status != 1 || !strings.Contains(stderr, "missing or unreadable") || !strings.Contains(stderr, checkout) {
		t.Fatalf("exit %d\n%s", status, stderr)
	}
	if strings.Contains(stderr, "applied") {
		t.Error("a silent fallback happened")
	}
	out := mustRun(t, 0, "status", "codex")
	if !strings.Contains(out, checkout) || !strings.Contains(out, "missing") {
		t.Errorf("status does not surface the broken dependency:\n%s", out)
	}
	// Removal still works with the checkout gone: the links sf2 verified come out.
	mustRun(t, 0, "remove", "codex")
	if _, err := os.Lstat(root + "/home/.codex/themes/sf2-ryu.tmTheme"); !os.IsNotExist(err) {
		t.Error("the checkout link survived removal")
	}
}

// A checkout that exists but whose catalog no longer loads is surfaced by status, which does not present an id
// classified through the embedded catalog as though it came from the checkout.
func TestStatusSurfacesABrokenCheckoutCatalog(t *testing.T) {
	dataSandbox(t)
	checkout := checkoutFixture(t)
	mustRun(t, 0, "apply", "codex", "--theme", "ryu", "--link-from", checkout)
	ryu := checkout + "/themes/characters/ryu.toml"
	put(t, ryu, strings.Replace(read(t, ryu), `id = "ryu"`, `id = "ryu-checkout"`, 1))
	stdout := mustRun(t, 0, "status", "codex")
	line := strings.Split(stdout, "\n")[0]
	if line != "codex\tmanaged\t-" {
		t.Errorf("status kept the embedded catalog's id:\n%s", stdout)
	}
	if !strings.Contains(stdout, "linked from: "+checkout) || !strings.Contains(stdout, "checkout catalog error:") ||
		!strings.Contains(stdout, "missing expected theme ryu") {
		t.Errorf("status does not surface the checkout catalog error:\n%s", stdout)
	}
}

// Running sf2 inside a checkout never enables linking implicitly.
func TestRunningInsideACheckoutDoesNotLink(t *testing.T) {
	root := dataSandbox(t)
	checkout := checkoutFixture(t)
	t.Chdir(checkout)
	mustRun(t, 0, "apply", "codex", "--theme", "ryu", "--config-dir", root+"/home/.codex")
	manifest, err := store.Load(root + "/state/sf2/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	entry := manifest.Find("codex", root+"/home/.codex/config.toml")
	if entry == nil {
		t.Fatal("no entry recorded")
	}
	if entry.LinkFrom != "" {
		t.Errorf("linking happened implicitly: %s", entry.LinkFrom)
	}
	isLink(t, root+"/home/.codex/themes/sf2-ryu.tmTheme", root+"/data/sf2/codex/sf2-ryu.tmTheme")
}

// A relative --link-from is canonicalized when it is recorded: the symlinks resolve, and later commands from any
// working directory keep reading that checkout's catalog.
func TestRelativeLinkFromIsAbsoluteAndPinned(t *testing.T) {
	root := dataSandbox(t)
	checkout := checkoutFixture(t)
	t.Chdir(checkout)
	mustRun(t, 0, "apply", "codex", "--theme", "ryu", "--link-from", ".")
	link := root + "/home/.codex/themes/sf2-ryu.tmTheme"
	isLink(t, link, checkout+"/.sf2/codex/sf2-ryu.tmTheme")
	if _, err := os.Stat(link); err != nil {
		t.Fatalf("the managed link does not resolve: %v", err)
	}
	ryu := checkout + "/themes/characters/ryu.toml"
	put(t, ryu, strings.ReplaceAll(read(t, ryu), "#141a23", "#131a23"))
	other := checkoutFixture(t)
	t.Chdir(other)
	mustRun(t, 0, "apply", "codex", "--theme", "ryu")
	if !strings.Contains(read(t, checkout+"/.sf2/codex/sf2-ryu.tmTheme"), "#131a23") {
		t.Error("a later apply from another directory did not read the pinned checkout catalog")
	}
	isLink(t, link, checkout+"/.sf2/codex/sf2-ryu.tmTheme")
}

// Switching an installed target to checkout linking retires the store assets it used: their records do not survive
// under the linked target, and unreferenced bytes sf2 still owns are removed.
func TestLinkingAnInstalledTargetRetiresItsStoreAssets(t *testing.T) {
	root := dataSandbox(t)
	target := root + "/a"
	mustRun(t, 0, "apply", "nvim", "--theme", "ryu", "--config-dir", target)
	storeFile := root + "/data/sf2/nvim/sf2-ryu.lua"
	if _, err := os.Stat(storeFile); err != nil {
		t.Fatal(err)
	}
	checkout := checkoutFixture(t)
	mustRun(t, 0, "apply", "nvim", "--theme", "ryu", "--config-dir", target, "--link-from", checkout)
	isLink(t, target+"/colors/sf2-ryu.lua", checkout+"/.sf2/nvim/sf2-ryu.lua")
	if _, err := os.Stat(storeFile); !os.IsNotExist(err) {
		t.Error("the retired unreferenced store asset survived")
	}
	manifest, err := store.Load(root + "/state/sf2/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	entry := manifest.Find("nvim", target)
	if entry == nil {
		t.Fatal("no nvim entry")
	}
	for _, file := range entry.Files {
		if strings.HasPrefix(file.Path, root+"/data/sf2/nvim/") && file.Link == "" {
			t.Errorf("stale store asset still owned: %s", file.Path)
		}
	}
}

// Link steps refuse `..` just as writes do, before anything outside the real directory is created.
func TestSetupRefusesAConfigDirThroughDotDot(t *testing.T) {
	root := dataSandbox(t)
	real := root + "/real"
	_, stderr, status := run("setup", "claude", "--config-dir", real+"/../escaped")
	if status != 1 || !strings.Contains(stderr, "`..`") {
		t.Fatalf("exit %d\n%s", status, stderr)
	}
	if _, err := os.Stat(root + "/escaped"); !os.IsNotExist(err) {
		t.Error("the escaped directory was created")
	}
}

// When a store asset was edited through its managed link, remove keeps the visible link with the edited target
// rather than hiding the user's changed bytes behind a removed integration.
func TestRemoveKeepsALinkWhoseStoreAssetWasEdited(t *testing.T) {
	root := dataSandbox(t)
	target := root + "/a"
	mustRun(t, 0, "apply", "nvim", "--theme", "ryu", "--config-dir", target)
	link := target + "/colors/sf2-ken.lua"
	put(t, link, read(t, link)+"-- mine\n")
	out := mustRun(t, 0, "remove", "nvim", "--config-dir", target)
	if !strings.Contains(out, "kept: "+link+" (its target") {
		t.Errorf("the dependent link was not reported kept:\n%s", out)
	}
	if _, err := os.Lstat(link); err != nil {
		t.Error("the link was removed while its edited target stayed")
	}
	if !strings.Contains(read(t, root+"/data/sf2/nvim/sf2-ken.lua"), "-- mine") {
		t.Error("the edited store asset did not survive")
	}
}

// A failed removal rolls earlier deletions back, so stdout never claims those restored files were removed.
func TestAFailedRemovalReportsOnlyFilesLeftRemoved(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes a read-only directory")
	}
	root := dataSandbox(t)
	target := root + "/a"
	mustRun(t, 0, "apply", "nvim", "--theme", "ryu", "--config-dir", target)
	chmod(t, target+"/plugin", 0o555)
	stdout, stderr, status := run("remove", "nvim", "--config-dir", target)
	if status != 1 || !strings.Contains(stderr, "could not remove everything") {
		t.Fatalf("exit %d\nstdout %s\nstderr %s", status, stdout, stderr)
	}
	for _, line := range strings.Split(stdout, "\n") {
		if strings.HasPrefix(line, "remove: ") {
			t.Errorf("a rolled-back deletion was reported removed:\n%s", stdout)
		}
	}
	if !strings.Contains(stdout, "remove nvim: removed 0 verified files") {
		t.Errorf("the summary does not report that nothing stayed removed:\n%s", stdout)
	}
	if _, err := os.Lstat(target + "/colors/sf2-ryu.lua"); err != nil {
		t.Errorf("the rolled-back link is not present: %v", err)
	}
}

// Failed removal paths are tracked structurally, so a colon in a path is never mistaken for the message separator.
func TestSettleRemovalKeepsAFailedPathContainingAColon(t *testing.T) {
	path := "/tmp/sf2-test/a:b"
	entry := store.Target{App: "nvim", Target: "/tmp/sf2-test/target", Files: []store.File{{Path: path, SHA256: "sha"}}}
	session := &store.Session{Manifest: store.Manifest{Version: store.Version, Targets: []store.Target{entry}}}
	r := removal{entry: &entry, deleteFiles: []string{path}}
	settleRemoval(session, entry.App, entry.Target, r, removalOutcome{removed: map[string]bool{}})
	got := session.Manifest.Find(entry.App, entry.Target)
	if got == nil || len(got.Files) != 1 || got.Files[0].Path != path {
		t.Fatalf("failed path was not retained exactly: %+v", got)
	}
}

// A failed removal rolls earlier deletions back, so remove does not leave a half-detached integration.
func TestAFailedRemovalRollsBackEarlierDeletes(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes a read-only directory")
	}
	root := t.TempDir()
	first := root + "/first"
	second := root + "/locked/second"
	put(t, first, "first\n")
	put(t, second, "second\n")
	chmod(t, root+"/locked", 0o555)
	outcome := executeRemoval(removal{deleteFiles: []string{first, second}})
	if len(outcome.failed) == 0 {
		t.Fatal("the read-only deletion did not fail")
	}
	if read(t, first) != "first\n" || read(t, second) != "second\n" {
		t.Error("the earlier deletion was not rolled back")
	}
	if outcome.removed[first] || outcome.removed[second] {
		t.Errorf("rolled-back files recorded as removed: %v", outcome.removed)
	}
}
