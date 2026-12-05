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
		reportRemoval(ctx, req, target, removal, true, removalOutcome{})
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
	outcome := executeRemoval(removal)
	settleRemoval(session, req.App, target, removal, outcome)
	if err := session.Save(); err != nil {
		return 0, err
	}
	reportRemoval(ctx, req, target, removal, false, outcome)
	if len(outcome.failed) > 0 {
		var failures []string
		for _, failure := range outcome.failed {
			failures = append(failures, fmt.Sprintf("%s: %v", failure.path, failure.err))
		}
		return 0, fmt.Errorf("could not remove everything: %s", strings.Join(failures, "; "))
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
		if referenced(file) {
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
	r.keepLinksToKeptTargets()
	return r, nil
}

// referencedElsewhere reports whether another target records path. Path identity, not spelling, decides sharing:
// two targets linked through the same symlinked directory still share the file they both name.
func referencedElsewhere(manifest store.Manifest, entry *store.Target) func(store.File) bool {
	var files []store.File
	for _, other := range manifest.Targets {
		if other.App == entry.App && other.Target == entry.Target {
			continue
		}
		files = append(files, other.Files...)
	}
	return func(file store.File) bool {
		for _, other := range files {
			// A managed symlink and the store file it opens are the same inode, but they are distinct owned paths:
			// removing a target removes its link even when the shared store file stays.
			if other.Link != file.Link {
				continue
			}
			if other.Path == file.Path || sameRecordedPath(other, file) {
				return true
			}
		}
		return false
	}
}

// sameRecordedPath compares two owned paths without mistaking a managed symlink for the asset it opens. Regular
// files share by filesystem identity; links share only when their parent directories are the same location and
// their leaf names agree.
func sameRecordedPath(a, b store.File) bool {
	if a.Link == "" {
		return fsys.SamePath(a.Path, b.Path)
	}
	return pycompat.Name(a.Path) == pycompat.Name(b.Path) &&
		fsys.SamePath(pycompat.Parent(a.Path), pycompat.Parent(b.Path))
}

// keepLinksToKeptTargets keeps a managed link in place when the store file it opens is being kept as user-edited.
// Removing only the link would strand the edited bytes invisibly and make the next apply collide with them. The
// link is reported kept for the same reason; because the edited target is no longer sf2's, neither is the chain.
func (r *removal) keepLinksToKeptTargets() {
	kept := map[string]string{}
	for _, file := range r.kept {
		kept[file.path] = file.reason
	}
	if len(kept) == 0 {
		return
	}
	deleting := map[string]bool{}
	for _, path := range r.deleteFiles {
		deleting[path] = true
	}
	links := map[string]string{}
	for _, file := range r.entry.Files {
		if file.Link != "" {
			links[file.Path] = file.Link
		}
	}
	var files []string
	for _, path := range r.deleteFiles {
		link, isLink := links[path]
		reason := ""
		for keptPath, keptReason := range kept {
			if isLink && fsys.SamePath(link, keptPath) {
				reason = "its target " + keptReason
			}
		}
		if reason == "" {
			files = append(files, path)
			continue
		}
		delete(deleting, path)
		r.kept = append(r.kept, keptFile{path, reason})
	}
	r.deleteFiles = files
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

// removalFailure is one operation that failed, with its path carried structurally so a path containing a colon is
// never parsed out of a formatted message.
type removalFailure struct {
	path string
	err  error
}

// removalOutcome is what executeRemoval actually did. removed names only files still absent after any rollback, and
// settingSettled marks a setting restore or deletion that completed.
type removalOutcome struct {
	failed         []removalFailure
	removed        map[string]bool
	settingSettled bool
}

// captured is one deleted file's prior state, enough to put it back when a later removal fails.
type captured struct {
	path    string
	link    string
	content []byte
	mode    fs.FileMode
	missing bool
}

func captureRemoval(path string) (captured, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return captured{path: path, missing: true}, nil
	}
	if err != nil {
		return captured{}, err
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		target, err := os.Readlink(path)
		return captured{path: path, link: target, mode: info.Mode()}, err
	}
	raw, err := os.ReadFile(path)
	return captured{path: path, content: raw, mode: info.Mode().Perm()}, err
}

func restoreCaptured(file captured) error {
	if file.missing {
		return removeIfPresent(file.path)
	}
	if file.link != "" {
		if err := removeIfPresent(file.path); err != nil {
			return err
		}
		return os.Symlink(file.link, file.path)
	}
	if err := os.MkdirAll(pycompat.Parent(file.path), 0o777); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(pycompat.Parent(file.path), "."+pycompat.Name(file.path)+".*")
	if err != nil {
		return err
	}
	name := temporary.Name()
	if _, writeErr := temporary.Write(file.content); writeErr != nil {
		_ = temporary.Close()
		err = writeErr
	} else {
		err = temporary.Close()
	}
	if err == nil {
		err = os.Chmod(name, file.mode)
	}
	if err == nil {
		err = os.Rename(name, file.path)
	}
	if err != nil {
		_ = os.Remove(name)
	}
	return err
}

func removeIfPresent(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// executeRemoval deletes the verified files and restores the setting. If any operation fails, the deletions before
// it are put back; files that cannot be put back remain truthfully marked removed so the manifest keeps only what
// still exists and is sf2's. Verified deletions are of bytes sf2 can render again, so they need no backup.
func executeRemoval(r removal) removalOutcome {
	outcome := removalOutcome{removed: map[string]bool{}}
	var deleted []captured
	fail := func(path string, err error) removalOutcome {
		outcome.failed = append(outcome.failed, removalFailure{path, err})
		for i := len(deleted) - 1; i >= 0; i-- {
			if restoreErr := restoreCaptured(deleted[i]); restoreErr != nil {
				outcome.failed = append(outcome.failed, removalFailure{deleted[i].path, restoreErr})
			} else {
				delete(outcome.removed, deleted[i].path)
			}
		}
		return outcome
	}
	for _, path := range r.deleteFiles {
		prior, err := captureRemoval(path)
		if err != nil {
			return fail(path, err)
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fail(path, err)
		}
		outcome.removed[path] = true
		deleted = append(deleted, prior)
	}
	if r.restoreSetting != "" {
		if r.deleteSetting {
			if err := os.Remove(r.restoreSetting); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return fail(r.restoreSetting, err)
			}
		} else if err := restorePrior(r.restoreSetting, r.prior); err != nil {
			return fail(r.restoreSetting, err)
		}
		outcome.settingSettled = true
	}
	return outcome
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

// settleRemoval updates the manifest for what happened. Deleted files, missing files, shared files, and kept files
// now owned by the user leave this entry. A verified file still present because its deletion failed or was rolled
// back stays recorded, as does a setting whose restore or deletion did not complete; the entry survives for those.
func settleRemoval(session *store.Session, app, target string, r removal, outcome removalOutcome) {
	deleting := map[string]bool{}
	for _, path := range r.deleteFiles {
		deleting[path] = true
	}
	var remaining []store.File
	for _, file := range r.entry.Files {
		if deleting[file.Path] && !outcome.removed[file.Path] {
			remaining = append(remaining, file)
		}
	}
	settingRemains := r.restoreSetting != "" && !outcome.settingSettled
	manifest := &session.Manifest
	if len(remaining) == 0 && !settingRemains {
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
	if !settingRemains {
		entry.Setting = nil
	}
}

// reportRemoval prints one line per outcome and the summary. Dry-run lines say what would happen; nothing writes.
// After a real removal they name only what stayed removed, so a file rollback restored is never reported as gone.
func reportRemoval(ctx *Context, req Request, target string, r removal, dryRun bool, outcome removalOutcome) {
	prefix := ""
	verb := "removed"
	if dryRun {
		prefix = "would "
		verb = "remove"
	}
	removed := 0
	for _, path := range r.deleteFiles {
		if !dryRun && !outcome.removed[path] {
			continue
		}
		printf(ctx.Stdout, "%sremove: %s\n", prefix, path)
		removed++
	}
	if r.restoreSetting != "" && (dryRun || outcome.settingSettled) {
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
	if !dryRun {
		count = removed
	}
	printf(ctx.Stdout, "remove %s: %s %d verified files", req.App, verb, count)
	if r.restoreSetting != "" && !r.deleteSetting && (dryRun || outcome.settingSettled) {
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
