package statusline

import (
	"os"
	"strings"
)

// buildWorkspaceLine is line 3: the location, the branch, the PR badge, the
// ticket link, the change stats, and the sync age.
func buildWorkspaceLine(in *payload, columns int) string {
	git := readGit(in.Workspace.CurrentDir, columns)
	return joinSegments(buildLocation(in, columns), git.branch, buildPRBadge(in), git.ticket, git.stats, git.sync)
}

// buildLocation is the directory, with $HOME shown as ~, or a [wt:name] tag in
// its place inside a worktree.
func buildLocation(in *payload, columns int) string {
	if name := in.worktreeName(); name != "" {
		return paint(orange, "[wt:"+name+"]")
	}
	return fitColumns(collapseHome(in.Workspace.CurrentDir), columns, 3, 20)
}

// collapseHome replaces a leading $HOME with ~, as bash ${cwd/#$HOME/~} did.
func collapseHome(path string) string {
	home := os.Getenv("HOME")
	if home != "" && strings.HasPrefix(path, home) {
		return "~" + path[len(home):]
	}
	return path
}

// buildPRBadge is "PR #N (state)", a link when Claude Code sent a URL. Claude
// Code sends pr only while the branch has an open PR; review_state can be
// absent on its own.
func buildPRBadge(in *payload) string {
	pr := in.PR
	if pr.Number == nil {
		return ""
	}
	text := "PR #" + pr.Number.String()
	if pr.URL != "" {
		text = hyperlink(pr.URL, text)
	}
	s := paint(linkBlue, text)
	if pr.ReviewState != "" {
		s += " " + paint(reviewStateColor(pr.ReviewState), "("+pr.ReviewState+")")
	}
	return s
}

func reviewStateColor(state string) string {
	switch state {
	case "approved":
		return mutedGreen
	case "changes_requested":
		return mutedRed
	case "draft":
		return lightGrey
	}
	return yellow
}
