package statusline

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCwdTruncation(t *testing.T) {
	longCwd := "/Volumes/test/some/extremely/long/path/to/a/deeply/nested/project/directory"
	payload := fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q}}`, longCwd)

	out := run(t, payload, 60)
	assertContains(t, "long cwd truncated when COLUMNS set", out, "…")
	assertNotContains(t, "full cwd absent when COLUMNS set", out, longCwd)

	out = run(t, payload, 0)
	assertContains(t, "full cwd shown when COLUMNS unset", out, longCwd)
}

// Narrow terminals hit the truncation floors (directory 20, branch 15) rather
// than COLUMNS/3 and COLUMNS/4.
func TestTruncationFloors(t *testing.T) {
	dir := "/Volumes/aaaa/bbbb/cccc/dddd/eeee/ffff"
	payload := fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q}}`, dir)

	// COLUMNS/3 would be 10; the floor of 20 must win.
	out := stripANSI(run(t, payload, 30))
	assertContains(t, "directory truncated at the floor of 20", out, truncateMiddle(dir, 20))
	assertNotContains(t, "not truncated at COLUMNS/3", out, truncateMiddle(dir, 10))

	repo := filepath.Join(t.TempDir(), "r")
	gitInit(t, repo)
	gitCommit(t, repo, "base", nil)
	branch := "mw/a-very-long-feature-branch-name"
	gitRun(t, repo, nil, "checkout", "-q", "-b", branch)

	// COLUMNS/4 would be 5; the floor of 15 must win.
	l1 := readGit(repo, 20).branch
	assertContains(t, "branch truncated at the floor of 15", stripANSI(l1), truncateMiddle(branch, 15))
	assertNotContains(t, "not truncated at COLUMNS/4", stripANSI(l1), truncateMiddle(branch, 5))
}

// $HOME collapses to ~ in the location.
func TestCollapseHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	proj := filepath.Join(home, "src", "project")
	payload := fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q}}`, proj)
	out := stripANSI(run(t, payload, 0))
	assertContains(t, "home prefix collapses to ~", out, "~/src/project")
	assertNotContains(t, "absolute home path not shown", out, home+"/src")

	assertEqual(t, "non-home path unchanged", collapseHome("/opt/elsewhere"), "/opt/elsewhere")
}

func TestWorktreeIndicator(t *testing.T) {
	tmp := t.TempDir()

	linked := fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q,"git_worktree":"feature-xyz"}}`, tmp)
	out := run(t, linked, 0)
	assertContains(t, "linked worktree shows tag from workspace.git_worktree", out, "wt:feature-xyz")
	assertNotContains(t, "worktree tag replaces the directory", out, tmp)

	session := fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"worktree":{"name":"my-feature","path":%q}}`, tmp, tmp)
	out = run(t, session, 0)
	assertContains(t, "--worktree session shows tag from worktree.name", out, "wt:my-feature")
	assertNotContains(t, "worktree tag replaces the directory in --worktree session", out, tmp)

	noWT := fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q}}`, tmp)
	out = run(t, noWT, 0)
	assertNotContains(t, "no worktree tag outside a worktree", out, "wt:")
}

func TestPRBadge(t *testing.T) {
	tmp := t.TempDir()

	prPayload := fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"pr":{"number":123,"url":"https://github.com/okize/statusline/pull/123","review_state":"approved"}}`, tmp)
	out := run(t, prPayload, 0)
	assertContains(t, "PR badge shows number", out, "PR #123")
	assertContains(t, "PR badge shows review state", out, "(approved)")
	assertContains(t, "PR badge embeds link url", out, "pull/123")

	noState := fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"pr":{"number":7,"url":"https://github.com/okize/statusline/pull/7"}}`, tmp)
	out = run(t, noState, 0)
	assertContains(t, "PR badge renders without review_state", out, "PR #7")
	assertNotContains(t, "no empty parens when review_state absent", out, "()")

	noPR := fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q}}`, tmp)
	out = run(t, noPR, 0)
	assertNotContains(t, "no PR badge when pr absent", out, "PR #")
}

func TestPRBadgeReviewStates(t *testing.T) {
	tmp := t.TempDir()
	badge := func(state string) string {
		p := fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"pr":{"number":5,"review_state":%q}}`, tmp, state)
		return run(t, p, 0)
	}
	assertContains(t, "approved is muted green", badge("approved"), mutedGreen+"(approved)")
	assertContains(t, "changes_requested is muted red", badge("changes_requested"), mutedRed+"(changes_requested)")
	assertContains(t, "draft is light grey", badge("draft"), lightGrey+"(draft)")
	assertContains(t, "unknown state falls back to yellow", badge("pending"), yellow+"(pending)")
}

// PR badge joins with git stats when both are present (dirty repo cwd).
func TestPRBadgeWithGitStats(t *testing.T) {
	base := t.TempDir()
	origin := filepath.Join(base, "origin.git")
	clone := filepath.Join(base, "clone")
	gitRun(t, "", nil, "init", "-q", "--bare", "-b", "main", origin)
	gitRun(t, "", nil, "clone", "-q", origin, clone)
	gitRun(t, clone, nil, "symbolic-ref", "HEAD", "refs/heads/main")
	gitCommit(t, clone, "base", nil)
	gitRun(t, clone, nil, "push", "-q", "-u", "origin", "main")
	if err := os.WriteFile(filepath.Join(clone, "untracked.txt"), []byte("dirty\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	payload := fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"pr":{"number":9,"url":"https://github.com/okize/statusline/pull/9","review_state":"pending"}}`, clone)
	out := run(t, payload, 0)
	assertContains(t, "PR badge present alongside git stats", out, "PR #9")
	assertContains(t, "git stats present alongside PR badge", out, "Unstaged:")
}

// Line 3 orders its segments location, branch, PR, change stats, sync age —
// the sync age trails the line rather than riding along with the branch.
func TestLocationLineSegmentOrder(t *testing.T) {
	base := t.TempDir()
	origin := filepath.Join(base, "origin.git")
	clone := filepath.Join(base, "clone")
	gitRun(t, "", nil, "init", "-q", "--bare", "-b", "main", origin)
	gitRun(t, "", nil, "clone", "-q", origin, clone)
	gitRun(t, clone, nil, "symbolic-ref", "HEAD", "refs/heads/main")
	gitCommit(t, clone, "base", nil)
	gitRun(t, clone, nil, "push", "-q", "-u", "origin", "main")
	if err := os.WriteFile(filepath.Join(clone, "untracked.txt"), []byte("dirty\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	payload := fmt.Sprintf(`{"model":{"display_name":"Test"},"workspace":{"current_dir":%q},"pr":{"number":9,"url":"https://github.com/okize/statusline/pull/9","review_state":"pending"}}`, clone)
	lines := renderLines(t, payload, 0)
	line3 := stripANSI(lines[len(lines)-1])

	branchAt := strings.Index(line3, "main")
	prAt := strings.Index(line3, "PR #9")
	statsAt := strings.Index(line3, "Unstaged:")
	syncAt := strings.Index(line3, "synced ")
	for name, idx := range map[string]int{"branch": branchAt, "PR badge": prAt, "stats": statsAt, "sync age": syncAt} {
		if idx < 0 {
			t.Fatalf("%s missing from line 3: %q", name, line3)
		}
	}

	if branchAt >= prAt || prAt >= statsAt || statsAt >= syncAt {
		t.Errorf("expected order branch < PR < stats < sync on line 3, got %q", line3)
	}
	assertNotContains(t, "sync age no longer trails the branch", line3, "main • synced")
}
