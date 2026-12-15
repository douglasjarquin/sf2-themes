package repometa

import (
	"strings"
	"testing"
)

// unreleasedHerdr is the claim corrected twice: Herdr v0.9.0 already ships the per-mode overlays.
var unreleasedHerdr = []string{
	"not yet in a stable release",
	"not in a stable release yet",
}

func TestDocsDoNotCallHerdrOverlaysUnreleased(t *testing.T) {
	for _, rel := range markdownFiles(t) {
		// The flywheel ledger quotes the old sentences so a later fact-check can see them.
		if strings.HasPrefix(rel, ".flywheel/") {
			continue
		}
		text := strings.ToLower(readFile(t, rel))
		for _, phrase := range unreleasedHerdr {
			if strings.Contains(text, phrase) {
				t.Errorf("%s says %q. Herdr v0.9.0 ships the per-mode overlays. Say Herdr v0.9.0 or newer.", rel, phrase)
			}
		}
	}
}
