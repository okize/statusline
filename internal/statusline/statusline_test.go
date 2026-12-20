package statusline

import (
	"fmt"
	"path/filepath"
	"testing"
)

// Render and RenderGit are the exported API main calls. A malformed payload
// must return an error, so main prints nothing rather than a broken line.
func TestExportedAPI(t *testing.T) {
	tmp := t.TempDir()

	out, err := Render([]byte(contextPayload(tmp, 10)), 0)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	assertContains(t, "Render produces the model line", out, "Test")
	assertContains(t, "Render output starts with a blank line", out[:1], "\n")

	if _, err := Render([]byte(`{"model":`), 0); err == nil {
		t.Error("Render should return an error on malformed JSON")
	}

	repo := filepath.Join(t.TempDir(), "r")
	gitInit(t, repo)
	gitCommit(t, repo, "base", nil)
	l1, l2 := RenderGit(repo, 0)
	assertContains(t, "RenderGit line 1 has the branch and sync age", l1, "synced")
	assertEqual(t, "RenderGit line 2 is empty on a clean tree", stripANSI(l2), "No pending changes")
}

// The three-line contract: line 1 is model + effort + rate-limit windows +
// cost, line 2 is the context bar + cache badge + time + cache/out, line 3 is
// location + git + PR/stats.
func TestLineLayout(t *testing.T) {
	tmp := t.TempDir()
	lines := renderLines(t, layoutPayload(tmp), 0)

	if len(lines) != 3 {
		t.Fatalf("expected 3 content lines, got %d: %q", len(lines), lines)
	}
	line1, line2, line3 := stripANSI(lines[0]), stripANSI(lines[1]), stripANSI(lines[2])

	assertContains(t, "rate windows follow the effort badge on line 1", line1, "Test [medium] • 24% 5h [")
	assertContains(t, "7d window sits on line 1", line1, "41% 7d [")
	assertContains(t, "cost ends line 1", line1+"\n", "] • $13.23\n")
	assertNotContains(t, "context bar leaves line 1", line1, "■")

	assertContains(t, "line 2 leads with the context bar and cache badge", line2,
		"■■■■■■■■■■■■■■■■■■■■ [50%] [cache cold] • 1h 12m • [90% / 613]")
	assertNotContains(t, "rate limits leave line 2", line2, "5h")
	assertNotContains(t, "cost leaves line 2", line2, "$")

	assertContains(t, "line 3 keeps the location", line3, tmp)
	assertContains(t, "git line merges into line 3", line3, "not a git repo")
	assertContains(t, "PR badge merges into line 3", line3, "PR #1234")

	for i, line := range []string{line1, line2, line3} {
		assertNotContains(t, fmt.Sprintf("line %d separates with bullets, not pipes", i+1), line, "|")
	}
}

// With no rate-limit or cost data (API-key users, before the first cost
// figure) line 1 is the model alone, with no dangling bullet.
func TestLineLayoutWithoutRateLimits(t *testing.T) {
	tmp := t.TempDir()
	lines := renderLines(t, cachePayload(tmp), 0)

	assertEqual(t, "line 1 is the model only", stripANSI(lines[0]), "Test")
	assertEqual(t, "line 2 is the context bar and cache/out", stripANSI(lines[1]),
		"■■■■■■■■■■■■■■■■■■■■ [50%] • [90% / 10]")
}

// Before the first API call the skeleton keeps the same shape: placeholder
// windows on line 1, dim bar and placeholder cache/out on line 2.
func TestLineLayoutSkeleton(t *testing.T) {
	tmp := t.TempDir()
	lines := renderLines(t, uninitPayload(tmp), 0)

	line1, line2 := stripANSI(lines[0]), stripANSI(lines[1])
	assertEqual(t, "skeleton line 1 holds the rate placeholders", line1, "Test • --% 5h • --% 7d")
	assertEqual(t, "skeleton line 2 holds the bar and group placeholders", line2,
		"■■■■■■■■■■■■■■■■■■■■ [--%] • [--% / --]")
}

func TestPreFirstCallSkeleton(t *testing.T) {
	tmp := t.TempDir()
	out := stripANSI(run(t, uninitPayload(tmp), 0))
	assertContains(t, "skeleton shows 5h rate placeholder", out, "--% 5h")
	assertContains(t, "skeleton shows 7d rate placeholder", out, "--% 7d")
	assertContains(t, "skeleton shows context placeholder", out, "[--%]")
	assertNotContains(t, "skeleton drops the token fraction", out, "(--/")
	assertContains(t, "skeleton shows cache and out placeholders", out, "[--% / --]")
	assertNotContains(t, "skeleton does not show a zero out count", out, "/ 0]")
}

// The `statusline git <dir>` subcommand keeps its two-line shape, with the sync
// age still attached to the branch line.
func TestRenderGitSubcommandKeepsSyncOnBranchLine(t *testing.T) {
	repo := t.TempDir()
	gitInit(t, repo)
	gitCommit(t, repo, "base", nil)

	l1, l2 := RenderGit(repo, 0)
	assertContains(t, "subcommand line 1 keeps branch and sync together", stripANSI(l1), " • synced ")
	assertContains(t, "subcommand line 2 still carries the change stats", stripANSI(l2), "No pending changes")
}
