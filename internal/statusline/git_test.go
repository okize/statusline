package statusline

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A commit dated in the future must not produce a negative age.
func TestSyncAgeFutureCommit(t *testing.T) {
	repo := filepath.Join(t.TempDir(), "future-repo")
	gitInit(t, repo)
	future := time.Now().Add(24 * time.Hour).Unix()
	dateEnv := fmt.Sprintf("%d +0000", future)
	gitCommit(t, repo, "future commit", []string{
		"GIT_AUTHOR_DATE=" + dateEnv,
		"GIT_COMMITTER_DATE=" + dateEnv,
	})
	sync := readGit(repo, 0).sync
	assertNotContains(t, "future-dated commit does not render negative sync age", sync, "synced -")
	assertContains(t, "future-dated commit clamps to 0s ago", sync, "synced 0s ago")
}

// Sync-age minute/hour/day buckets and the >= 1 day yellow escalation.
func TestSyncAgeBuckets(t *testing.T) {
	cases := []struct {
		ago    time.Duration
		want   string
		yellow bool
	}{
		{5 * time.Minute, "synced 5m ago", false},
		{3 * time.Hour, "synced 3h ago", false},
		{50 * time.Hour, "synced 2d ago", true},
	}
	for _, c := range cases {
		repo := filepath.Join(t.TempDir(), "r")
		gitInit(t, repo)
		d := time.Now().Add(-c.ago).Unix()
		env := fmt.Sprintf("%d +0000", d)
		gitCommit(t, repo, "c", []string{"GIT_AUTHOR_DATE=" + env, "GIT_COMMITTER_DATE=" + env})
		sync := readGit(repo, 0).sync
		assertContains(t, c.want, sync, c.want)
		if c.yellow {
			assertContains(t, "stale commit (>= 1 day) is yellow", sync, yellow+"synced")
		} else {
			assertContains(t, "recent commit is light grey", sync, lightGrey+"synced")
		}
	}
}

func TestAheadBehind(t *testing.T) {
	base := t.TempDir()
	origin := filepath.Join(base, "origin.git")
	clone := filepath.Join(base, "clone")
	clone2 := filepath.Join(base, "clone2")

	gitRun(t, "", nil, "init", "-q", "--bare", "-b", "main", origin)
	gitRun(t, "", nil, "clone", "-q", origin, clone)
	gitRun(t, clone, nil, "symbolic-ref", "HEAD", "refs/heads/main")
	gitCommit(t, clone, "base", nil)
	gitRun(t, clone, nil, "push", "-q", "-u", "origin", "main")

	out := gitLines(clone, 0)
	assertNotContains(t, "in-sync branch shows no ahead marker", out, "↑")
	assertNotContains(t, "in-sync branch shows no behind marker", out, "↓")
	assertNotContains(t, "no Upstream label", out, "Upstream")
	assertNotContains(t, "no ticket link for a branch without a ticket id", out, "Shortcut:")

	gitCommit(t, clone, "local work", nil)
	out = stripANSI(gitLines(clone, 0))
	assertContains(t, "unpushed commit shows ahead count after branch name", out, "main ↑1 •")
	assertNotContains(t, "no behind marker when only ahead", out, "↓")

	gitRun(t, "", nil, "clone", "-q", origin, clone2)
	gitCommit(t, clone2, "remote work", nil)
	gitRun(t, clone2, nil, "push", "-q", "origin", "main")
	gitRun(t, clone, nil, "fetch", "-q", "origin")
	out = stripANSI(gitLines(clone, 0))
	assertContains(t, "diverged branch shows both counts after branch name", out, "main ↑1 ↓1 •")
}

// Insertion/deletion counts in the change-stats segment.
func TestChangeStatsCounts(t *testing.T) {
	repo := filepath.Join(t.TempDir(), "r")
	gitInit(t, repo)
	gitCommit(t, repo, "base", nil)

	// Commit a tracked file (1 line), leaving a clean tree.
	if err := os.WriteFile(filepath.Join(repo, "t.txt"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, repo, nil, "add", "t.txt")
	gitCommit(t, repo, "add t", nil)

	// Stage a new file (+2) and modify the tracked file unstaged (+2).
	if err := os.WriteFile(filepath.Join(repo, "s.txt"), []byte("a\nb\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, repo, nil, "add", "s.txt")
	if err := os.WriteFile(filepath.Join(repo, "t.txt"), []byte("x\ny\nz\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	s := stripANSI(readGit(repo, 0).stats)
	assertContains(t, "staged insertion count", s, "Staged:  1 • (+2/-0)")
	assertContains(t, "unstaged insertion count", s, "Unstaged:  1 • (+2/-0)")
}

// No git segment embeds a newline, so each line of the block stays one line.
// A non-repo yields the notice and an empty second subcommand line.
func TestTwoLineContract(t *testing.T) {
	base := t.TempDir()
	origin := filepath.Join(base, "origin.git")
	clone := filepath.Join(base, "clone")
	gitRun(t, "", nil, "init", "-q", "--bare", "-b", "main", origin)
	gitRun(t, "", nil, "clone", "-q", origin, clone)
	gitRun(t, clone, nil, "symbolic-ref", "HEAD", "refs/heads/main")
	gitCommit(t, clone, "base", nil)
	gitRun(t, clone, nil, "push", "-q", "-u", "origin", "main")

	g := readGit(clone, 60)
	assertNotContains(t, "git branch segment must not embed a newline", g.branch, "\n")
	assertNotContains(t, "git stats segment must not embed a newline", g.stats, "\n")
	assertNotContains(t, "git sync segment must not embed a newline", g.sync, "\n")

	nl1, nl2 := RenderGit(t.TempDir(), 0)
	assertEqual(t, "non-repo line 1 is the not-a-git-repo notice", nl1, "not a git repo")
	assertEqual(t, "non-repo line 2 is empty", nl2, "")
}

func TestBranchTruncation(t *testing.T) {
	repo := filepath.Join(t.TempDir(), "repo")
	gitInit(t, repo)
	gitCommit(t, repo, "base", nil)
	longBranch := "feature/very-long-branch-name-for-truncation-testing"
	gitRun(t, repo, nil, "checkout", "-q", "-b", longBranch)

	l1 := readGit(repo, 60).branch
	assertContains(t, "long branch truncated when COLUMNS set", l1, "…")
	assertNotContains(t, "full branch absent when COLUMNS set", l1, longBranch)

	l1 = readGit(repo, 0).branch
	assertContains(t, "full branch shown when COLUMNS unset", l1, longBranch)
}

func TestGitLinesOutsideRepo(t *testing.T) {
	g := readGit(t.TempDir(), 0)
	assertEqual(t, "non-repo branch segment", g.branch, "not a git repo")
	assertEqual(t, "non-repo stats segment is empty", g.stats, "")
	assertEqual(t, "non-repo sync segment is empty", g.sync, "")

	g = readGit("", 0)
	assertEqual(t, "empty cwd branch segment", g.branch, "not a git repo")
	assertEqual(t, "empty cwd stats segment is empty", g.stats, "")
	assertEqual(t, "empty cwd sync segment is empty", g.sync, "")
}
