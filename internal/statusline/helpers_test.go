package statusline

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
	"time"
)

// --- assertions ---

func assertContains(t *testing.T, desc, haystack, needle string) {
	t.Helper()
	if !strings.Contains(haystack, needle) {
		t.Errorf("%s\n  expected to contain: %q\n  got: %q", desc, needle, haystack)
	}
}

func assertNotContains(t *testing.T, desc, haystack, needle string) {
	t.Helper()
	if strings.Contains(haystack, needle) {
		t.Errorf("%s\n  expected NOT to contain: %q\n  got: %q", desc, needle, haystack)
	}
}

func assertEqual(t *testing.T, desc, actual, expected string) {
	t.Helper()
	if actual != expected {
		t.Errorf("%s\n  expected: %q\n  got:      %q", desc, expected, actual)
	}
}

var sgrRE = regexp.MustCompile("\x1b\\[[0-9;]*m")

// stripANSI removes SGR color escapes (only \x1b[...m) so assertions can check
// text placement across color boundaries.
func stripANSI(s string) string { return sgrRE.ReplaceAllString(s, "") }

// --- rendering ---

// run renders the full status block for a JSON payload. columns 0 means
// COLUMNS is unset.
func run(t *testing.T, jsonStr string, columns int) string {
	t.Helper()
	out, err := Render([]byte(jsonStr), columns)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	return out
}

// renderLines renders the status block and returns its three content lines,
// for tests that assert which line a segment sits on.
func renderLines(t *testing.T, jsonStr string, columns int) []string {
	t.Helper()
	out := run(t, jsonStr, columns)
	return strings.Split(strings.Trim(out, "\n"), "\n")
}

// gitLines renders the two git subcommand lines joined with a newline, so one
// contains-check can span both.
func gitLines(cwd string, columns int) string {
	l1, l2 := RenderGit(cwd, columns)
	return l1 + "\n" + l2
}

// pinLocalUTC forces time.Local to UTC for the duration of a test so anything
// rendered in the local zone is timezone-independent. t.Setenv("TZ", ...) is not
// enough — the time package resolves time.Local once, at first use.
func pinLocalUTC(t *testing.T) {
	t.Helper()
	saved := time.Local
	time.Local = time.UTC
	t.Cleanup(func() { time.Local = saved })
}

// 1788000000 is 2026-08-29T10:40:00Z.
const testResetEpoch = 1788000000

// --- git fixtures ---

func gitRun(t *testing.T, dir string, env []string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	if env != nil {
		cmd.Env = append(os.Environ(), env...)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func gitInit(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	gitRun(t, dir, nil, "init", "-q")
}

// gitCommit commits with a fixed identity, so it does not depend on the
// machine's git config. env may carry GIT_AUTHOR_DATE / GIT_COMMITTER_DATE for
// dated commits.
func gitCommit(t *testing.T, dir, msg string, env []string) {
	t.Helper()
	gitRun(t, dir, env,
		"-c", "user.name=test", "-c", "user.email=test@test",
		"commit", "-q", "--allow-empty", "-m", msg)
}

// --- payloads shared by several test files ---

func contextPayload(cwd string, pct int) string {
	return fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"context_window":{"context_window_size":200000,"used_percentage":%d,"current_usage":{"input_tokens":1000,"cache_creation_input_tokens":0,"cache_read_input_tokens":0,"output_tokens":10}}}`, cwd, pct)
}

func uninitPayload(cwd string) string {
	return fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"context_window":{"context_window_size":200000,"used_percentage":0}}`, cwd)
}

func cachePayload(cwd string) string {
	return fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"context_window":{"context_window_size":200000,"used_percentage":50,"current_usage":{"input_tokens":1000,"cache_creation_input_tokens":9000,"cache_read_input_tokens":90000,"output_tokens":10}}}`, cwd)
}

func costPayload(cwd string, cost float64) string {
	return fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"context_window":{"context_window_size":200000,"used_percentage":50,"current_usage":{"input_tokens":1000,"cache_creation_input_tokens":9000,"cache_read_input_tokens":90000,"output_tokens":10}},"cost":{"total_cost_usd":%g}}`, cwd, cost)
}

// layoutPayload carries usage, both rate-limit windows (with reset times), an
// effort level, a cold prompt cache, a session cost and time, and a PR, so a
// single render exercises every segment the three-line layout places.
func layoutPayload(cwd string) string {
	return fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"context_window":{"context_window_size":200000,"used_percentage":50,"current_usage":{"input_tokens":1000,"cache_creation_input_tokens":9000,"cache_read_input_tokens":90000,"output_tokens":613}},"rate_limits":{"five_hour":{"used_percentage":24,"resets_at":1788000000},"seven_day":{"used_percentage":41,"resets_at":1788400000}},"effort":{"level":"medium"},"prompt_cache":{"warm":false,"caching_observed":true,"expires_at":null},"cost":{"total_cost_usd":13.23,"total_duration_ms":4320000},"pr":{"number":1234,"url":"https://github.com/okize/statusline/pull/1234","review_state":"pending"}}`, cwd)
}
