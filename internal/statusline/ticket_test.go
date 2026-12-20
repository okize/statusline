package statusline

import (
	"path/filepath"
	"testing"
)

// Shortcut detection must use the full branch name, not the truncated display,
// and build the link from the configured org.
func TestShortcutDetection(t *testing.T) {
	t.Setenv("STATUSLINE_SHORTCUT_ORG", "acme")
	repo := filepath.Join(t.TempDir(), "repo")
	gitInit(t, repo)
	gitCommit(t, repo, "base", nil)
	scBranch := "feature/sc-54321-very-long-description-of-the-work"
	gitRun(t, repo, nil, "checkout", "-q", "-b", scBranch)

	_, l2 := RenderGit(repo, 60)
	assertContains(t, "Shortcut link built from full branch when display truncated",
		l2, "app.shortcut.com/acme/story/54321")
}

// With no org configured, an sc- branch produces no ticket link.
func TestShortcutNoOrgNoLink(t *testing.T) {
	t.Setenv("STATUSLINE_SHORTCUT_ORG", "")
	repo := filepath.Join(t.TempDir(), "repo")
	gitInit(t, repo)
	gitCommit(t, repo, "base", nil)
	gitRun(t, repo, nil, "checkout", "-q", "-b", "feature/sc-54321-work")

	_, l2 := RenderGit(repo, 0)
	assertNotContains(t, "no Shortcut link when org unset", l2, "app.shortcut.com")
	assertContains(t, "clean repo shows no pending changes", l2, "No pending changes")
}
