package statusline

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestMain renders every timestamp in UTC, so expected clock times are
// literal. Setting TZ is not enough: the time package resolves time.Local once,
// at first use. Git ignores the machine's config, so a global commit.gpgsign
// or status setting cannot change a fixture.
func TestMain(m *testing.M) {
	time.Local = time.UTC
	_ = os.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	_ = os.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	os.Exit(m.Run())
}

// 1788000000 is 2026-08-29T10:40:00Z.
const testEpoch = 1788000000

func assertContains(t *testing.T, desc, haystack, needle string) {
	t.Helper()
	if !strings.Contains(haystack, needle) {
		t.Errorf("%s\n  expected to contain: %q\n  got: %q", desc, needle, haystack)
	}
}

func assertEqual(t *testing.T, desc, actual, expected string) {
	t.Helper()
	if actual != expected {
		t.Errorf("%s\n  expected: %q\n  got:      %q", desc, expected, actual)
	}
}

// escapeRE matches SGR color codes and the two halves of an OSC 8 link.
var escapeRE = regexp.MustCompile("\x1b\\[[0-9;]*m|\x1b\\]8;;[^\a]*\a")

func stripANSI(s string) string { return escapeRE.ReplaceAllString(s, "") }

// --- payloads ---

// basePayload has usage reported at 50%, nine tenths of it read from the
// cache. It has no current_dir, so the workspace line runs no git.
const basePayload = `{
  "model": {"display_name": "Test"},
  "context_window": {
    "context_window_size": 200000,
    "used_percentage": 50,
    "current_usage": {"input_tokens": 1000, "cache_creation_input_tokens": 9000,
                      "cache_read_input_tokens": 90000, "output_tokens": 10}
  }
}`

// noUsage is the payload before the first API call, and again after /compact.
const noUsage = `{"context_window": {"used_percentage": null, "current_usage": null}}`

// payloadWith merges each override, a JSON object, over basePayload. Objects
// merge key by key; any other value, null included, replaces. Numbers keep
// their literal text, so an override can send 200000.0.
func payloadWith(t *testing.T, overrides ...string) string {
	t.Helper()
	merged := decodeObject(t, basePayload)
	for _, o := range overrides {
		mergeObjects(merged, decodeObject(t, o))
	}
	out, err := json.Marshal(merged)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func decodeObject(t *testing.T, s string) map[string]any {
	t.Helper()
	d := json.NewDecoder(strings.NewReader(s))
	d.UseNumber()
	var m map[string]any
	if err := d.Decode(&m); err != nil || d.More() {
		t.Fatalf("test payload is not one JSON object: %s (%v)", s, err)
	}
	return m
}

func mergeObjects(dst, src map[string]any) {
	for k, v := range src {
		from, ok1 := v.(map[string]any)
		into, ok2 := dst[k].(map[string]any)
		if ok1 && ok2 {
			mergeObjects(into, from)
		} else {
			dst[k] = v
		}
	}
}

func dirPayload(dir string) string {
	return fmt.Sprintf(`{"workspace": {"current_dir": %q}}`, dir)
}

// --- rendering ---

func renderAt(t *testing.T, columns int, overrides ...string) string {
	t.Helper()
	out, err := Render([]byte(payloadWith(t, overrides...)), columns)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	return out
}

func render(t *testing.T, overrides ...string) string {
	t.Helper()
	return renderAt(t, 0, overrides...)
}

// lines splits a block into its model, usage and workspace lines.
func lines(t *testing.T, block string) []string {
	t.Helper()
	l := strings.Split(strings.TrimPrefix(block, "\n"), "\n")
	if len(l) != 4 || l[3] != "" {
		t.Fatalf("block is not a blank line plus three lines: %q", block)
	}
	return l[:3]
}

func plainLines(t *testing.T, block string) []string {
	t.Helper()
	return lines(t, stripANSI(block))
}

// --- git fixtures ---

func gitRun(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// gitCommit commits as of ago before now. Each message is unique: two empty
// commits on one parent with the same date and message are the same commit.
func gitCommit(t *testing.T, dir string, ago time.Duration) {
	t.Helper()
	date := fmt.Sprintf("%d +0000", time.Now().Add(-ago).Unix())
	cmd := exec.Command("git", "-c", "user.name=test", "-c", "user.email=test@test",
		"commit", "-q", "--allow-empty", "-m", strconv.FormatInt(time.Now().UnixNano(), 10))
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+date, "GIT_COMMITTER_DATE="+date)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v\n%s", err, out)
	}
}

// newRepo is a repository on main with one commit, dated an hour ahead so the
// sync age always clamps to "synced 0s ago".
func newRepo(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "repo")
	gitRun(t, "", "init", "-q", "-b", "main", dir)
	gitCommit(t, dir, -time.Hour)
	return dir
}

// newClone is like newRepo, but cloned from a bare origin, with main tracking
// origin/main.
func newClone(t *testing.T) (clone, origin string) {
	t.Helper()
	base := t.TempDir()
	origin = filepath.Join(base, "origin.git")
	clone = filepath.Join(base, "clone")
	gitRun(t, "", "init", "-q", "--bare", "-b", "main", origin)
	gitRun(t, "", "clone", "-q", origin, clone)
	gitRun(t, clone, "symbolic-ref", "HEAD", "refs/heads/main")
	gitCommit(t, clone, -time.Hour)
	gitRun(t, clone, "push", "-q", "-u", "origin", "main")
	return clone, origin
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
