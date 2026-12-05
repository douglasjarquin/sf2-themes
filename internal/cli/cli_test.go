package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func run(args ...string) (stdout, stderr string, status int) {
	var out, errOut bytes.Buffer
	status = Main(args, &out, &errOut)
	return out.String(), errOut.String(), status
}

// The testdata/*.stdout goldens were recorded from `python3.11 ./sf2-themes <args>` at the parity reference.
func TestReadOnlyCommandsMatchTheReferenceOutput(t *testing.T) {
	cases := []struct {
		golden string
		args   []string
	}{
		{"apps", []string{"apps"}},
		{"themes", []string{"themes"}},
		{"show-claw", []string{"show", "claw"}},
		{"show-main-light", []string{"show", "Street Fighter II - Main Light"}},
		{"validate-all", []string{"validate", "--all"}},
		{"validate-all", []string{"validate"}},
		{"validate-names", []string{"validate", "ryu", "claw", "main-light"}},
	}
	for _, tc := range cases {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			want, err := os.ReadFile(filepath.Join("testdata", tc.golden+".stdout"))
			if err != nil {
				t.Fatal(err)
			}
			stdout, stderr, status := run(tc.args...)
			if stdout != string(want) || stderr != "" || status != 0 {
				t.Errorf("status %d, stderr %q, stdout differs from %s: %v", status, stderr, tc.golden, stdout != string(want))
			}
		})
	}
}

func TestStatusListsConfigurableAppsInAppsOrder(t *testing.T) {
	sandbox(t)
	for _, key := range []string{"STARSHIP_CONFIG", "NVIM_CONFIG_DIR", "LAZYGIT_CONFIG_DIR", "HERDR_CONFIG_PATH", "CODEX_HOME", "CLAUDE_CONFIG_DIR"} {
		t.Setenv(key, "")
	}
	stdout, stderr, status := run("status")
	want := "wezterm\tabsent\t-\n" +
		"herdr\tabsent\t-\n" +
		"herdr-app\tabsent\t-\n" +
		"nvim\tabsent\t-\n" +
		"codex\tabsent\t-\n" +
		"starship\tabsent\t-\n" +
		"lazygit\tabsent\t-\n" +
		"claude\tabsent\t-\n"
	if stdout != want || stderr != "" || status != 0 {
		t.Errorf("status: exit %d, stdout %q, stderr %q; want %q", status, stdout, stderr, want)
	}
}

func TestStatusPrintsTheInspectionAsColumns(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    string
	}{
		{"absent", "", "codex\tabsent\t-\n"},
		{"managed", "[tui]\ntheme = \"sf2-ken\"\n", "codex\tmanaged\tsf2-ken\n"},
		{"legacy", "[tui]\ntheme = \"ken\"\n", "codex\tlegacy\tsf2-ken\n"},
		{"foreign", "[tui]\ntheme = \"mine\"\n", "codex\tforeign\t-\n"},
		{"unknown shape", "tui = { theme = \"sf2-ken\" }\n", "codex\tunknown-shape\t-\n"},
		{"broken", "[tui\n", "codex\tbroken\t-\n"},
		{"unreadable managed selection", "[tui]\ntheme = \"sf2-nope\"\n", "codex\tmanaged\t-\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if tc.content != "" {
				put(t, filepath.Join(dir, "config.toml"), tc.content)
			}
			before := filepath.Join(dir, "config.toml")
			stdout, stderr, status := run("status", "codex", "--config-dir", dir)
			if stdout != tc.want || stderr != "" || status != 0 {
				t.Errorf("status codex: exit %d, stdout %q, stderr %q; want %q", status, stdout, stderr, tc.want)
			}
			if tc.content != "" && read(t, before) != tc.content {
				t.Error("status changed the configuration")
			}
		})
	}
}

func TestStatusIOFailureIsAnError(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "config.toml"), 0o755); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, status := run("status", "codex", "--config-dir", dir)
	if status != 1 || stdout != "" || !strings.HasPrefix(stderr, "error: ") {
		t.Errorf("status codex with unreadable config: exit %d, stdout %q, stderr %q", status, stdout, stderr)
	}
}

func TestStatusRejectsSlackAsAConfiglessApp(t *testing.T) {
	stdout, stderr, status := run("status", "slack")
	if status != 2 || stdout != "" || !strings.Contains(stderr, "invalid choice: 'slack'") {
		t.Errorf("status slack: exit %d, stdout %q, stderr %q", status, stdout, stderr)
	}
}

func TestUnknownThemeIsAnErrorLine(t *testing.T) {
	for _, args := range [][]string{{"show", "nope"}, {"validate", "ryu", "nope"}} {
		stdout, stderr, status := run(args...)
		if stdout != "" || stderr != "error: unknown theme: nope\n" || status != 1 {
			t.Errorf("%v: status %d, stdout %q, stderr %q", args, status, stdout, stderr)
		}
	}
}

// Usage errors keep the reference's error line and exit status 2; only the usage line above it is rewritten.
// The error lines were recorded from the reference, without `install`, which this CLI no longer has.
func TestUsageErrorsMatchTheReferenceErrorLine(t *testing.T) {
	const commands = "(choose from 'apps', 'themes', 'show', 'validate', 'setup', 'apply', 'current', 'remove', 'status')"
	const apps = "(choose from 'wezterm', 'herdr', 'herdr-app', 'nvim', 'codex', 'starship', 'lazygit', 'claude', 'slack')"
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"bogus"}, "sf2-themes: error: argument COMMAND: invalid choice: 'bogus' " + commands},
		{[]string{"install", "wezterm"}, "sf2-themes: error: argument COMMAND: invalid choice: 'install' " + commands},
		{[]string{"--bogus"}, "sf2-themes: error: unrecognized arguments: --bogus"},
		{[]string{"apps", "extra"}, "sf2-themes: error: unrecognized arguments: extra"},
		{[]string{"show", "a", "b"}, "sf2-themes: error: unrecognized arguments: b"},
		{[]string{"show"}, "sf2-themes show: error: the following arguments are required: theme"},
		{[]string{"apply", "--bogus"}, "sf2-themes apply: error: the following arguments are required: app"},
		{[]string{"apply", "bogusapp"}, "sf2-themes apply: error: argument app: invalid choice: 'bogusapp' " + apps},
		{[]string{"apply", "wezterm", "--theme"}, "sf2-themes apply: error: argument --theme: expected one argument"},
		{[]string{"apply", "wezterm", "--theme", "--dry-run"}, "sf2-themes apply: error: argument --theme: expected one argument"},
		{[]string{"apply", "wezterm", "--dry-run=1"}, "sf2-themes apply: error: argument --dry-run: ignored explicit argument '1'"},
		{[]string{"apply", "wezterm", "--verbose=x"}, "sf2-themes apply: error: argument --verbose/-v: ignored explicit argument 'x'"},
		{[]string{"--help=1"}, "sf2-themes: error: argument -h/--help: ignored explicit argument '1'"},
		{[]string{"-V=1"}, "sf2-themes: error: argument --version/-V: ignored explicit argument '1'"},
		{[]string{"validate", "--all=1"}, "sf2-themes validate: error: argument --all: ignored explicit argument '1'"},
		{[]string{"apps", "--version"}, "sf2-themes: error: unrecognized arguments: --version"},
		{[]string{"current"}, "sf2-themes current: error: the following arguments are required: app"},
		{[]string{"apply", "-", "wezterm"}, "sf2-themes apply: error: argument app: invalid choice: '-' " + apps},
		{[]string{"--"}, "sf2-themes: error: unrecognized arguments: --"},
		{[]string{"--", "apps"}, "sf2-themes: error: argument COMMAND: invalid choice: '--' " + commands},
	}
	for _, tc := range cases {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			stdout, stderr, status := run(tc.args...)
			lines := strings.Split(strings.TrimSuffix(stderr, "\n"), "\n")
			if status != 2 || stdout != "" || len(lines) != 2 || !strings.HasPrefix(lines[0], "usage: ") || lines[1] != tc.want {
				t.Errorf("status %d, stdout %q, stderr %q; want exit 2 and %q", status, stdout, stderr, tc.want)
			}
		})
	}
}

func TestAbbreviatedFlagIsUnknown(t *testing.T) {
	_, stderr, status := run("apply", "wezterm", "--dry")
	if status != 2 || !strings.HasSuffix(stderr, "sf2-themes: error: unrecognized arguments: --dry\n") {
		t.Errorf("status %d, stderr %q", status, stderr)
	}
}

func TestNoArgumentsPrintsHelpAndSucceeds(t *testing.T) {
	stdout, stderr, status := run()
	if status != 0 || stderr != "" || stdout != topHelp {
		t.Errorf("status %d, stderr %q, stdout %q", status, stderr, stdout)
	}
	if strings.Contains(stdout, "install") && strings.Contains(stdout, "deprecated") {
		t.Error("help still mentions the removed install command")
	}
}

func TestHelpAndVersionActWhereverTheyAppear(t *testing.T) {
	// The reference prints help or the version as soon as it reaches the flag, ignoring unknown options before it.
	for _, args := range [][]string{{"-h"}, {"--bogus", "--help"}} {
		if stdout, _, status := run(args...); status != 0 || stdout != topHelp {
			t.Errorf("%v: status %d", args, status)
		}
	}
	for _, args := range [][]string{{"--version"}, {"-V", "apps"}, {"--bogus", "--version"}} {
		if stdout, _, status := run(args...); status != 0 || stdout != "dev\n" {
			t.Errorf("%v: status %d, stdout %q", args, status, stdout)
		}
	}
	stdout, _, status := run("apply", "-h", "bogus")
	if status != 0 || !strings.HasPrefix(stdout, "usage: sf2-themes apply ") {
		t.Errorf("apply -h: status %d, stdout %q", status, stdout)
	}
}

// Command help keeps the reference's argparse layout as printed at a width wide enough not to wrap.
func TestCommandHelpMatchesTheUnwrappedReference(t *testing.T) {
	want := `usage: sf2-themes validate [-h] [--all] [THEME ...]

positional arguments:
  THEME       catalog ids (default: the whole catalog)

options:
  -h, --help  show this help message and exit
  --all       validate every catalog theme
`
	if stdout, _, _ := run("validate", "--help"); stdout != want {
		t.Errorf("validate --help = %q", stdout)
	}
	want = `usage: sf2-themes current [-h] [--config-dir PATH] {wezterm,herdr,herdr-app,nvim,codex,starship,lazygit,claude,slack}

positional arguments:
  {wezterm,herdr,herdr-app,nvim,codex,starship,lazygit,claude,slack}
                        application to read

options:
  -h, --help            show this help message and exit
  --config-dir PATH     read under PATH instead of the app's config location
`
	if stdout, _, _ := run("current", "-h"); stdout != want {
		t.Errorf("current -h = %q", stdout)
	}
	want = `usage: sf2-themes status [-h] [--config-dir PATH] [{wezterm,herdr,herdr-app,nvim,codex,starship,lazygit,claude}]

positional arguments:
  {wezterm,herdr,herdr-app,nvim,codex,starship,lazygit,claude}
                        application to read (default: every configurable application)

options:
  -h, --help            show this help message and exit
  --config-dir PATH     read under PATH instead of the app's config location
`
	if stdout, _, _ := run("status", "--help"); stdout != want {
		t.Errorf("status --help = %q", stdout)
	}
}

func TestEveryFileWritingAppHasAnAdapter(t *testing.T) {
	for _, name := range appNames {
		if _, ok := apps[name]; !ok && name != "slack" {
			t.Errorf("%s has no registered adapter", name)
		}
	}
}
