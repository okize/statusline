// Package statusline renders the Claude Code status line from the stdin JSON
// payload. README.md describes each line and names every segment.
package statusline

// Render decodes the stdin JSON payload and returns the status block: a blank
// line, then the model, usage and workspace lines, each ending in a newline.
// columns is the terminal width; 0 means unknown, so nothing is truncated.
func Render(data []byte, columns int) (string, error) {
	in, err := parseInput(data)
	if err != nil {
		return "", err
	}
	return "\n" + buildModelLine(in) + "\n" + buildUsageLine(in) + "\n" + buildWorkspaceLine(in, columns) + "\n", nil
}

// RenderGit backs the `statusline git <dir>` subcommand. It returns the git
// segments of the workspace line as two lines: the branch with the sync age,
// then the ticket link with the change stats. columns works as in Render.
func RenderGit(cwd string, columns int) (line1, line2 string) {
	g := readGit(cwd, columns)
	return joinSegments(g.branch, g.sync), joinSegments(g.ticket, g.stats)
}
