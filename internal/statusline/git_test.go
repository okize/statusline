package statusline

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// gitLine returns line n (0 or 1) of the git subcommand's output.
func gitLine(t *testing.T, repo string, columns, n int) string {
	t.Helper()
	return strings.Split(RenderGit(repo, columns), "\n")[n]
}

func TestSyncAge(t *testing.T) {
	cases := []struct {
		ago   time.Duration
		want  string
		color string
	}{
		{-24 * time.Hour, "synced 0s ago", lightGrey}, // commit dated ahead of the clock
		{5 * time.Minute, "synced 5m ago", lightGrey},
		{3 * time.Hour, "synced 3h ago", lightGrey},
		{50 * time.Hour, "synced 2d ago", yellow},
	}
	for _, c := range cases {
		repo := filepath.Join(t.TempDir(), "repo")
		gitRun(t, "", "init", "-q", "-b", "main", repo)
		gitCommit(t, repo, c.ago)
		assertEqual(t, c.want, gitLine(t, repo, 0, 0), "main • "+c.color+c.want+reset)
	}
}

func TestAheadBehind(t *testing.T) {
	clone, origin := newClone(t)
	branch := func() string { return stripANSI(gitLine(t, clone, 0, 0)) }
	assertEqual(t, "in sync", branch(), "main • synced 0s ago")

	gitCommit(t, clone, -time.Hour)
	assertEqual(t, "ahead", branch(), "main ↑1 • synced 0s ago")

	other := filepath.Join(t.TempDir(), "other")
	gitRun(t, "", "clone", "-q", origin, other)
	gitCommit(t, other, -time.Hour)
	gitRun(t, other, "push", "-q", "origin", "main")
	gitRun(t, clone, "fetch", "-q", "origin")
	assertEqual(t, "diverged", branch(), "main ↑1 ↓1 • synced 0s ago")
	assertContains(t, "green ahead, red behind", gitLine(t, clone, 0, 0), "main "+mutedGreen+"↑1"+reset+" "+mutedRed+"↓1"+reset)

	gitRun(t, clone, "checkout", "-q", "--detach")
	assertEqual(t, "a detached HEAD has no upstream", branch(), "HEAD • synced 0s ago")
}

func TestChangeStats(t *testing.T) {
	repo := newRepo(t)
	writeFile(t, filepath.Join(repo, "t.txt"), "x\n")
	gitRun(t, repo, "add", "t.txt")
	gitCommit(t, repo, -time.Hour)

	writeFile(t, filepath.Join(repo, "s.txt"), "a\nb\n")
	gitRun(t, repo, "add", "s.txt")
	writeFile(t, filepath.Join(repo, "t.txt"), "y\nz\n")
	writeFile(t, filepath.Join(repo, "u.txt"), "untracked counts as unstaged\n")

	stats := gitLine(t, repo, 0, 1)
	assertEqual(t, "both sides", stripANSI(stats), "Staged:  1 • (+2/-0) • Unstaged:  2 • (+2/-1)")
	assertContains(t, "grey count, green insertions, red deletions", stats,
		"Staged: \x1b[38;5;248m 1\x1b[0m • (\x1b[38;5;108m+2\x1b[0m/\x1b[38;5;167m-0\x1b[0m)")
}

// The branch gets a quarter of the width, never fewer than 15 runes.
func TestBranchTruncation(t *testing.T) {
	repo := newRepo(t)
	gitRun(t, repo, "checkout", "-q", "-b", "mw/a-very-long-feature-branch-name")
	cases := map[int]string{
		0:   "mw/a-very-long-feature-branch-name",
		100: "mw/a-very-lo…-branch-name",
		20:  "mw/a-ve…ch-name",
	}
	for columns, want := range cases {
		assertEqual(t, "columns "+strconv.Itoa(columns), stripANSI(gitLine(t, repo, columns, 0)), want+" • synced 0s ago")
	}
}
