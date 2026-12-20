package statusline

import (
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// gitSegments are the workspace-line segments read from the repository at a
// directory. Outside a repository, branch says so and the rest are empty.
type gitSegments struct {
	branch, ticket, stats, sync string
}

func readGit(cwd string, columns int) gitSegments {
	branch, ok := gitBranch(cwd)
	if !ok {
		return gitSegments{branch: "not a git repo"}
	}
	return gitSegments{
		// Only the displayed name is truncated; ticket detection needs all of it.
		branch: fitColumns(branch, columns, 4, 15) + gitAheadBehind(cwd),
		ticket: buildTicketLink(branch),
		stats:  gitChangeStats(cwd),
		sync:   gitSyncAge(cwd),
	}
}

// runGit runs `git --no-optional-locks -C cwd args...` and returns its stdout
// and whether it exited 0. --no-optional-locks keeps a status line refresh
// from racing the user's own git commands for the index lock.
func runGit(cwd string, args ...string) (string, bool) {
	full := append([]string{"--no-optional-locks", "-C", cwd}, args...)
	out, err := exec.Command("git", full...).Output()
	if err != nil {
		return "", false
	}
	return string(out), true
}

// gitBranch returns HEAD's branch name ("HEAD" when detached) and whether cwd
// is inside a repository at all.
func gitBranch(cwd string) (string, bool) {
	if cwd == "" { // git -C "" would read the process's own directory
		return "", false
	}
	if out, ok := runGit(cwd, "rev-parse", "--abbrev-ref", "HEAD"); ok {
		return strings.TrimSpace(out), true
	}
	// HEAD does not resolve in a repository with no commits yet.
	_, ok := runGit(cwd, "rev-parse", "--git-dir")
	return "", ok
}

// gitAheadBehind is " ↑N ↓M" against the upstream, each count only when
// non-zero. rev-list fails when there is no upstream, the upstream branch is
// gone, or HEAD is detached; nothing renders then.
func gitAheadBehind(cwd string) string {
	counts, ok := runGit(cwd, "rev-list", "--left-right", "--count", "@{u}...HEAD")
	fields := strings.Fields(counts)
	if !ok || len(fields) != 2 {
		return ""
	}
	behind, _ := strconv.Atoi(fields[0])
	ahead, _ := strconv.Atoi(fields[1])

	s := ""
	if ahead > 0 {
		s += " " + paint(mutedGreen, "↑"+strconv.Itoa(ahead))
	}
	if behind > 0 {
		s += " " + paint(mutedRed, "↓"+strconv.Itoa(behind))
	}
	return s
}

// gitSyncAge is how long ago HEAD was committed, yellow from one day on. A
// commit dated ahead of the clock reads as 0s, not a negative age.
func gitSyncAge(cwd string) string {
	out, _ := runGit(cwd, "log", "-1", "--format=%ct")
	commitTime, err := strconv.ParseInt(strings.TrimSpace(out), 10, 64)
	if err != nil {
		return paint(lightGrey, "no commits")
	}

	age := max(time.Now().Unix()-commitTime, 0)
	color, ago := lightGrey, ""
	switch {
	case age < 60:
		ago = strconv.FormatInt(age, 10) + "s"
	case age < 3600:
		ago = strconv.FormatInt(age/60, 10) + "m"
	case age < 86400:
		ago = strconv.FormatInt(age/3600, 10) + "h"
	default:
		color, ago = yellow, strconv.FormatInt(age/86400, 10)+"d"
	}
	return paint(color, "synced "+ago+" ago")
}

// gitChangeStats is "Staged:  N • (+I/-D) • Unstaged:  N • (+I/-D)", each half
// only when it has files, or "No pending changes". Untracked files count as
// unstaged.
func gitChangeStats(cwd string) string {
	porcelain, _ := runGit(cwd, "status", "--porcelain")
	staged, unstaged := 0, 0
	for _, l := range strings.Split(porcelain, "\n") {
		if l == "" {
			continue
		}
		if strings.IndexByte("MADRC", l[0]) >= 0 {
			staged++
		}
		if len(l) >= 2 && (l[1] == 'M' || l[1] == 'D') || strings.HasPrefix(l, "??") {
			unstaged++
		}
	}

	stats := joinSegments(
		changeStat(cwd, "Staged", staged, "--cached"),
		changeStat(cwd, "Unstaged", unstaged),
	)
	if stats == "" {
		return paint(lightGrey, "No pending changes")
	}
	return stats
}

var insertionRE = regexp.MustCompile(`([0-9]+) insertion`)
var deletionRE = regexp.MustCompile(`([0-9]+) deletion`)

// changeStat is "Label:  N • (+I/-D)" with line counts from
// `git diff [diffArgs] --shortstat`, or "" for no files, so a clean side
// starts no diff.
func changeStat(cwd, label string, files int, diffArgs ...string) string {
	if files == 0 {
		return ""
	}
	args := append(append([]string{"diff"}, diffArgs...), "--shortstat")
	out, _ := runGit(cwd, args...)
	ins, del := "0", "0"
	if m := insertionRE.FindStringSubmatch(out); m != nil {
		ins = m[1]
	}
	if m := deletionRE.FindStringSubmatch(out); m != nil {
		del = m[1]
	}
	return joinSegments(
		label+": "+paint(lightGrey, " "+strconv.Itoa(files)),
		"("+paint(mutedGreen, "+"+ins)+"/"+paint(mutedRed, "-"+del)+")",
	)
}
