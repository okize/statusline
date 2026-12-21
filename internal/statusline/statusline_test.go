package statusline

import "testing"

const bar = "■■■■■■■■■■■■■■■■■■■■"

// The three-line contract, with every segment present.
func TestLineLayout(t *testing.T) {
	l := plainLines(t, render(t, `{
	  "workspace": {"current_dir": "/nonexistent/project"},
	  "effort": {"level": "medium"},
	  "fast_mode": true,
	  "rate_limits": {"five_hour": {"used_percentage": 24, "resets_at": 1788000000},
	                  "seven_day": {"used_percentage": 41, "resets_at": 1788400000}},
	  "context_window": {"current_usage": {"output_tokens": 613}},
	  "prompt_cache": {"warm": false, "caching_observed": true, "expires_at": null},
	  "cost": {"total_cost_usd": 13.23, "total_duration_ms": 4320000,
	           "total_lines_added": 156, "total_lines_removed": 23},
	  "pr": {"number": 1234, "url": "https://github.com/okize/statusline/pull/1234", "review_state": "pending"}
	}`))

	assertEqual(t, "model line", l[0], "Test [medium] [fast] • 24% 5h [10:40 AM] • 41% 7d [9/3/26 1:46 AM] • $13.23")
	assertEqual(t, "usage line", l[1], bar+" [50%] [cache cold] • 1h 12m • (+156 −23) • [90% / 613]")
	assertEqual(t, "workspace line", l[2], "/nonexistent/project • not a git repo • PR #1234 (pending)")
}

// With no optional data each line keeps only the segments that are never
// omitted, and no separator dangles.
func TestLineLayoutMinimal(t *testing.T) {
	l := plainLines(t, render(t))
	assertEqual(t, "model line", l[0], "Test")
	assertEqual(t, "usage line", l[1], bar+" [50%] • [90% / 10]")
	assertEqual(t, "workspace line", l[2], "not a git repo")
}

// Before the first API call placeholders hold the places data will fill.
func TestLineLayoutSkeleton(t *testing.T) {
	l := plainLines(t, render(t, noUsage))
	assertEqual(t, "model line", l[0], "Test • --% 5h • --% 7d")
	assertEqual(t, "usage line", l[1], bar+" [--%] • [--% / --]")
}

func TestRenderRejectsMalformedJSON(t *testing.T) {
	if _, err := Render([]byte(`{"model":`), 0); err == nil {
		t.Error("Render should return an error on malformed JSON, so main prints nothing")
	}
}

// The git subcommand keeps the sync age next to the branch, unlike the
// workspace line.
func TestRenderGit(t *testing.T) {
	assertEqual(t, "repository", stripANSI(RenderGit(newRepo(t), 0)), "main • synced 0s ago\nNo pending changes\n")
	assertEqual(t, "not a repository", RenderGit(t.TempDir(), 0), "not a git repo\n\n")
	assertEqual(t, "no directory", RenderGit("", 0), "not a git repo\n\n")

	empty := t.TempDir()
	gitRun(t, empty, "init", "-q")
	assertEqual(t, "repository with no commits", stripANSI(RenderGit(empty, 0)), "no commits\nNo pending changes\n")
}
