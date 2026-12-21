package statusline

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestLocation(t *testing.T) {
	t.Setenv("HOME", "/home/tester")
	cases := map[string]struct{ payload, want string }{
		"directory":                               {`{"workspace": {"current_dir": "/opt/project"}}`, "/opt/project"},
		"home shows as ~":                         {`{"workspace": {"current_dir": "/home/tester/src/project"}}`, "~/src/project"},
		"linked worktree":                         {`{"workspace": {"current_dir": "/opt/project", "git_worktree": "feature-xyz"}}`, "[wt:feature-xyz]"},
		"--worktree session":                      {`{"workspace": {"current_dir": "/opt/project"}, "worktree": {"name": "my-feature"}}`, "[wt:my-feature]"},
		"session name wins":                       {`{"workspace": {"current_dir": "/opt/project", "git_worktree": "linked"}, "worktree": {"name": "my-feature"}}`, "[wt:my-feature]"},
		"empty session name wins, as jq's // did": {`{"workspace": {"current_dir": "/opt/project", "git_worktree": "linked"}, "worktree": {"name": ""}}`, "/opt/project"},
	}
	for name, c := range cases {
		assertEqual(t, name, plainLines(t, render(t, c.payload))[2], c.want+" • not a git repo")
	}

	t.Setenv("HOME", "")
	assertEqual(t, "no HOME, no ~", plainLines(t, render(t, dirPayload("/opt/project")))[2], "/opt/project • not a git repo")
}

// The directory gets a third of the width, never fewer than 20 runes.
func TestLocationTruncation(t *testing.T) {
	dir := dirPayload("/Volumes/aaaa/bbbb/cccc/dddd/eeee/ffff")
	cases := map[int]string{
		0:   "/Volumes/aaaa/bbbb/cccc/dddd/eeee/ffff",
		120: "/Volumes/aaaa/bbbb/cccc/dddd/eeee/ffff",
		90:  "/Volumes/aaaa/b…dddd/eeee/ffff",
		60:  "/Volumes/a…eeee/ffff",
		30:  "/Volumes/a…eeee/ffff",
	}
	for columns, want := range cases {
		assertEqual(t, "columns "+strconv.Itoa(columns), plainLines(t, renderAt(t, columns, dir))[2], want+" • not a git repo")
	}

	// 40 characters, 79 bytes: the limit counts characters, as bash did.
	wide := "/" + strings.Repeat("é", 39)
	assertEqual(t, "fits at 40", plainLines(t, renderAt(t, 120, dirPayload(wide)))[2], wide+" • not a git repo")
	assertEqual(t, "cut at 20", plainLines(t, renderAt(t, 60, dirPayload(wide)))[2],
		"/"+strings.Repeat("é", 9)+"…"+strings.Repeat("é", 9)+" • not a git repo")
}

func TestPRBadge(t *testing.T) {
	cases := map[string]struct{ pr, want string }{
		"number and state": {`{"number": 123, "url": "https://x/pull/123", "review_state": "approved"}`, "PR #123 (approved)"},
		"no review state":  {`{"number": 7, "url": "https://x/pull/7"}`, "PR #7"},
		"no PR":            {`null`, ""},
	}
	for name, c := range cases {
		want := "not a git repo"
		if c.want != "" {
			want += " • " + c.want
		}
		assertEqual(t, name, plainLines(t, render(t, `{"pr": `+c.pr+`}`))[2], want)
	}

	assertContains(t, "the number links to the URL", render(t, `{"pr": {"number": 7, "url": "https://x/pull/7"}}`),
		"\x1b[94m\x1b]8;;https://x/pull/7\aPR #7\x1b]8;;\a\x1b[0m")
	assertContains(t, "no URL, no link", render(t, `{"pr": {"number": 7}}`), "\x1b[94mPR #7\x1b[0m")

	for state, color := range map[string]string{"approved": mutedGreen, "changes_requested": mutedRed, "draft": lightGrey, "pending": yellow} {
		assertContains(t, state, render(t, `{"pr": {"number": 5, "review_state": "`+state+`"}}`), color+"("+state+")")
	}
}

// The PR badge sits between the branch and the ticket link; the sync age ends
// the line.
func TestWorkspaceLineOrder(t *testing.T) {
	t.Setenv("HOME", "/home/tester")
	t.Setenv("STATUSLINE_SHORTCUT_ORG", "acme")
	repo := newRepo(t)
	gitRun(t, repo, "checkout", "-q", "-b", "sc-1")
	writeFile(t, filepath.Join(repo, "untracked.txt"), "dirty\n")

	got := plainLines(t, render(t, dirPayload(repo), `{"pr": {"number": 9, "review_state": "pending"}}`))[2]
	assertEqual(t, "segment order", got, repo+" • sc-1 • PR #9 (pending) • Shortcut:  sc-1 • Unstaged:  1 • (+0/-0) • synced 0s ago")
}
