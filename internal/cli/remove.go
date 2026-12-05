package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/douglasjarquin/sf2-themes/v2/internal/fsys"
	"github.com/douglasjarquin/sf2-themes/v2/internal/pycompat"
	"github.com/douglasjarquin/sf2-themes/v2/internal/store"
)

// runRemove removes one application's sf2-themes integration. Everything it touches is proven against the ownership
// manifest first: a file is deleted only when its bytes or link target are exactly what sf2 recorded writing there,
// a prior setting is restored only when the setting file still holds exactly what sf2 last wrote (so no later edit
// is clobbered), and anything another target still references stays in place. It never touches the CLI itself.
func runRemove(ctx *Context, req Request) (int, error) {
	if req.App == "slack" {
		return 0, errors.New("slack has no configuration to remove")
	}
	app := apps[req.App]
	configDir, err := expandConfigDir(req)
	if err != nil {
		return 0, err
	}
	target, err := app.Target(configDir)
	if err != nil {
		return 0, err
	}
	if req.DryRun {
		recorded, err := readManifest()
		if err != nil {
			return 0, err
		}
		removal, err := examineRemoval(recorded, req.App, target)
		if err != nil {
			return 0, err
		}
		reportRemoval(ctx, req, target, removal, true)
		return 0, nil
	}
	awaitingLock()
	session, err := store.Open(req.App)
	if err != nil {
		return 0, err
	}
	defer session.Close()
	removal, err := examineRemoval(session.Manifest, req.App, target)
	if err != nil {
		return 0, err
	}
	if err := session.Stage(); err != nil {
		return 0, err
	}
	failed := executeRemoval(removal)
	settleRemoval(session, req.App, target, removal, failed)
	if err := session.Save(); err != nil {
		return 0, err
	}
	reportRemoval(ctx, req, target, removal, false)
	if len(failed) > 0 {
		return 0, fmt.Errorf("could not remove everything: %s", strings.Join(failed, "; "))
	}
	return 0, nil
}

// removal is everything remove verified about one target before touching the disk.
type removal struct {
	entry *store.Target
	// deleteFiles are verified sf2-owned paths remove deletes.
	deleteFiles []string
	// kept are paths sf2 recorded but cannot safely take, each with the reason.
	kept []keptFile
	// shared are verified sf2-owned paths another target still references.
	shared []string
	// restoreSetting is the setting file to put back, prior is its recorded backup copy, deleteSetting marks a
	// setting sf2 created outright, and keepSettingReason is why the setting stays when it does.
	restoreSetting    string
	prior             string
	deleteSetting     bool
	keepSettingReason string
	// gone counts recorded files already missing.
	gone int
}

type keptFile struct {
	path   string
	reason string
}

// examineRemoval verifies the manifest entry for app and target against the disk, reading everything and writing
// nothing. It is an error when sf2 has recorded nothing for the target: without the manifest's proof remove cannot
// know anything is sf2's.
func examineRemoval(manifest store.Manifest, app, target string) (removal, error) {
	entry := manifest.Find(app, target)
	if entry == nil {
		return removal{}, fmt.Errorf("no sf2-themes integration is recorded for %s; nothing verified to remove. "+
			"Files sf2-themes cannot prove it wrote are never removed", target)
	}
	var r removal
	r.entry = entry
	r.prior = entry.Prior
	referenced := referencedElsewhere(manifest, entry)
	for _, file := range entry.Files {
		if referenced[file.Path] {
			r.shared = append(r.shared, file.Path)
			continue
		}
		verified, gone, reason := verifyOwned(file)
		switch {
		case gone:
			r.gone++
		case verified:
			r.deleteFiles = append(r.deleteFiles, file.Path)
		default:
			r.kept = append(r.kept, keptFile{file.Path, reason})
		}
	}
	if entry.Setting != nil {
		examineSetting(&r, *entry.Setting)
	}
	return r, nil
}

// referencedElsewhere is the set of paths every other target's entry records, so a shared asset or a shared
// managed link survives removing one of the targets that uses it.
func referencedElsewhere(manifest store.Manifest, entry *store.Target) map[string]bool {
	referenced := map[string]bool{}
	for _, other := range manifest.Targets {
		if other.App == entry.App && other.Target == entry.Target {
			continue
		}
		for _, file := range other.Files {
			referenced[file.Path] = true
		}
	}
	return referenced
}

// verifyOwned reports whether the file at path is exactly what the manifest recorded: a regular file holding the
// recorded SHA-256, or a symlink with the recorded target. Anything else — edited, replaced, re-pointed — is the
// user's now, whatever its name.
func verifyOwned(file store.File) (verified, gone bool, reason string) {
	info, err := os.Lstat(file.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, true, ""
	}
	if err != nil {
		return false, false, err.Error()
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		target, err := os.Readlink(file.Path)
		if err != nil {
			return false, false, err.Error()
		}
		if file.Link != "" && target == file.Link {
			return true, false, ""
		}
		return false, false, "it is not the symlink sf2-themes recorded"
	}
	if !info.Mode().IsRegular() {
		return false, false, "it is not a regular file"
	}
	if file.Link != "" {
		return false, false, "the symlink sf2-themes recorded was replaced"
	}
	raw, err := os.ReadFile(file.Path)
	if err != nil {
		return false, false, err.Error()
	}
	if fsys.Fingerprint(string(raw)) == file.SHA256 {
		return true, false, ""
	}
	return false, false, "it changed after sf2-themes wrote it"
}

// examineSetting decides the setting file's fate. sf2 restores the prior setting only when the file still holds
// exactly what sf2 last wrote: a file the user edited since is preserved whole, and the edit is reported rather
// than clobbered.
func examineSetting(r *removal, setting store.File) {
	raw, err := os.ReadFile(setting.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return
	}
	if err != nil {
		r.keepSettingReason = err.Error()
		return
	}
	if fsys.Fingerprint(string(raw)) != setting.SHA256 {
		r.keepSettingReason = "you edited it after sf2-themes wrote it; your version stays"
		return
	}
	r.restoreSetting = setting.Path
	r.deleteSetting = r.prior == ""
}

// executeRemoval deletes the verified files and restores the setting, returning a description of everything that
// failed. Verified deletions are of bytes sf2 can render again, so they need no backup; the restored setting is
// written atomically beside itself.
func executeRemoval(r removal) []string {
	var failed []string
	for _, path := range r.deleteFiles {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			failed = append(failed, fmt.Sprintf("%s: %v", path, err))
		}
	}
	if r.restoreSetting != "" {
		if r.deleteSetting {
			if err := os.Remove(r.restoreSetting); err != nil && !errors.Is(err, fs.ErrNotExist) {
				failed = append(failed, fmt.Sprintf("%s: %v", r.restoreSetting, err))
			}
		} else if err := restorePrior(r.restoreSetting, r.prior); err != nil {
			failed = append(failed, fmt.Sprintf("%s: %v", r.restoreSetting, err))
		}
	}
	return failed
}

// restorePrior writes the backed-up bytes of the user's setting back atomically: a temporary file beside the
// setting renamed over it.
func restorePrior(setting, prior string) error {
	raw, err := os.ReadFile(prior)
	if err != nil {
		return err
	}
	temporary, err := os.CreateTemp(pycompat.Parent(setting), "."+pycompat.Name(setting)+".*")
	if err != nil {
		return err
	}
	name := temporary.Name()
	if _, err := temporary.Write(raw); err != nil {
		_ = temporary.Close()
		_ = os.Remove(name)
		return err
	}
	if err := temporary.Close(); err != nil {
		_ = os.Remove(name)
		return err
	}
	return os.Rename(name, setting)
}

// settleRemoval updates the manifest for what happened. Verified deletions are gone and kept files are the user's
// now, so neither stays recorded; shared files are still proven by the other targets' entries, so the whole entry
// is dropped. The one survivor is a file remove could not delete: it stays recorded so a later run still knows it
// is sf2's, and the entry survives for it alone.
func settleRemoval(session *store.Session, app, target string, r removal, failed []string) {
	failedPaths := map[string]bool{}
	for _, failure := range failed {
		failedPaths[strings.Split(failure, ":")[0]] = true
	}
	var remaining []store.File
	for _, file := range r.entry.Files {
		if failedPaths[file.Path] {
			remaining = append(remaining, file)
		}
	}
	settingFailed := r.restoreSetting != "" && failedPaths[r.restoreSetting]
	manifest := &session.Manifest
	if len(remaining) == 0 && !settingFailed {
		var targets []store.Target
		for _, entry := range manifest.Targets {
			if entry.App == app && entry.Target == target {
				continue
			}
			targets = append(targets, entry)
		}
		if targets == nil {
			targets = []store.Target{}
		}
		manifest.Targets = targets
		return
	}
	entry := manifest.Find(app, target)
	if entry == nil {
		return
	}
	entry.Files = remaining
	if !settingFailed {
		entry.Setting = nil
	}
}

// reportRemoval prints one line per outcome and the summary. Dry-run lines say what would happen; nothing writes.
func reportRemoval(ctx *Context, req Request, target string, r removal, dryRun bool) {
	prefix := ""
	verb := "removed"
	if dryRun {
		prefix = "would "
		verb = "remove"
	}
	for _, path := range r.deleteFiles {
		printf(ctx.Stdout, "%sremove: %s\n", prefix, path)
	}
	if r.restoreSetting != "" {
		if r.deleteSetting {
			printf(ctx.Stdout, "%sremove: %s\n", prefix, r.restoreSetting)
		} else {
			printf(ctx.Stdout, "%srestore: %s (your setting from before sf2-themes)\n", prefix, r.restoreSetting)
		}
	}
	for _, path := range r.shared {
		printf(ctx.Stdout, "kept: %s (still used by another target)\n", path)
	}
	for _, file := range r.kept {
		printf(ctx.Stdout, "kept: %s (%s)\n", file.path, file.reason)
	}
	if r.keepSettingReason != "" && r.entry.Setting != nil {
		printf(ctx.Stdout, "kept: %s (%s)\n", r.entry.Setting.Path, r.keepSettingReason)
	}
	count := len(r.deleteFiles)
	printf(ctx.Stdout, "remove %s: %s %d verified files", req.App, verb, count)
	if r.restoreSetting != "" && !r.deleteSetting {
		printf(ctx.Stdout, ", restored your prior setting")
	}
	if len(r.shared) > 0 {
		printf(ctx.Stdout, ", kept %d shared", len(r.shared))
	}
	if len(r.kept) > 0 {
		printf(ctx.Stdout, ", kept %d edited or foreign", len(r.kept))
	}
	printf(ctx.Stdout, "\n  target: %s\n", target)
}
