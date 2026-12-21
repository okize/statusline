// Package statusline renders the Claude Code status line from the stdin JSON
// payload. README.md describes each line and names every segment.
package statusline

import "encoding/json"

// Render returns the status block for the stdin JSON payload: a blank line,
// then the model, usage and workspace lines, each ending in a newline. columns
// is the terminal width; zero or less means unknown, so nothing is truncated.
func Render(data []byte, columns int) (string, error) {
	var in payload
	if err := json.Unmarshal(data, &in); err != nil {
		return "", err
	}
	return "\n" + buildModelLine(&in) + "\n" + buildUsageLine(&in) + "\n" + buildWorkspaceLine(&in, columns) + "\n", nil
}

// RenderGit is the output of the `statusline git <dir>` subcommand: the
// workspace line's git segments on two lines, the branch with the sync age,
// then the ticket link with the change stats. columns works as in Render.
func RenderGit(cwd string, columns int) string {
	g := readGit(cwd, columns)
	return joinSegments(g.branch, g.sync) + "\n" + joinSegments(g.ticket, g.stats) + "\n"
}
