package statusline

import "testing"

func TestTicketLink(t *testing.T) {
	repo := newRepo(t)
	gitRun(t, repo, "checkout", "-q", "-b", "feature/sc-54321-a-long-description-of-the-work")

	t.Setenv("STATUSLINE_SHORTCUT_ORG", "acme")
	assertEqual(t, "the displayed branch is cut", stripANSI(gitLine(t, repo, 60, 0)), "feature…he-work • synced 0s ago")
	assertEqual(t, "the story comes from the full branch", stripANSI(gitLine(t, repo, 60, 1)), "Shortcut:  sc-54321 • No pending changes")
	assertContains(t, "the link is in the org", gitLine(t, repo, 60, 1),
		"\x1b]8;;https://app.shortcut.com/acme/story/54321\asc-54321\x1b]8;;\a")

	t.Setenv("STATUSLINE_SHORTCUT_ORG", "")
	assertEqual(t, "no org, no link", stripANSI(gitLine(t, repo, 0, 1)), "No pending changes")
}
