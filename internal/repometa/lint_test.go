package repometa

import (
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

func TestLintTaskResolvesGolangciLintWithMise(t *testing.T) {
	var mise struct {
		Tasks map[string]struct {
			Run string `toml:"run"`
		} `toml:"tasks"`
	}
	if _, err := toml.Decode(readFile(t, "mise.toml"), &mise); err != nil {
		t.Fatal(err)
	}
	run := mise.Tasks["lint"].Run
	const want = "mise exec -- golangci-lint run"
	if strings.Contains(run, want) {
		return
	}
	t.Errorf("lint runs %q. Invoke the linter with %q so an older golangci-lint on PATH cannot shadow the pinned 2.15 binary.", run, want)
}
